package pos

import (
	"context"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"

	"mauzoretail/internal/core/audit"
	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
	"mauzoretail/internal/core/security"
	"mauzoretail/internal/modules/catalog"
	"mauzoretail/internal/modules/payments"
	"mauzoretail/internal/modules/roles"
	"mauzoretail/internal/modules/sales"
	"mauzoretail/internal/modules/terminals"
)

// Terminals is the terminals seam: browser registration, heartbeat, lookups.
type Terminals interface {
	RegisterBrowser(ctx context.Context, tenantID, branchID uint64, deviceKey, name string) (terminals.Terminal, error)
	Heartbeat(ctx context.Context, tenantID uint64, publicID string) error
	Get(ctx context.Context, tenantID uint64, publicID string) (terminals.Terminal, error)
	ByID(ctx context.Context, tenantID, id uint64) (terminals.Terminal, error)
}

// Branches resolves branch public ids within a tenant.
type Branches interface {
	BranchByPublicID(ctx context.Context, tenantID uint64, publicID string) (uint64, error)
}

// Catalog is the scan seam.
type Catalog interface {
	Lookup(ctx context.Context, tenantID uint64, code string) (catalog.LookupResult, error)
}

// Sales is the checkout seam — the same single-transaction completion the
// back-office uses.
type Sales interface {
	Checkout(ctx context.Context, actor identity.Actor, in sales.SaleInput, idemKey string) (sales.CheckoutResult, error)
}

// Payments derives the session tender split.
type Payments interface {
	SessionTotalsInTx(ctx context.Context, q db.Querier, sessionID uint64) (payments.SessionTotals, error)
}

// RoleLimits reads the actor's cash-out cap.
type RoleLimits interface {
	LimitsByRoleID(ctx context.Context, tenantID, roleID uint64) (roles.Limits, error)
}

// Service implements the till workflows.
type Service struct {
	conn      *sqlx.DB
	repo      *Repo
	terminals Terminals
	branches  Branches
	catalog   Catalog
	sales     Sales
	payments  Payments
	limits    RoleLimits
}

// NewService wires the POS service.
func NewService(conn *sqlx.DB, repo *Repo, terminals Terminals, branches Branches,
	catalog Catalog, sales Sales, payments Payments, limits RoleLimits) *Service {
	return &Service{conn: conn, repo: repo, terminals: terminals, branches: branches,
		catalog: catalog, sales: sales, payments: payments, limits: limits}
}

// ---- terminals ----------------------------------------------------------------

// RegisterTerminal is the web POS landing call: every browser install gets
// its own terminal identity (device_type='browser').
func (s *Service) RegisterTerminal(ctx context.Context, actor identity.Actor, branchPub, deviceKey, name string) (terminals.Terminal, error) {
	branchID, err := s.branches.BranchByPublicID(ctx, actor.TenantID, branchPub)
	if err != nil {
		return terminals.Terminal{}, err
	}
	if !actor.CanAccessBranch(branchID) {
		return terminals.Terminal{}, ErrBranchAccess
	}
	key := strings.TrimSpace(deviceKey)
	if len(key) < 8 || len(key) > 64 {
		return terminals.Terminal{}, httpx.ErrValidation.WithDetails(
			map[string]any{"device_key": "8–64 characters"})
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Browser till"
	}
	return s.terminals.RegisterBrowser(ctx, actor.TenantID, branchID, key, name)
}

// Heartbeat stamps the terminal's last-seen.
func (s *Service) Heartbeat(ctx context.Context, actor identity.Actor, terminalPub string) error {
	return s.terminals.Heartbeat(ctx, actor.TenantID, terminalPub)
}

// ---- scan / checkout -------------------------------------------------------------

// Scan resolves a barcode/SKU/scale label to a sellable product.
func (s *Service) Scan(ctx context.Context, actor identity.Actor, code string) (catalog.LookupResult, error) {
	return s.catalog.Lookup(ctx, actor.TenantID, strings.TrimSpace(code))
}

