package sales

import (
	"context"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
)

// Repo persists sales, items, serial links and quotations.
type Repo struct {
	conn *sqlx.DB
}

// NewRepo builds a Repo.
func NewRepo(conn *sqlx.DB) *Repo { return &Repo{conn: conn} }

// NextNo advances the tenant counter inside the caller's transaction and
// returns its new value (S-000042 / Q-000042 numbering).
func (r *Repo) NextNo(ctx context.Context, q db.Querier, tenantID uint64, name string) (uint64, error) {
	if _, err := q.ExecContext(ctx,
		`INSERT INTO tenant_counters (tenant_id, name, value)
		 VALUES (?, ?, LAST_INSERT_ID(1))
		 ON DUPLICATE KEY UPDATE value = LAST_INSERT_ID(value + 1)`,
		tenantID, name); err != nil {
		return 0, err
	}
	var v uint64
	if err := q.GetContext(ctx, &v, `SELECT LAST_INSERT_ID()`); err != nil {
		return 0, err
	}
	return v, nil
}

// ---- sales -------------------------------------------------------------------

const saleCols = `s.id, s.tenant_id, s.branch_id, s.public_id, s.sale_no, s.status,
	s.customer_id, s.terminal_id, s.session_id, s.user_id, s.currency,
	s.subtotal, s.discount_total, s.tax_total, s.total, s.sale_discount_pct,
	s.on_credit, s.amount_paid, s.note, s.idempotency_key,
	s.completed_at, s.voided_at, s.voided_by, s.void_reason, s.created_by, s.created_at,
	b.public_id AS branch_public_id, b.name AS branch_name,
	COALESCE(c.public_id, '') AS customer_public_id,
	COALESCE(TRIM(CONCAT_WS(' ', c.first_name, c.middle_name, c.last_name,
		NULLIF(c.business_name, ''))), '') AS customer_name,
	COALESCE(TRIM(CONCAT_WS(' ', u.first_name, u.last_name)), '') AS seller_name`

const saleJoins = ` FROM sales s
	JOIN branches b ON b.id = s.branch_id
	LEFT JOIN customers c ON c.id = s.customer_id
	LEFT JOIN users u ON u.id = s.user_id`

// ByPublicID loads a sale head.
func (r *Repo) ByPublicID(ctx context.Context, q db.Querier, tenantID uint64, pub string) (Sale, error) {
	var s Sale
	err := q.GetContext(ctx, &s,
		`SELECT `+saleCols+saleJoins+` WHERE s.tenant_id=? AND s.public_id=?`, tenantID, pub)
	return s, err
}

// ByID loads a sale head by internal id.
func (r *Repo) ByID(ctx context.Context, q db.Querier, id uint64) (Sale, error) {
	var s Sale
	err := q.GetContext(ctx, &s,
		`SELECT `+saleCols+saleJoins+` WHERE s.id=?`, id)
	return s, err
}

// ByPublicIDForUpdate locks the sale row.
func (r *Repo) ByPublicIDForUpdate(ctx context.Context, q db.Querier, tenantID uint64, pub string) (Sale, error) {
	var s Sale
	err := q.GetContext(ctx, &s,
		`SELECT `+saleCols+saleJoins+` WHERE s.tenant_id=? AND s.public_id=? FOR UPDATE`, tenantID, pub)
	return s, err
}

// ByIdempotencyKey finds the sale a checkout already produced for key.
func (r *Repo) ByIdempotencyKey(ctx context.Context, q db.Querier, tenantID uint64, key string) (Sale, error) {
	var s Sale
	err := q.GetContext(ctx, &s,
		`SELECT `+saleCols+saleJoins+` WHERE s.tenant_id=? AND s.idempotency_key=?`, tenantID, key)
	return s, err
}

