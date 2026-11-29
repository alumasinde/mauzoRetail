package payments

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
)

// Repo is the payments store (methods, payments, allocations).
type Repo struct {
	db *sqlx.DB
}

// NewRepo builds a Repo.
func NewRepo(conn *sqlx.DB) *Repo { return &Repo{db: conn} }

// ---- payment methods ---------------------------------------------------------

var defaultMethods = []PaymentMethod{
	{Code: "cash", Kind: KindCash, Label: "Cash", SortOrder: 10},
	{Code: "mpesa", Kind: KindMobileMoney, Label: "M-Pesa", RequiresReference: true, SortOrder: 20},
	{Code: "card", Kind: KindCard, Label: "Card", RequiresReference: true, SortOrder: 30},
	{Code: "bank", Kind: KindBank, Label: "Bank transfer", RequiresReference: true, SortOrder: 40},
}

// EnsureDefaults seeds the standard tenders for a tenant (idempotent — called
// on first read so pre-existing tenants are covered too).
func (r *Repo) EnsureDefaults(ctx context.Context, q db.Querier, tenantID uint64) error {
	for _, m := range defaultMethods {
		if _, err := q.ExecContext(ctx,
			`INSERT IGNORE INTO payment_methods (tenant_id, code, kind, label, requires_reference, sort_order)
			 VALUES (?,?,?,?,?,?)`,
			tenantID, m.Code, m.Kind, m.Label, m.RequiresReference, m.SortOrder); err != nil {
			return err
		}
	}
	return nil
}

// Methods lists the tenant's tenders (all, or enabled only).
func (r *Repo) Methods(ctx context.Context, q db.Querier, tenantID uint64, enabledOnly bool) ([]PaymentMethod, error) {
	where := `tenant_id=?`
	if enabledOnly {
		where += ` AND enabled=1`
	}
	var out []PaymentMethod
	err := q.SelectContext(ctx, &out,
		`SELECT * FROM payment_methods WHERE `+where+` ORDER BY sort_order, id`, tenantID)
	return out, err
}

// MethodByCode resolves one method (any state).
func (r *Repo) MethodByCode(ctx context.Context, q db.Querier, tenantID uint64, code string) (PaymentMethod, error) {
	var m PaymentMethod
	err := q.GetContext(ctx, &m,
		`SELECT * FROM payment_methods WHERE tenant_id=? AND code=?`, tenantID, code)
	return m, err
}

// MethodByID resolves one method by internal id.
func (r *Repo) MethodByID(ctx context.Context, q db.Querier, tenantID, id uint64) (PaymentMethod, error) {
	var m PaymentMethod
	err := q.GetContext(ctx, &m,
		`SELECT * FROM payment_methods WHERE tenant_id=? AND id=?`, tenantID, id)
	return m, err
}

// UpsertMethod creates or rewrites one tender (code is the identity).
func (r *Repo) UpsertMethod(ctx context.Context, m *PaymentMethod) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO payment_methods (tenant_id, code, kind, label, requires_reference, enabled, sort_order)
		 VALUES (?,?,?,?,?,?,?)
		 ON DUPLICATE KEY UPDATE kind=VALUES(kind), label=VALUES(label),
		   requires_reference=VALUES(requires_reference), enabled=VALUES(enabled), sort_order=VALUES(sort_order)`,
		m.TenantID, m.Code, m.Kind, m.Label, m.RequiresReference, m.Enabled, m.SortOrder)
	if err != nil {
		return err
	}
	if id, _ := res.LastInsertId(); id > 0 {
		m.ID = db.U64(id)
	} else {
		got, err := r.MethodByCode(ctx, r.db, m.TenantID, m.Code)
		if err != nil {
			return err
		}
		m.ID = got.ID
	}
	return nil
}

// ---- payments -----------------------------------------------------------------

const payCols = `p.id, p.tenant_id, p.public_id, p.method_id, p.customer_id, p.session_id,
	p.amount, p.currency, p.reference, p.status, p.received_by, p.paid_at, p.note, p.created_at,
	m.code AS method_code, m.kind AS method_kind, m.label AS method_label`

const payJoin = ` FROM payments p JOIN payment_methods m ON m.id=p.method_id`

// InsertPayment writes a posted payment inside q's transaction.
func (r *Repo) InsertPayment(ctx context.Context, q db.Querier, p *Payment) error {
	res, err := q.ExecContext(ctx,
		`INSERT INTO payments
		 (tenant_id, public_id, method_id, customer_id, session_id, amount, currency,
		  reference, status, received_by, paid_at, note)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		p.TenantID, p.PublicID, p.MethodID, p.CustomerID, p.SessionID, p.Amount, p.Currency,
		p.Reference, p.Status, p.ReceivedBy, p.PaidAt, p.Note)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	p.ID = db.U64(id)
	return nil
}