// Checkout completes a sale at this terminal's open session.
func (s *Service) Checkout(ctx context.Context, actor identity.Actor, in sales.SaleInput, idemKey string) (sales.CheckoutResult, error) {
	return s.sales.Checkout(ctx, actor, in, idemKey)
}

// Drawer records an open-no-sale event (audited; the web surface cannot pop
// a physical drawer — the row is the control trail).
func (s *Service) Drawer(ctx context.Context, actor identity.Actor, sessionPub, reason string) error {
	if !actor.Can(PermDrawerNoSale) {
		return ErrPermDenied
	}
	sess, err := s.repo.ByPublicID(ctx, s.conn, actor.TenantID, sessionPub)
	if err != nil {
		return ErrNotFound
	}
	if !actor.CanAccessBranch(sess.BranchID) {
		return ErrBranchAccess
	}
	return audit.Insert(ctx, s.conn, audit.Entry{
		TenantID: &actor.TenantID, BranchID: &sess.BranchID,
		ActorType: string(actor.Type), ActorID: &actor.ID,
		Action: "pos.drawer_open", EntityType: "cash_session", EntityID: sessionPub,
		Data: map[string]any{"reason": reason},
	})
}

// ---- cash sessions ------------------------------------------------------------------

// Open starts a session on a terminal: one open session per terminal,
// enforced by locking the terminal row.
func (s *Service) Open(ctx context.Context, actor identity.Actor, terminalPub, floatRaw string) (CashSession, error) {
	if !actor.Can(PermSessionOpen) {
		return CashSession{}, ErrPermDenied
	}
	term, err := s.terminals.Get(ctx, actor.TenantID, terminalPub)
	if err != nil {
		return CashSession{}, ErrTerminal
	}
	if term.Status != terminals.StatusActive {
		return CashSession{}, ErrTerminalState
	}
	if !actor.CanAccessBranch(term.BranchID) {
		return CashSession{}, ErrBranchAccess
	}
	float, err := decimal.NewFromString(floatRaw)
	if err != nil || float.IsNegative() {
		return CashSession{}, ErrFloatNegative
	}
	var sess CashSession
	err = db.WithTxRetry(ctx, s.conn, 3, func(tx *sqlx.Tx) error {
		if err := s.repo.LockTerminal(ctx, tx, term.ID); err != nil {
			return err
		}
		if _, err := s.repo.OpenForTerminal(ctx, tx, actor.TenantID, term.ID); err == nil {
			return ErrSessionOpen
		} else if !db.IsNotFound(err) {
			return err
		}
		sess = CashSession{
			TenantID: actor.TenantID, BranchID: term.BranchID, TerminalID: term.ID,
			UserID: actor.ID, PublicID: security.NewPublicID(),
			Status: SessionOpen, FloatAmount: float, OpenedAt: time.Now(),
		}
		return s.repo.Insert(ctx, tx, &sess)
	})
	if err != nil {
		return CashSession{}, err
	}
	return s.repo.ByPublicID(ctx, s.conn, actor.TenantID, sess.PublicID)
}

// Current returns the open session on a terminal (the till's resume point).
func (s *Service) Current(ctx context.Context, actor identity.Actor, terminalPub string) (CashSession, error) {
	term, err := s.terminals.Get(ctx, actor.TenantID, terminalPub)
	if err != nil {
		return CashSession{}, ErrTerminal
	}
	sess, err := s.repo.OpenForTerminal(ctx, s.conn, actor.TenantID, term.ID)
	if db.IsNotFound(err) {
		return CashSession{}, ErrNoSession
	}
	return sess, err
}

// OpenSessionByPublicID implements the sales.Sessions seam: resolves an open
// session for till checkouts.
func (s *Service) OpenSessionByPublicID(ctx context.Context, tenantID uint64, pub string) (sessionID, terminalID, branchID uint64, err error) {
	sess, err := s.repo.ByPublicID(ctx, s.conn, tenantID, pub)
	if db.IsNotFound(err) {
		return 0, 0, 0, ErrNotFound
	}
	if err != nil {
		return 0, 0, 0, err
	}
	if sess.Status != SessionOpen {
		return 0, 0, 0, ErrBadState
	}
	return sess.ID, sess.TerminalID, sess.BranchID, nil
}