// Items loads a sale's lines with public ids and serial codes.
func (r *Repo) Items(ctx context.Context, q db.Querier, saleID uint64) ([]Item, error) {
	var items []Item
	if err := q.SelectContext(ctx, &items,
		`SELECT i.*, p.public_id AS product_public_id,
			COALESCE(v.public_id, '') AS variant_public_id, COALESCE(v.name, '') AS variant_name
		 FROM sale_items i
		 JOIN products p ON p.id = i.product_id
		 LEFT JOIN product_variants v ON v.id = i.variant_id
		 WHERE i.sale_id=? ORDER BY i.id`, saleID); err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return items, nil
	}
	type link struct {
		ItemID   uint64  `db:"sale_item_id"`
		SerialID uint64  `db:"serial_id"`
		SerialNo *string `db:"serial_no"`
		IMEI1    *string `db:"imei1"`
		IMEI2    *string `db:"imei2"`
	}
	var links []link
	if err := q.SelectContext(ctx, &links,
		`SELECT l.sale_item_id, l.serial_id, sr.serial_no, sr.imei1, sr.imei2
		 FROM sale_item_serials l JOIN inventory_serials sr ON sr.id = l.serial_id
		 WHERE l.sale_item_id IN (SELECT id FROM sale_items WHERE sale_id=?)`, saleID); err != nil {
		return nil, err
	}
	byItem := make(map[uint64]int, len(items))
	for i := range items {
		byItem[items[i].ID] = i
	}
	for _, l := range links {
		i, ok := byItem[l.ItemID]
		if !ok {
			continue
		}
		items[i].SerialIDs = append(items[i].SerialIDs, l.SerialID)
		code := ""
		switch {
		case l.SerialNo != nil:
			code = *l.SerialNo
		case l.IMEI1 != nil:
			code = *l.IMEI1
		case l.IMEI2 != nil:
			code = *l.IMEI2
		}
		items[i].SerialCodes = append(items[i].SerialCodes, code)
	}
	return items, nil
}

// InsertSale writes the head row inside the caller's tx.
func (r *Repo) InsertSale(ctx context.Context, q db.Querier, s *Sale) error {
	res, err := q.ExecContext(ctx,
		`INSERT INTO sales (tenant_id, branch_id, public_id, sale_no, status, customer_id,
			terminal_id, session_id, user_id, currency, subtotal, discount_total, tax_total,
			total, sale_discount_pct, on_credit, amount_paid, note, idempotency_key,
			completed_at, created_by)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		s.TenantID, s.BranchID, s.PublicID, s.SaleNo, s.Status, s.CustomerID,
		s.TerminalID, s.SessionID, s.UserID, s.Currency, s.Subtotal, s.DiscountTotal,
		s.TaxTotal, s.Total, s.SaleDiscountPct, s.OnCredit, s.AmountPaid, s.Note,
		s.IdempotencyKey, s.CompletedAt, s.CreatedBy)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	s.ID = db.U64(id)
	return nil
}

// InsertItems writes the item rows inside the caller's tx.
func (r *Repo) InsertItems(ctx context.Context, q db.Querier, sale *Sale) error {
	for i := range sale.Items {
		it := &sale.Items[i]
		it.SaleID = sale.ID
		res, err := q.ExecContext(ctx,
			`INSERT INTO sale_items (tenant_id, sale_id, product_id, variant_id, description,
				sku, qty, unit_price, price_overridden, discount_pct, discount_amount,
				tax_rate, tax_amount, unit_cost, line_total)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			sale.TenantID, sale.ID, it.ProductID, it.VariantID, it.Description,
			it.SKU, it.Qty, it.UnitPrice, it.PriceOverridden, it.DiscountPct,
			it.DiscountAmount, it.TaxRate, it.TaxAmount, it.UnitCost, it.LineTotal)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		it.ID = db.U64(id)
	}
	return nil
}

// InsertSerialLinks writes sale_item_serials rows inside the caller's tx.
func (r *Repo) InsertSerialLinks(ctx context.Context, q db.Querier, items []Item) error {
	for _, it := range items {
		for _, sid := range it.SerialIDs {
			if _, err := q.ExecContext(ctx,
				`INSERT INTO sale_item_serials (sale_item_id, serial_id) VALUES (?, ?)`,
				it.ID, sid); err != nil {
				return err
			}
		}
	}
	return nil
}

// SerialIDsForSale lists every physical unit a sale sold (for void restock).
func (r *Repo) SerialIDsForSale(ctx context.Context, q db.Querier, saleID uint64) ([]uint64, error) {
	var ids []uint64
	err := q.SelectContext(ctx, &ids,
		`SELECT l.serial_id FROM sale_item_serials l
		 JOIN sale_items i ON i.id = l.sale_item_id WHERE i.sale_id=?`, saleID)
	return ids, err
}

// UpdateDraft rewrites a mutable (draft/held) sale's head and replaces items.
func (r *Repo) UpdateDraft(ctx context.Context, q db.Querier, s *Sale) error {
	if _, err := q.ExecContext(ctx,
		`UPDATE sales SET customer_id=?, status=?, subtotal=?, discount_total=?, tax_total=?,
			total=?, sale_discount_pct=?, note=? WHERE id=? AND status IN ('draft','held')`,
		s.CustomerID, s.Status, s.Subtotal, s.DiscountTotal, s.TaxTotal,
		s.Total, s.SaleDiscountPct, s.Note, s.ID); err != nil {
		return err
	}
	if _, err := q.ExecContext(ctx, `DELETE FROM sale_items WHERE sale_id=?`, s.ID); err != nil {
		return err
	}
	return r.InsertItems(ctx, q, s)
}