// InsertAllocation links payment → sale inside q's transaction.
func (r *Repo) InsertAllocation(ctx context.Context, q db.Querier, a *Allocation) error {
	res, err := q.ExecContext(ctx,
		`INSERT INTO payment_allocations (tenant_id, payment_id, sale_id, amount)
		 VALUES (?,?,?,?)
		 ON DUPLICATE KEY UPDATE amount=amount+VALUES(amount), voided_at=NULL`,
		a.TenantID, a.PaymentID, a.SaleID, a.Amount)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	a.ID = db.U64(id)
	return nil
}

// ByPublicID loads one payment with allocations.
func (r *Repo) ByPublicID(ctx context.Context, tenantID uint64, pub string) (Payment, error) {
	var p Payment
	err := r.db.GetContext(ctx, &p,
		`SELECT `+payCols+payJoin+` WHERE p.tenant_id=? AND p.public_id=?`, tenantID, pub)
	if err != nil {
		return p, err
	}
	p.Allocations, err = r.AllocationsFor(ctx, r.db, p.ID)
	return p, err
}

// ByPublicIDForUpdate locks one payment inside q's transaction.
func (r *Repo) ByPublicIDForUpdate(ctx context.Context, q db.Querier, tenantID uint64, pub string) (Payment, error) {
	var p Payment
	err := q.GetContext(ctx, &p,
		`SELECT * FROM payments WHERE tenant_id=? AND public_id=? FOR UPDATE`, tenantID, pub)
	return p, err
}

// AllocationsFor lists a payment's live allocations.
func (r *Repo) AllocationsFor(ctx context.Context, q db.Querier, paymentID uint64) ([]Allocation, error) {
	var out []Allocation
	err := q.SelectContext(ctx, &out,
		`SELECT a.*, s.public_id AS sale_public_id, s.sale_no
		 FROM payment_allocations a JOIN sales s ON s.id=a.sale_id
		 WHERE a.payment_id=? AND a.voided_at IS NULL ORDER BY a.id`, paymentID)
	return out, err
}

// AllocatedSum returns a payment's live allocated total.
func (r *Repo) AllocatedSum(ctx context.Context, q db.Querier, paymentID uint64) (decimal.Decimal, error) {
	var d decimal.NullDecimal
	err := q.GetContext(ctx, &d,
		`SELECT COALESCE(SUM(amount),0) FROM payment_allocations WHERE payment_id=? AND voided_at IS NULL`,
		paymentID)
	return d.Decimal, err
}

// ForSale lists the payments allocated to a sale (receipt tenders).
func (r *Repo) ForSale(ctx context.Context, q db.Querier, saleID uint64) ([]Payment, error) {
	var out []Payment
	err := q.SelectContext(ctx, &out,
		`SELECT `+payCols+payJoin+` JOIN payment_allocations a ON a.payment_id=p.id
		 WHERE a.sale_id=? AND a.voided_at IS NULL ORDER BY p.id`, saleID)
	return out, err
}

