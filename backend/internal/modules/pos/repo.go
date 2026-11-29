package pos

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
)

// Repo is the cash_sessions + cash_session_movements store.
type Repo struct {
	conn *sqlx.DB
}

// NewRepo builds a Repo.
func NewRepo(conn *sqlx.DB) *Repo { return &Repo{conn: conn} }

const sessCols = `s.id, s.tenant_id, s.branch_id, s.terminal_id, s.user_id, s.public_id,
	s.status, s.float_amount, s.counted_cash, s.expected_cash, s.variance,
	s.opened_at, s.closed_at, s.reviewed_by, s.reviewed_at, s.review_note, s.created_at,
	b.name AS branch_name, t.name AS terminal_name,
	COALESCE(TRIM(CONCAT_WS(' ', u.first_name, u.last_name)),'') AS user_name`

const sessJoins = ` FROM cash_sessions s
	JOIN branches b ON b.id = s.branch_id
	JOIN pos_terminals t ON t.id = s.terminal_id
	LEFT JOIN users u ON u.id = s.user_id`

// ByPublicID loads a session.
func (r *Repo) ByPublicID(ctx context.Context, q db.Querier, tenantID uint64, pub string) (CashSession, error) {
	var s CashSession
	err := q.GetContext(ctx, &s,
		`SELECT `+sessCols+sessJoins+` WHERE s.tenant_id=? AND s.public_id=?`, tenantID, pub)
	return s, err
}

// OpenForTerminal returns the open session on a terminal (empty → not found).
func (r *Repo) OpenForTerminal(ctx context.Context, q db.Querier, tenantID, terminalID uint64) (CashSession, error) {
	var s CashSession
	err := q.GetContext(ctx, &s,
		`SELECT `+sessCols+sessJoins+` WHERE s.tenant_id=? AND s.terminal_id=? AND s.status='open'`,
		tenantID, terminalID)
	return s, err
}

// Insert writes a session inside the caller's tx.
func (r *Repo) Insert(ctx context.Context, q db.Querier, s *CashSession) error {
	res, err := q.ExecContext(ctx,
		`INSERT INTO cash_sessions (tenant_id, branch_id, terminal_id, user_id, public_id,
			status, float_amount, opened_at)
		 VALUES (?, ?, ?, ?, ?, 'open', ?, ?)`,
		s.TenantID, s.BranchID, s.TerminalID, s.UserID, s.PublicID, s.FloatAmount, s.OpenedAt)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	s.ID = db.U64(id)
	return nil
}

// Close freezes the blind-count close inside the caller's tx.
func (r *Repo) Close(ctx context.Context, q db.Querier, s *CashSession) error {
	res, err := q.ExecContext(ctx,
		`UPDATE cash_sessions SET status='closed', counted_cash=?, expected_cash=?,
			variance=?, closed_at=NOW(3) WHERE id=? AND status='open'`,
		s.CountedCash, s.ExpectedCash, s.Variance, s.ID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrBadState
	}
	return nil
}

// Review marks a closed session reviewed.
func (r *Repo) Review(ctx context.Context, q db.Querier, sessionID, actorID uint64, note string) error {
	res, err := q.ExecContext(ctx,
		`UPDATE cash_sessions SET status='reviewed', reviewed_by=?, reviewed_at=NOW(3), review_note=?
		 WHERE id=? AND status='closed'`,
		actorID, note, sessionID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrBadState
	}
	return nil
}

// InsertMovement writes a cash movement inside the caller's tx.
func (r *Repo) InsertMovement(ctx context.Context, q db.Querier, m *Movement) error {
	res, err := q.ExecContext(ctx,
		`INSERT INTO cash_session_movements (session_id, kind, amount, reason, actor_id)
		 VALUES (?, ?, ?, ?, ?)`,
		m.SessionID, m.Kind, m.Amount, m.Reason, m.ActorID)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	m.ID = db.U64(id)
	return nil
}

// Movements lists a session's manual cash events.
func (r *Repo) Movements(ctx context.Context, q db.Querier, sessionID uint64) ([]Movement, error) {
	var out []Movement
	err := q.SelectContext(ctx, &out,
		`SELECT * FROM cash_session_movements WHERE session_id=? ORDER BY id`, sessionID)
	return out, err
}

// MovementSums totals pay-ins minus pay-outs/pickups for expected-cash math.
func (r *Repo) MovementSums(ctx context.Context, q db.Querier, sessionID uint64) (ins, outs decimal.Decimal, err error) {
	type row struct {
		Kind  string          `db:"kind"`
		Total decimal.Decimal `db:"total"`
	}
	var rows []row
	if err = q.SelectContext(ctx, &rows,
		`SELECT kind, COALESCE(SUM(amount),0) AS total
		 FROM cash_session_movements WHERE session_id=? GROUP BY kind`, sessionID); err != nil {
		return
	}
	for _, rw := range rows {
		if rw.Kind == MovePayIn {
			ins = ins.Add(rw.Total)
		} else {
			outs = outs.Add(rw.Total)
		}
	}
	return
}

// List returns filtered sessions.
func (r *Repo) List(ctx context.Context, tenantID uint64, branchID uint64, status string, pg httpx.Page) ([]CashSession, int, error) {
	where := `s.tenant_id=?`
	args := []any{tenantID}
	if branchID != 0 {
		where += ` AND s.branch_id=?`
		args = append(args, branchID)
	}
	if status != "" {
		where += ` AND s.status=?`
		args = append(args, status)
	}
	var total int
	if err := r.conn.GetContext(ctx, &total,
		`SELECT COUNT(*)`+sessJoins+` WHERE `+where, args...); err != nil {
		return nil, 0, err
	}
	var rows []CashSession
	err := r.conn.SelectContext(ctx, &rows,
		`SELECT `+sessCols+sessJoins+` WHERE `+where+` ORDER BY s.id DESC LIMIT ? OFFSET ?`,
		append(args, pg.PerPage, pg.Offset())...)
	return rows, total, err
}

// LockTerminal locks the terminal row — the one-open-session-per-terminal
// invariant holds because every open takes this lock first.
func (r *Repo) LockTerminal(ctx context.Context, q db.Querier, terminalID uint64) error {
	var id uint64
	return q.GetContext(ctx, &id,
		`SELECT id FROM pos_terminals WHERE id=? FOR UPDATE`, terminalID)
}