// Complete marks the sale paid-up inside the caller's tx.
func (r *Repo) Complete(ctx context.Context, q db.Querier, s *Sale) error {
	res, err := q.ExecContext(ctx,
		`UPDATE sales SET status=?, amount_paid=?, on_credit=?, completed_at=?
		 WHERE id=? AND status IN ('draft','held','pending_payment','partially_paid')`,
		s.Status, s.AmountPaid, s.OnCredit, s.CompletedAt, s.ID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrBadState
	}
	return nil
}

// Cancel flips a mutable sale to cancelled.
func (r *Repo) Cancel(ctx context.Context, q db.Querier, tenantID uint64, pub string) error {
	res, err := q.ExecContext(ctx,
		`UPDATE sales SET status='cancelled' WHERE tenant_id=? AND public_id=? AND status IN ('draft','held')`,
		tenantID, pub)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrBadState
	}
	return nil
}

// Void marks a completed sale voided inside the caller's tx.
func (r *Repo) Void(ctx context.Context, q db.Querier, saleID, actorID uint64, reason string) error {
	res, err := q.ExecContext(ctx,
		`UPDATE sales SET status='voided', voided_at=NOW(3), voided_by=?, void_reason=?, on_credit=0
		 WHERE id=? AND status IN ('completed','partially_paid','pending_payment')`,
		actorID, reason, saleID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrBadState
	}
	return nil
}

// RecomputePaid refreshes the cached amount_paid from live allocations and
// settles the status (paid off → completed; some paid → partially_paid;
// nothing → pending_payment). Voided/cancelled/draft rows are untouched.
func (r *Repo) RecomputePaid(ctx context.Context, q db.Querier, saleID uint64) error {
	_, err := q.ExecContext(ctx,
		`UPDATE sales s SET
			s.amount_paid = (SELECT COALESCE(SUM(a.amount),0) FROM payment_allocations a
				WHERE a.sale_id = s.id AND a.voided_at IS NULL),
			s.status = CASE
				WHEN (SELECT COALESCE(SUM(a.amount),0) FROM payment_allocations a
					WHERE a.sale_id = s.id AND a.voided_at IS NULL) >= s.total THEN 'completed'
				WHEN (SELECT COALESCE(SUM(a.amount),0) FROM payment_allocations a
					WHERE a.sale_id = s.id AND a.voided_at IS NULL) > 0 THEN 'partially_paid'
				ELSE 'pending_payment' END
		 WHERE s.id = ? AND s.status IN ('completed','partially_paid','pending_payment')`,
		saleID)
	return err
}

// List returns filtered sales heads.
func (r *Repo) List(ctx context.Context, tenantID uint64, f Filter, pg httpx.Page) ([]Sale, int, error) {
	var args []any
	where := `s.tenant_id=?`
	args = append(args, tenantID)
	if f.BranchID != 0 {
		where += ` AND s.branch_id=?`
		args = append(args, f.BranchID)
	}
	if f.CustomerID != 0 {
		where += ` AND s.customer_id=?`
		args = append(args, f.CustomerID)
	}
	if f.Status != "" {
		where += ` AND s.status=?`
		args = append(args, f.Status)
	}
	if f.From != nil {
		where += ` AND s.created_at>=?`
		args = append(args, *f.From)
	}
	if f.To != nil {
		where += ` AND s.created_at<?`
		args = append(args, *f.To)
	}
	if f.Query != "" {
		where += ` AND (s.sale_no LIKE ? OR c.first_name LIKE ? OR c.last_name LIKE ? OR c.business_name LIKE ?)`
		q := "%" + f.Query + "%"
		args = append(args, q, q, q, q)
	}
	var total int
	if err := r.conn.GetContext(ctx, &total,
		`SELECT COUNT(*)`+saleJoins+` WHERE `+where, args...); err != nil {
		return nil, 0, err
	}
	var rows []Sale
	err := r.conn.SelectContext(ctx, &rows,
		`SELECT `+saleCols+saleJoins+` WHERE `+where+` ORDER BY s.id DESC LIMIT ? OFFSET ?`,
		append(args, pg.PerPage, pg.Offset())...)
	return rows, total, err
}

// ---- quotes --------------------------------------------------------------------