// PaidForSale returns a sale's live paid total (excluding voided allocations).
func (r *Repo) PaidForSale(ctx context.Context, q db.Querier, saleID uint64) (decimal.Decimal, error) {
	var d decimal.NullDecimal
	err := q.GetContext(ctx, &d,
		`SELECT COALESCE(SUM(amount),0) FROM payment_allocations WHERE sale_id=? AND voided_at IS NULL`,
		saleID)
	return d.Decimal, err
}

// VoidAllocationsForSale voids every allocation of one sale (sale void) and
// flips payments to voided once nothing live is allocated. Returns voided
// payment ids for the caller's audit.
func (r *Repo) VoidAllocationsForSale(ctx context.Context, q db.Querier, saleID uint64) ([]uint64, error) {
	if _, err := q.ExecContext(ctx,
		`UPDATE payment_allocations SET voided_at=NOW(3) WHERE sale_id=? AND voided_at IS NULL`,
		saleID); err != nil {
		return nil, err
	}
	var ids []uint64
	if err := q.SelectContext(ctx, &ids,
		`SELECT payment_id FROM payment_allocations WHERE sale_id=?`, saleID); err != nil {
		return nil, err
	}
	var voided []uint64
	for _, pid := range ids {
		res, err := q.ExecContext(ctx,
			`UPDATE payments p SET p.status='voided'
			 WHERE p.id=? AND p.status='posted' AND NOT EXISTS
			   (SELECT 1 FROM payment_allocations a WHERE a.payment_id=p.id AND a.voided_at IS NULL)`,
			pid)
		if err != nil {
			return nil, err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			voided = append(voided, pid)
		}
	}
	return voided, nil
}

// VoidPayment flips one payment to voided and voids its allocations.
func (r *Repo) VoidPayment(ctx context.Context, q db.Querier, paymentID uint64) error {
	if _, err := q.ExecContext(ctx,
		`UPDATE payment_allocations SET voided_at=NOW(3) WHERE payment_id=? AND voided_at IS NULL`,
		paymentID); err != nil {
		return err
	}
	res, err := q.ExecContext(ctx,
		`UPDATE payments SET status='voided' WHERE id=? AND status='posted'`, paymentID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotPosted
	}
	return nil
}