// AddMovement records pay-in / pay-out / manager-pickup. Amounts above the
// role's cash-out cap need pos.session.review (supervisor).
func (s *Service) AddMovement(ctx context.Context, actor identity.Actor, sessionPub, kind, amountRaw, reason string) (Movement, error) {
	valid := false
	for _, k := range MovementKinds {
		if k == kind {
			valid = true
		}
	}
	if !valid {
		return Movement{}, ErrBadKind
	}
	amount, err := decimal.NewFromString(amountRaw)
	if err != nil || amount.LessThanOrEqual(decimal.Zero) {
		return Movement{}, ErrBadAmount
	}
	reason = strings.TrimSpace(reason)
	if reason == "" || len(reason) > 120 {
		return Movement{}, httpx.ErrValidation.WithDetails(map[string]any{"reason": "1–120 characters"})
	}
	if kind != MovePayIn && s.limits != nil {
		l, err := s.limits.LimitsByRoleID(ctx, actor.TenantID, actor.RoleID)
		if err != nil {
			return Movement{}, err
		}
		if l.MaxCashOutAmount.Valid && amount.GreaterThan(l.MaxCashOutAmount.Decimal) && !actor.Can(PermSessionReview) {
			return Movement{}, ErrCashOutLimit
		}
	}
	var m Movement
	err = db.WithTxRetry(ctx, s.conn, 3, func(tx *sqlx.Tx) error {
		sess, err := s.repo.ByPublicID(ctx, tx, actor.TenantID, sessionPub)
		if err != nil {
			return ErrNotFound
		}
		if !actor.CanAccessBranch(sess.BranchID) {
			return ErrBranchAccess
		}
		if sess.Status != SessionOpen {
			return ErrBadState
		}
		m = Movement{SessionID: sess.ID, Kind: kind, Amount: amount, Reason: reason, ActorID: actor.ID}
		return s.repo.InsertMovement(ctx, tx, &m)
	})
	return m, err
}

// Movements lists a session's manual cash events.
func (s *Service) Movements(ctx context.Context, actor identity.Actor, sessionPub string) ([]Movement, error) {
	sess, err := s.repo.ByPublicID(ctx, s.conn, actor.TenantID, sessionPub)
	if err != nil {
		return nil, ErrNotFound
	}
	if !actor.CanAccessBranch(sess.BranchID) {
		return nil, ErrBranchAccess
	}
	return s.repo.Movements(ctx, s.conn, sess.ID)
}

// Totals derives the tender split for a session (float + kinds + movements).
func (s *Service) Totals(ctx context.Context, actor identity.Actor, sessionPub string) (payments.SessionTotals, decimal.Decimal, decimal.Decimal, error) {
	sess, err := s.repo.ByPublicID(ctx, s.conn, actor.TenantID, sessionPub)
	if err != nil {
		return payments.SessionTotals{}, decimal.Zero, decimal.Zero, ErrNotFound
	}
	if !actor.CanAccessBranch(sess.BranchID) {
		return payments.SessionTotals{}, decimal.Zero, decimal.Zero, ErrBranchAccess
	}
	totals, err := s.payments.SessionTotalsInTx(ctx, s.conn, sess.ID)
	if err != nil {
		return totals, decimal.Zero, decimal.Zero, err
	}
	ins, outs, err := s.repo.MovementSums(ctx, s.conn, sess.ID)
	return totals, ins, outs, err
}