// InsertQuote writes a quote head inside the caller's tx.
func (r *Repo) InsertQuote(ctx context.Context, q db.Querier, qt *Quote) error {
	res, err := q.ExecContext(ctx,
		`INSERT INTO sales_quotes (tenant_id, branch_id, public_id, quote_no, status,
			customer_id, valid_until, currency, subtotal, discount_total, tax_total,
			total, note, created_by)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		qt.TenantID, qt.BranchID, qt.PublicID, qt.QuoteNo, qt.Status, qt.CustomerID,
		qt.ValidUntil, qt.Currency, qt.Subtotal, qt.DiscountTotal, qt.TaxTotal,
		qt.Total, qt.Note, qt.CreatedBy)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	qt.ID = db.U64(id)
	return nil
}

// InsertQuoteItems writes quote lines inside the caller's tx.
func (r *Repo) InsertQuoteItems(ctx context.Context, q db.Querier, qt *Quote) error {
	for _, it := range qt.Items {
		if _, err := q.ExecContext(ctx,
			`INSERT INTO sales_quote_items (quote_id, product_id, variant_id, description,
				sku, qty, unit_price, discount_pct, tax_rate, tax_amount, line_total)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			qt.ID, it.ProductID, it.VariantID, it.Description, it.SKU, it.Qty,
			it.UnitPrice, it.DiscountPct, it.TaxRate, it.TaxAmount, it.LineTotal); err != nil {
			return err
		}
	}
	return nil
}

// QuoteByPublicID loads a quote head.
func (r *Repo) QuoteByPublicID(ctx context.Context, q db.Querier, tenantID uint64, pub string) (Quote, error) {
	var qt Quote
	err := q.GetContext(ctx, &qt,
		`SELECT q.*, b.public_id AS branch_public_id, b.name AS branch_name,
			COALESCE(c.public_id, '') AS customer_public_id,
			COALESCE(TRIM(CONCAT_WS(' ', c.first_name, c.middle_name, c.last_name,
				NULLIF(c.business_name, ''))), '') AS customer_name,
			COALESCE(s.public_id, '') AS converted_sale_public_id
		 FROM sales_quotes q
		 JOIN branches b ON b.id = q.branch_id
		 LEFT JOIN customers c ON c.id = q.customer_id
		 LEFT JOIN sales s ON s.id = q.converted_sale_id
		 WHERE q.tenant_id=? AND q.public_id=?`, tenantID, pub)
	return qt, err
}

// QuoteForUpdate locks a quote row.
func (r *Repo) QuoteForUpdate(ctx context.Context, q db.Querier, tenantID uint64, pub string) (Quote, error) {
	var qt Quote
	err := q.GetContext(ctx, &qt,
		`SELECT q.*, b.public_id AS branch_public_id, b.name AS branch_name,
			COALESCE(c.public_id, '') AS customer_public_id,
			COALESCE(TRIM(CONCAT_WS(' ', c.first_name, c.middle_name, c.last_name,
				NULLIF(c.business_name, ''))), '') AS customer_name,
			COALESCE(s.public_id, '') AS converted_sale_public_id
		 FROM sales_quotes q
		 JOIN branches b ON b.id = q.branch_id
		 LEFT JOIN customers c ON c.id = q.customer_id
		 LEFT JOIN sales s ON s.id = q.converted_sale_id
		 WHERE q.tenant_id=? AND q.public_id=? FOR UPDATE`, tenantID, pub)
	return qt, err
}

// QuoteItems loads a quote's lines.
func (r *Repo) QuoteItems(ctx context.Context, q db.Querier, quoteID uint64) ([]Item, error) {
	var items []Item
	err := q.SelectContext(ctx, &items,
		`SELECT i.*, p.public_id AS product_public_id,
			COALESCE(v.public_id, '') AS variant_public_id, COALESCE(v.name, '') AS variant_name
		 FROM sales_quote_items i
		 JOIN products p ON p.id = i.product_id
		 LEFT JOIN product_variants v ON v.id = i.variant_id
		 WHERE i.quote_id=? ORDER BY i.id`, quoteID)
	return items, err
}

// SetQuoteStatus moves a quote between lifecycle states.
func (r *Repo) SetQuoteStatus(ctx context.Context, q db.Querier, quoteID uint64, from []string, to string) error {
	res, err := q.ExecContext(ctx,
		`UPDATE sales_quotes SET status=? WHERE id=? AND status IN (`+placeholders(len(from))+`)`,
		append([]any{to, quoteID}, stringArgs(from)...)...)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrQuoteState
	}
	return nil
}