// List filters payments (branch via session's terminal join? sessions carry
// branch; plain list keyed by method/customer/date for Phase 7).
func (r *Repo) List(ctx context.Context, tenantID uint64, f Filter, pg httpx.Page) ([]Payment, int, error) {
	where := `p.tenant_id=?`
	args := []any{tenantID}
	if f.CustomerID != 0 {
		where += ` AND p.customer_id=?`
		args = append(args, f.CustomerID)
	}
	if f.MethodCode != "" {
		where += ` AND m.code=?`
		args = append(args, f.MethodCode)
	}
	if f.SessionID != 0 {
		where += ` AND p.session_id=?`
		args = append(args, f.SessionID)
	}
	if f.Status != "" {
		where += ` AND p.status=?`
		args = append(args, f.Status)
	}
	var total int
	if err := r.db.GetContext(ctx, &total,
		`SELECT COUNT(*)`+payJoin+` WHERE `+where, args...); err != nil {
		return nil, 0, err
	}
	var out []Payment
	if err := r.db.SelectContext(ctx, &out,
		`SELECT `+payCols+payJoin+` WHERE `+where+` ORDER BY p.id DESC LIMIT ? OFFSET ?`,
		append(args, pg.PerPage, pg.Offset())...); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

// Filter narrows the payments list.
type Filter struct {
	CustomerID uint64
	MethodCode string
	SessionID  uint64
	Status     string
}

// SessionTotals derives the tender split for one cash session.
func (r *Repo) SessionTotals(ctx context.Context, q db.Querier, sessionID uint64) (SessionTotals, error) {
	type row struct {
		Kind  string          `db:"kind"`
		Total decimal.Decimal `db:"total"`
	}
	var rows []row
	if err := q.SelectContext(ctx, &rows,
		`SELECT m.kind, COALESCE(SUM(p.amount),0) AS total
		 FROM payments p JOIN payment_methods m ON m.id=p.method_id
		 WHERE p.session_id=? AND p.status='posted' GROUP BY m.kind`,
		sessionID); err != nil {
		return SessionTotals{}, err
	}
	var t SessionTotals
	for _, r := range rows {
		switch r.Kind {
		case KindCash:
			t.Cash = t.Cash.Add(r.Total)
		case KindMobileMoney:
			t.Mpesa = t.Mpesa.Add(r.Total)
		case KindCard:
			t.Card = t.Card.Add(r.Total)
		case KindBank:
			t.Bank = t.Bank.Add(r.Total)
		default:
			t.Other = t.Other.Add(r.Total)
		}
		t.Total = t.Total.Add(r.Total)
	}
	return t, nil
}

// CustomerOutstanding is the open credit balance: unpaid balances on every
// non-voided sale the customer still owes (credit and part-paid sales), plus
// manual adjustment rows (debit raises, credit lowers).
func (r *Repo) CustomerOutstanding(ctx context.Context, q db.Querier, tenantID, customerID uint64) (decimal.Decimal, error) {
	var d decimal.NullDecimal
	err := q.GetContext(ctx, &d,
		`SELECT COALESCE(SUM(s.total - s.amount_paid), 0)
		   + COALESCE((
		     SELECT SUM(CASE WHEN a.kind='debit' THEN a.amount ELSE -a.amount END)
		     FROM customer_adjustments a
		     WHERE a.tenant_id=? AND a.customer_id=?), 0)
		 FROM sales s
		 WHERE s.tenant_id=? AND s.customer_id=?
		   AND s.status IN ('completed','partially_paid','pending_payment')`,
		tenantID, customerID, tenantID, customerID)
	return d.Decimal, err
}

// statementRow is one raw ledger line of a customer statement.
type statementRow struct {
	At      time.Time       `db:"at" json:"at"`
	Kind    string          `db:"kind" json:"kind"` // sale|payment|adjustment
	Ref     string          `db:"ref" json:"ref"`   // sale_no / payment id / reason
	Detail  string          `db:"detail" json:"detail"`
	Debit   decimal.Decimal `db:"debit" json:"-"`
	Credit  decimal.Decimal `db:"credit" json:"-"`
	Balance decimal.Decimal `db:"-" json:"-"` // running, computed in Go
}

// statementEvents returns the raw ledger rows (oldest first) for a customer:
// every non-voided completed sale (debit total), every live payment
// allocation (credit) and every adjustment (debit or credit).
func (r *Repo) statementEvents(ctx context.Context, q db.Querier, tenantID, customerID uint64) ([]statementRow, error) {
	var out []statementRow
	err := q.SelectContext(ctx, &out,
		`(SELECT s.completed_at AS at, 'sale' AS kind, s.sale_no AS ref,
		         CONCAT('Sale · ', b.name) AS detail, s.total AS debit, 0 AS credit
		  FROM sales s JOIN branches b ON b.id=s.branch_id
		  WHERE s.tenant_id=? AND s.customer_id=? AND s.completed_at IS NOT NULL
		    AND s.status IN ('completed','partially_paid','pending_payment'))
		 UNION ALL
		 (SELECT p.paid_at AS at, 'payment' AS kind, p.public_id AS ref,
		         CONCAT(m.label, ' → ', s.sale_no) AS detail, 0 AS debit, a.amount AS credit
		  FROM payment_allocations a
		  JOIN payments p ON p.id=a.payment_id AND p.status='posted'
		  JOIN payment_methods m ON m.id=p.method_id
		  JOIN sales s ON s.id=a.sale_id
		  WHERE a.tenant_id=? AND a.voided_at IS NULL AND s.customer_id=?)
		 UNION ALL
		 (SELECT ad.created_at AS at, 'adjustment' AS kind, ad.reason AS ref,
		         CONCAT('Manual ', ad.kind) AS detail,
		         IF(ad.kind='debit', ad.amount, 0) AS debit,
		         IF(ad.kind='credit', ad.amount, 0) AS credit
		  FROM customer_adjustments ad
		  WHERE ad.tenant_id=? AND ad.customer_id=?)
		 ORDER BY at, kind`, // sale before its same-second payment reads naturally
		tenantID, customerID, tenantID, customerID, tenantID, customerID)
	return out, err
}

// ReceivableRow is one customer's open balance split into aging buckets by the
// sale's completion date; adjustments are reported unbucketed.
type ReceivableRow struct {
	CustomerID   uint64          `db:"customer_id" json:"-"`
	PublicID     string          `db:"public_id" json:"customer_id"`
	Name         string          `db:"name" json:"name"`
	Phone        string          `db:"phone" json:"phone"`
	CreditLimit  decimal.Decimal `db:"credit_limit" json:"credit_limit"`
	D0To30       decimal.Decimal `db:"d0_30" json:"d0_30"`
	D31To60      decimal.Decimal `db:"d31_60" json:"d31_60"`
	D61To90      decimal.Decimal `db:"d61_90" json:"d61_90"`
	D90Plus      decimal.Decimal `db:"d90_plus" json:"d90_plus"`
	Adjustments  decimal.Decimal `db:"adjustments" json:"adjustments"`
	Balance      decimal.Decimal `db:"balance" json:"balance"`
	OldestSaleAt *time.Time      `db:"oldest_sale_at" json:"oldest_sale_at,omitempty"`
}

// Receivables derives every customer's open credit balance with aging.
func (r *Repo) Receivables(ctx context.Context, q db.Querier, tenantID uint64) ([]ReceivableRow, error) {
	var out []ReceivableRow
	err := q.SelectContext(ctx, &out,
		`SELECT c.id AS customer_id, c.public_id,
		        COALESCE(c.business_name, CONCAT_WS(' ', c.first_name, c.last_name)) AS name,
		        c.phone, c.credit_limit,
		        COALESCE(SUM(CASE WHEN DATEDIFF(NOW(3), s.completed_at) <= 30 THEN s.total - s.amount_paid END),0) AS d0_30,
		        COALESCE(SUM(CASE WHEN DATEDIFF(NOW(3), s.completed_at) BETWEEN 31 AND 60 THEN s.total - s.amount_paid END),0) AS d31_60,
		        COALESCE(SUM(CASE WHEN DATEDIFF(NOW(3), s.completed_at) BETWEEN 61 AND 90 THEN s.total - s.amount_paid END),0) AS d61_90,
		        COALESCE(SUM(CASE WHEN DATEDIFF(NOW(3), s.completed_at) > 90 THEN s.total - s.amount_paid END),0) AS d90_plus,
		        COALESCE((SELECT SUM(CASE WHEN a.kind='debit' THEN a.amount ELSE -a.amount END)
		          FROM customer_adjustments a
		          WHERE a.tenant_id=c.tenant_id AND a.customer_id=c.id),0) AS adjustments,
		        COALESCE(SUM(s.total - s.amount_paid),0)
		          + COALESCE((SELECT SUM(CASE WHEN a.kind='debit' THEN a.amount ELSE -a.amount END)
		            FROM customer_adjustments a
		            WHERE a.tenant_id=c.tenant_id AND a.customer_id=c.id),0) AS balance,
		        MIN(s.completed_at) AS oldest_sale_at
		 FROM customers c
		 LEFT JOIN sales s ON s.customer_id=c.id AND s.tenant_id=c.tenant_id
		   AND s.status IN ('completed','partially_paid','pending_payment')
		 WHERE c.tenant_id=? AND c.status='active'
		 GROUP BY c.id
		 HAVING balance <> 0
		 ORDER BY balance DESC`, tenantID)
	return out, err
}