// Close performs the blind count: the cashier submits counted cash only; the
// server derives expected from float + cash receipts + movements and freezes
// the variance.
func (s *Service) Close(ctx context.Context, actor identity.Actor, sessionPub, countedRaw string) (CashSession, error) {
	if !actor.Can(PermSessionClose) {
		return CashSession{}, ErrPermDenied
	}
	counted, err := decimal.NewFromString(countedRaw)
	if err != nil || counted.IsNegative() {
		return CashSession{}, ErrBadAmount
	}
	err = db.WithTxRetry(ctx, s.conn, 3, func(tx *sqlx.Tx) error {
		sess, err := s.repo.ByPublicID(ctx, tx, actor.TenantID, sessionPub)
		if err != nil {
			return ErrNotFound
		}
		if !actor.CanAccessBranch(sess.BranchID) {
			return ErrBranchAccess
		}
		if sess.Status != SessionOpen {
			return ErrBadState
		}
		totals, err := s.payments.SessionTotalsInTx(ctx, tx, sess.ID)
		if err != nil {
			return err
		}
		ins, outs, err := s.repo.MovementSums(ctx, tx, sess.ID)
		if err != nil {
			return err
		}
		expected := sess.FloatAmount.Add(totals.Cash).Add(ins).Sub(outs)
		variance := counted.Sub(expected)
		sess.CountedCash, sess.ExpectedCash = &counted, &expected
		sess.Variance = &variance
		if err := s.repo.Close(ctx, tx, &sess); err != nil {
			return err
		}
		return audit.Insert(ctx, tx, audit.Entry{
			TenantID: &actor.TenantID, BranchID: &sess.BranchID,
			ActorType: string(actor.Type), ActorID: &actor.ID,
			Action: "pos.session_closed", EntityType: "cash_session", EntityID: sessionPub,
			Data: map[string]any{
				"expected": expected.String(), "counted": counted.String(),
				"variance": variance.String(),
			},
		})
	})
	if err != nil {
		return CashSession{}, err
	}
	return s.repo.ByPublicID(ctx, s.conn, actor.TenantID, sessionPub)
}

// Review marks a closed session reviewed — the supervisor's sign-off on the
// variance.
func (s *Service) Review(ctx context.Context, actor identity.Actor, sessionPub, note string) (CashSession, error) {
	if !actor.Can(PermSessionReview) {
		return CashSession{}, ErrPermDenied
	}
	err := db.WithTxRetry(ctx, s.conn, 3, func(tx *sqlx.Tx) error {
		sess, err := s.repo.ByPublicID(ctx, tx, actor.TenantID, sessionPub)
		if err != nil {
			return ErrNotFound
		}
		if !actor.CanAccessBranch(sess.BranchID) {
			return ErrBranchAccess
		}
		if err := s.repo.Review(ctx, tx, sess.ID, actor.ID, note); err != nil {
			return err
		}
		return audit.Insert(ctx, tx, audit.Entry{
			TenantID: &actor.TenantID, BranchID: &sess.BranchID,
			ActorType: string(actor.Type), ActorID: &actor.ID,
			Action: "pos.session_reviewed", EntityType: "cash_session", EntityID: sessionPub,
			Data: map[string]any{"note": note},
		})
	})
	if err != nil {
		return CashSession{}, err
	}
	return s.repo.ByPublicID(ctx, s.conn, actor.TenantID, sessionPub)
}

// List returns filtered sessions (the sessions review page).
func (s *Service) List(ctx context.Context, actor identity.Actor, branchPub, status string, pg httpx.Page) ([]CashSession, int, error) {
	var branchID uint64
	if branchPub != "" {
		id, err := s.branches.BranchByPublicID(ctx, actor.TenantID, branchPub)
		if err != nil {
			return nil, 0, err
		}
		branchID = id
		if !actor.CanAccessBranch(branchID) {
			return nil, 0, ErrBranchAccess
		}
	} else if !actor.Access.AllBranches {
		if len(actor.Access.Branches) == 0 {
			return []CashSession{}, 0, nil
		}
		branchID = actor.Access.Branches[0]
	}
	return s.repo.List(ctx, actor.TenantID, branchID, status, pg)
}

// Get loads one session.
func (s *Service) Get(ctx context.Context, actor identity.Actor, sessionPub string) (CashSession, error) {
	sess, err := s.repo.ByPublicID(ctx, s.conn, actor.TenantID, sessionPub)
	if err != nil {
		return CashSession{}, ErrNotFound
	}
	if !actor.CanAccessBranch(sess.BranchID) {
		return CashSession{}, ErrBranchAccess
	}
	return sess, nil
}