// MarkQuoteConverted links a quote to the sale it produced.
func (r *Repo) MarkQuoteConverted(ctx context.Context, q db.Querier, quoteID, saleID uint64) error {
	res, err := q.ExecContext(ctx,
		`UPDATE sales_quotes SET status='converted', converted_sale_id=?
		 WHERE id=? AND status IN ('draft','sent','accepted')`, saleID, quoteID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrAlreadyConverted
	}
	return nil
}

// ListQuotes returns filtered quote heads.
func (r *Repo) ListQuotes(ctx context.Context, tenantID uint64, f QuoteFilter, pg httpx.Page) ([]Quote, int, error) {
	var args []any
	where := `q.tenant_id=?`
	args = append(args, tenantID)
	if f.BranchID != 0 {
		where += ` AND q.branch_id=?`
		args = append(args, f.BranchID)
	}
	if f.Status != "" {
		where += ` AND q.status=?`
		args = append(args, f.Status)
	}
	var total int
	if err := r.conn.GetContext(ctx, &total,
		`SELECT COUNT(*) FROM sales_quotes q WHERE `+where, args...); err != nil {
		return nil, 0, err
	}
	var rows []Quote
	err := r.conn.SelectContext(ctx, &rows,
		`SELECT q.*, b.public_id AS branch_public_id, b.name AS branch_name,
			COALESCE(c.public_id, '') AS customer_public_id,
			COALESCE(TRIM(CONCAT_WS(' ', c.first_name, c.middle_name, c.last_name,
				NULLIF(c.business_name, ''))), '') AS customer_name,
			COALESCE(s.public_id, '') AS converted_sale_public_id
		 FROM sales_quotes q
		 JOIN branches b ON b.id = q.branch_id
		 LEFT JOIN customers c ON c.id = q.customer_id
		 LEFT JOIN sales s ON s.id = q.converted_sale_id
		 WHERE `+where+` ORDER BY q.id DESC LIMIT ? OFFSET ?`,
		append(args, pg.PerPage, pg.Offset())...)
	return rows, total, err
}

// ---- derived reads ---------------------------------------------------------------

// HistoryRow is one product(+variant) rollup of a customer's purchases.
type HistoryRow struct {
	ProductPublicID string          `db:"product_public_id" json:"product_id"`
	Description     string          `db:"description" json:"description"`
	SKU             string          `db:"sku" json:"sku"`
	TimesBought     int             `db:"times_bought" json:"times_bought"`
	QtyTotal        decimal.Decimal `db:"qty_total" json:"qty_total"`
	SpendTotal      decimal.Decimal `db:"spend_total" json:"spend_total"`
	LastBoughtAt    time.Time       `db:"last_bought" json:"last_bought"`
}

// CustomerHistory derives the per-product(+variant) purchase rollup from
// completed sale lines — nothing is precomputed.
func (r *Repo) CustomerHistory(ctx context.Context, q db.Querier, tenantID, customerID uint64) ([]HistoryRow, error) {
	var out []HistoryRow
	err := q.SelectContext(ctx, &out,
		`SELECT p.public_id AS product_public_id, MAX(i.description) AS description,
		        MAX(i.sku) AS sku, COUNT(DISTINCT s.id) AS times_bought,
		        SUM(i.qty) AS qty_total, SUM(i.line_total) AS spend_total,
		        MAX(s.completed_at) AS last_bought
		 FROM sale_items i
		 JOIN sales s ON s.id=i.sale_id
		 JOIN products p ON p.id=i.product_id
		 WHERE s.tenant_id=? AND s.customer_id=?
		   AND s.status IN ('completed','partially_paid','pending_payment')
		 GROUP BY i.product_id, i.variant_id
		 ORDER BY spend_total DESC`, tenantID, customerID)
	return out, err
}

// CustomerOutstanding sums unpaid balances on a customer's non-voided sales.
// Lives in payments.Repo too via its own query — this one feeds the credit
// check inside checkout.
func (r *Repo) CustomerOutstanding(ctx context.Context, q db.Querier, tenantID, customerID uint64) (decimal.Decimal, error) {
	var bal decimal.NullDecimal
	err := q.GetContext(ctx, &bal,
		`SELECT COALESCE(SUM(s.total - s.amount_paid), 0) FROM sales s
		 WHERE s.tenant_id=? AND s.customer_id=?
		 AND s.status IN ('completed','partially_paid','pending_payment')`,
		tenantID, customerID)
	return bal.Decimal, err
}

func placeholders(n int) string {
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func stringArgs(ss []string) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}
