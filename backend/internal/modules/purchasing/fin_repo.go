package purchasing

import (
	"context"

	"github.com/jmoiron/sqlx"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
)

// FinRepo persists the financial side of purchasing: invoices, payments,
// credit notes and supplier returns, plus the derived payables read model.
type FinRepo struct {
	db *sqlx.DB
}

// NewFinRepo returns the financial repository.
func NewFinRepo(conn *sqlx.DB) *FinRepo { return &FinRepo{db: conn} }

const invCols = `d.id, d.tenant_id, d.branch_id, d.supplier_id, d.public_id, d.invoice_no,
	d.po_id, d.status, d.invoice_date, d.due_date, d.currency, d.subtotal, d.tax_total,
	d.total, d.amount_paid, d.note, d.created_by, d.voided_by, d.created_at,
	COALESCE(br.public_id,'') AS branch_public_id, COALESCE(br.name,'') AS branch_name,
	s.public_id AS supplier_public_id, s.name AS supplier_name,
	COALESCE(po.public_id,'') AS po_public_id`
const invFrom = ` FROM supplier_invoices d
	LEFT JOIN branches br ON br.id=d.branch_id
	JOIN suppliers s ON s.id=d.supplier_id
	LEFT JOIN purchase_orders po ON po.id=d.po_id`

const invItemSelect = `SELECT i.*, COALESCE(p.public_id,'') AS product_public_id,
	COALESCE(v.public_id,'') AS variant_public_id, COALESCE(p.name,'') AS product_name,
	COALESCE(v.name,'') AS variant_name
 FROM supplier_invoice_items i
 LEFT JOIN products p ON p.id=i.product_id
 LEFT JOIN product_variants v ON v.id=i.variant_id
 WHERE i.invoice_id=?`

// CreateInvoice inserts an invoice with its (optional) items.
func (r *FinRepo) CreateInvoice(ctx context.Context, q db.Querier, d *Invoice) error {
	res, err := q.ExecContext(ctx,
		`INSERT INTO supplier_invoices
		 (tenant_id, branch_id, supplier_id, public_id, invoice_no, po_id, status,
		  invoice_date, due_date, currency, subtotal, tax_total, total, note, created_by)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		d.TenantID, d.BranchID, d.SupplierID, d.PublicID, d.InvoiceNo, d.POID, d.Status,
		d.InvoiceDate, d.DueDate, d.Currency, d.Subtotal, d.TaxTotal, d.Total, d.Note, d.CreatedBy)
	if err != nil {
		return err
	}
	d.ID = db.U64(mustID(res))
	for i := range d.Items {
		it := &d.Items[i]
		if _, err := q.ExecContext(ctx,
			`INSERT INTO supplier_invoice_items
			 (invoice_id, product_id, variant_id, description, qty, unit_cost, tax_rate, line_total)
			 VALUES (?,?,?,?,?,?,?,?)`,
			d.ID, it.ProductID, it.VariantID, it.Description, it.Qty, it.UnitCost, it.TaxRate, it.LineTotal); err != nil {
			return err
		}
	}
	return nil
}

// Invoice loads one invoice with its items.
func (r *FinRepo) Invoice(ctx context.Context, q db.Querier, tenantID uint64, publicID string) (Invoice, error) {
	var d Invoice
	if err := q.GetContext(ctx, &d, `SELECT `+invCols+invFrom+` WHERE d.tenant_id=? AND d.public_id=?`,
		tenantID, publicID); err != nil {
		return d, err
	}
	return d, q.SelectContext(ctx, &d.Items, invItemSelect, d.ID)
}

// InvoiceForUpdate locks an invoice row while an allocation lands on it.
// Single-table lock — no joins — resolved by tenant+public id.
func (r *FinRepo) InvoiceForUpdate(ctx context.Context, q db.Querier, tenantID uint64, publicID string) (Invoice, error) {
	var d Invoice
	err := q.GetContext(ctx, &d,
		`SELECT id, tenant_id, branch_id, supplier_id, public_id, status, total, amount_paid
		 FROM supplier_invoices WHERE tenant_id=? AND public_id=? FOR UPDATE`, tenantID, publicID)
	return d, err
}

// Invoices lists invoices, newest first.
func (r *FinRepo) Invoices(ctx context.Context, tenantID, supplierID uint64, status string, pg httpx.Page) ([]Invoice, int, error) {
	where, args := `d.tenant_id=?`, []any{tenantID}
	if supplierID != 0 {
		where += ` AND d.supplier_id=?`
		args = append(args, supplierID)
	}
	if status != "" {
		where += ` AND d.status=?`
		args = append(args, status)
	}
	var total int
	if err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM supplier_invoices d WHERE `+where, args...); err != nil {
		return nil, 0, err
	}
	var out []Invoice
	if err := r.db.SelectContext(ctx, &out,
		`SELECT `+invCols+invFrom+` WHERE `+where+` ORDER BY d.id DESC LIMIT ? OFFSET ?`,
		append(args, pg.PerPage, pg.Offset())...); err != nil {
		return nil, 0, err
	}
	for i := range out {
		if err := r.db.SelectContext(ctx, &out[i].Items, invItemSelect, out[i].ID); err != nil {
			return nil, 0, err
		}
	}
	return out, total, nil
}

// OpenInvoices lists a supplier's invoices with a balance for the payment form.
func (r *FinRepo) OpenInvoices(ctx context.Context, tenantID, supplierID uint64) ([]Invoice, error) {
	var out []Invoice
	err := r.db.SelectContext(ctx, &out,
		`SELECT `+invCols+invFrom+` WHERE d.tenant_id=? AND d.supplier_id=? AND d.status IN ('open','part_paid')
		 ORDER BY d.due_date IS NULL, d.due_date, d.id`, tenantID, supplierID)
	return out, err
}

// AddInvoicePaid applies an allocation to the locked invoice, capped at what is
// owed, then rewrites status from the new projection.
func (r *FinRepo) AddInvoicePaid(ctx context.Context, q db.Querier, id uint64, amount string) error {
	res, err := q.ExecContext(ctx,
		`UPDATE supplier_invoices SET amount_paid = amount_paid + ? WHERE id=? AND amount_paid + ? <= total`,
		amount, id, amount)
	if err != nil {
		return err
	}
	if err := oneRow(res); err != nil {
		return ErrBadAmount
	}
	return r.refreshInvoiceStatus(ctx, q, id)
}

// SettleInvoice recomputes an invoice's amount_paid from live allocations
// (used after a payment void) and rewrites its status.
func (r *FinRepo) SettleInvoice(ctx context.Context, q db.Querier, id uint64) error {
	if _, err := q.ExecContext(ctx,
		`UPDATE supplier_invoices i SET i.amount_paid =
			COALESCE((SELECT SUM(a.amount) FROM supplier_payment_allocations a
				JOIN supplier_payments p ON p.id=a.payment_id AND p.status='posted'
				WHERE a.invoice_id=i.id),0)
			+ COALESCE((SELECT SUM(c.amount) FROM supplier_credit_allocations c
				JOIN supplier_credit_notes n ON n.id=c.credit_note_id AND n.status <> 'void'
				WHERE c.invoice_id=i.id),0)
		 WHERE i.id=?`, id); err != nil {
		return err
	}
	return r.refreshInvoiceStatus(ctx, q, id)
}

func (r *FinRepo) refreshInvoiceStatus(ctx context.Context, q db.Querier, id uint64) error {
	_, err := q.ExecContext(ctx,
		`UPDATE supplier_invoices SET status =
			CASE WHEN amount_paid <= 0 THEN 'open'
			     WHEN amount_paid < total THEN 'part_paid'
			     ELSE 'paid' END
		 WHERE id=? AND status <> 'void'`, id)
	return err
}

// VoidInvoice marks an invoice void — only while nothing is applied to it.
func (r *FinRepo) VoidInvoice(ctx context.Context, q db.Querier, id, actorID uint64) error {
	res, err := q.ExecContext(ctx,
		`UPDATE supplier_invoices SET status='void', voided_by=?
		 WHERE id=? AND status <> 'void' AND amount_paid = 0`, actorID, id)
	if err != nil {
		return err
	}
	return oneRow(res)
}

// ---- payments ------------------------------------------------------------

const payCols = `d.id, d.tenant_id, d.supplier_id, d.public_id, d.method, d.amount, d.currency,
	d.reference, d.paid_at, d.status, d.note, d.created_by, d.voided_by, d.created_at,
	s.public_id AS supplier_public_id, s.name AS supplier_name`
const payFrom = ` FROM supplier_payments d JOIN suppliers s ON s.id=d.supplier_id`

const payAllocSelect = `SELECT a.*, i.public_id AS invoice_public_id, i.invoice_no
 FROM supplier_payment_allocations a JOIN supplier_invoices i ON i.id=a.invoice_id
 WHERE a.payment_id=?`

// CreatePayment inserts a posted payment with its allocations.
func (r *FinRepo) CreatePayment(ctx context.Context, q db.Querier, d *Payment) error {
	res, err := q.ExecContext(ctx,
		`INSERT INTO supplier_payments
		 (tenant_id, supplier_id, public_id, method, amount, currency, reference, paid_at, status, note, created_by)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		d.TenantID, d.SupplierID, d.PublicID, d.Method, d.Amount, d.Currency,
		d.Reference, d.PaidAt, d.Status, d.Note, d.CreatedBy)
	if err != nil {
		return err
	}
	d.ID = db.U64(mustID(res))
	for i := range d.Allocations {
		a := &d.Allocations[i]
		if _, err := q.ExecContext(ctx,
			`INSERT INTO supplier_payment_allocations (payment_id, invoice_id, amount) VALUES (?,?,?)`,
			d.ID, a.InvoiceID, a.Amount); err != nil {
			return err
		}
	}
	return nil
}

// Payment loads one payment with its allocations.
func (r *FinRepo) Payment(ctx context.Context, q db.Querier, tenantID uint64, publicID string) (Payment, error) {
	var d Payment
	if err := q.GetContext(ctx, &d, `SELECT `+payCols+payFrom+` WHERE d.tenant_id=? AND d.public_id=?`,
		tenantID, publicID); err != nil {
		return d, err
	}
	return d, q.SelectContext(ctx, &d.Allocations, payAllocSelect, d.ID)
}

// Payments lists payments, newest first.
func (r *FinRepo) Payments(ctx context.Context, tenantID, supplierID uint64, pg httpx.Page) ([]Payment, int, error) {
	where, args := `d.tenant_id=?`, []any{tenantID}
	if supplierID != 0 {
		where += ` AND d.supplier_id=?`
		args = append(args, supplierID)
	}
	var total int
	if err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM supplier_payments d WHERE `+where, args...); err != nil {
		return nil, 0, err
	}
	var out []Payment
	if err := r.db.SelectContext(ctx, &out,
		`SELECT `+payCols+payFrom+` WHERE `+where+` ORDER BY d.id DESC LIMIT ? OFFSET ?`,
		append(args, pg.PerPage, pg.Offset())...); err != nil {
		return nil, 0, err
	}
	for i := range out {
		if err := r.db.SelectContext(ctx, &out[i].Allocations, payAllocSelect, out[i].ID); err != nil {
			return nil, 0, err
		}
	}
	return out, total, nil
}

// VoidPayment flips a posted payment to voided and returns its allocations so
// the caller can re-settle each affected invoice.
func (r *FinRepo) VoidPayment(ctx context.Context, q db.Querier, id, actorID uint64) ([]PaymentAllocation, error) {
	res, err := q.ExecContext(ctx,
		`UPDATE supplier_payments SET status='voided', voided_by=? WHERE id=? AND status='posted'`,
		actorID, id)
	if err != nil {
		return nil, err
	}
	if err := oneRow(res); err != nil {
		return nil, err
	}
	var allocs []PaymentAllocation
	if err := q.SelectContext(ctx, &allocs,
		`SELECT a.*, '' AS invoice_public_id, '' AS invoice_no
		 FROM supplier_payment_allocations a WHERE a.payment_id=?`, id); err != nil {
		return nil, err
	}
	return allocs, nil
}

// ---- credit notes --------------------------------------------------------

const cnCols = `d.id, d.tenant_id, d.supplier_id, d.public_id, d.return_id, d.invoice_id,
	d.amount, d.amount_used, d.status, d.reason, d.note, d.created_by, d.voided_by, d.created_at,
	s.public_id AS supplier_public_id, s.name AS supplier_name,
	COALESCE(rt.public_id,'') AS return_public_id,
	COALESCE(i.public_id,'') AS invoice_public_id`
const cnFrom = ` FROM supplier_credit_notes d
	JOIN suppliers s ON s.id=d.supplier_id
	LEFT JOIN supplier_returns rt ON rt.id=d.return_id
	LEFT JOIN supplier_invoices i ON i.id=d.invoice_id`

// CreateCreditNote inserts an open credit note and returns its id.
func (r *FinRepo) CreateCreditNote(ctx context.Context, q db.Querier, d *CreditNote) error {
	res, err := q.ExecContext(ctx,
		`INSERT INTO supplier_credit_notes
		 (tenant_id, supplier_id, public_id, return_id, invoice_id, amount, status, reason, note, created_by)
		 VALUES (?,?,?,?,?,?,?,?,?,?)`,
		d.TenantID, d.SupplierID, d.PublicID, d.ReturnID, d.InvoiceID, d.Amount,
		d.Status, d.Reason, d.Note, d.CreatedBy)
	if err != nil {
		return err
	}
	d.ID = db.U64(mustID(res))
	return nil
}

// CreditNote loads one credit note.
func (r *FinRepo) CreditNote(ctx context.Context, q db.Querier, tenantID uint64, publicID string) (CreditNote, error) {
	var d CreditNote
	err := q.GetContext(ctx, &d, `SELECT `+cnCols+cnFrom+` WHERE d.tenant_id=? AND d.public_id=?`,
		tenantID, publicID)
	return d, err
}

// CreditNoteForUpdate locks a credit note while an application lands on it.
// Single-table lock — the caller already resolved the public id.
func (r *FinRepo) CreditNoteForUpdate(ctx context.Context, q db.Querier, id uint64) (CreditNote, error) {
	var d CreditNote
	err := q.GetContext(ctx, &d,
		`SELECT id, tenant_id, supplier_id, public_id, amount, amount_used, status
		 FROM supplier_credit_notes WHERE id=? FOR UPDATE`, id)
	return d, err
}

// CreditNotes lists credit notes, newest first.
func (r *FinRepo) CreditNotes(ctx context.Context, tenantID, supplierID uint64, status string, pg httpx.Page) ([]CreditNote, int, error) {
	where, args := `d.tenant_id=?`, []any{tenantID}
	if supplierID != 0 {
		where += ` AND d.supplier_id=?`
		args = append(args, supplierID)
	}
	if status != "" {
		where += ` AND d.status=?`
		args = append(args, status)
	}
	var total int
	if err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM supplier_credit_notes d WHERE `+where, args...); err != nil {
		return nil, 0, err
	}
	var out []CreditNote
	if err := r.db.SelectContext(ctx, &out,
		`SELECT `+cnCols+cnFrom+` WHERE `+where+` ORDER BY d.id DESC LIMIT ? OFFSET ?`,
		append(args, pg.PerPage, pg.Offset())...); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

// ApplyCredit inserts an allocation row and bumps amount_used, capped at the
// note's remaining amount, then rewrites status from the projection.
func (r *FinRepo) ApplyCredit(ctx context.Context, q db.Querier, noteID, invoiceID uint64, amount string) error {
	res, err := q.ExecContext(ctx,
		`UPDATE supplier_credit_notes SET amount_used = amount_used + ?
		 WHERE id=? AND status='open' AND amount_used + ? <= amount`, amount, noteID, amount)
	if err != nil {
		return err
	}
	if err := oneRow(res); err != nil {
		return ErrBadAmount
	}
	if _, err := q.ExecContext(ctx,
		`INSERT INTO supplier_credit_allocations (credit_note_id, invoice_id, amount) VALUES (?,?,?)
		 ON DUPLICATE KEY UPDATE amount = amount + VALUES(amount)`, noteID, invoiceID, amount); err != nil {
		return err
	}
	_, err = q.ExecContext(ctx,
		`UPDATE supplier_credit_notes SET status = IF(amount_used >= amount, 'applied', 'open') WHERE id=?`, noteID)
	return err
}

// CreditAllocations lists a credit note's applications.
func (r *FinRepo) CreditAllocations(ctx context.Context, q db.Querier, noteID uint64) ([]CreditAllocation, error) {
	var out []CreditAllocation
	err := q.SelectContext(ctx, &out,
		`SELECT a.*, i.public_id AS invoice_public_id, i.invoice_no
		 FROM supplier_credit_allocations a JOIN supplier_invoices i ON i.id=a.invoice_id
		 WHERE a.credit_note_id=?`, noteID)
	return out, err
}

// VoidCreditNote marks an unused credit note void.
func (r *FinRepo) VoidCreditNote(ctx context.Context, q db.Querier, id, actorID uint64) error {
	res, err := q.ExecContext(ctx,
		`UPDATE supplier_credit_notes SET status='void', voided_by=? WHERE id=? AND status='open' AND amount_used = 0`,
		actorID, id)
	if err != nil {
		return err
	}
	return oneRow(res)
}

// ---- supplier returns ------------------------------------------------------

const retCols = `d.id, d.tenant_id, d.branch_id, d.supplier_id, d.public_id, d.status, d.reason,
	d.total, d.credit_note_id, d.note, d.created_by, d.created_at,
	br.public_id AS branch_public_id, br.name AS branch_name,
	s.public_id AS supplier_public_id, s.name AS supplier_name,
	COALESCE(cn.public_id,'') AS credit_note_public_id`
const retFrom = ` FROM supplier_returns d
	JOIN branches br ON br.id=d.branch_id
	JOIN suppliers s ON s.id=d.supplier_id
	LEFT JOIN supplier_credit_notes cn ON cn.id=d.credit_note_id`

const retItemSelect = `SELECT i.*, p.public_id AS product_public_id,
	COALESCE(v.public_id,'') AS variant_public_id, p.name AS product_name,
	COALESCE(v.name,'') AS variant_name,
	l.public_id AS location_public_id, l.name AS location_name
 FROM supplier_return_items i
 JOIN products p ON p.id=i.product_id
 LEFT JOIN product_variants v ON v.id=i.variant_id
 JOIN locations l ON l.id=i.location_id
 WHERE i.return_id=?`

// CreateReturn inserts a posted supplier return with its items.
func (r *FinRepo) CreateReturn(ctx context.Context, q db.Querier, d *Return) error {
	res, err := q.ExecContext(ctx,
		`INSERT INTO supplier_returns
		 (tenant_id, branch_id, supplier_id, public_id, status, reason, total, credit_note_id, note, created_by)
		 VALUES (?,?,?,?,?,?,?,?,?,?)`,
		d.TenantID, d.BranchID, d.SupplierID, d.PublicID, d.Status, d.Reason,
		d.Total, d.CreditNoteID, d.Note, d.CreatedBy)
	if err != nil {
		return err
	}
	d.ID = db.U64(mustID(res))
	for i := range d.Items {
		it := &d.Items[i]
		if _, err := q.ExecContext(ctx,
			`INSERT INTO supplier_return_items (return_id, product_id, variant_id, location_id, qty, unit_cost)
			 VALUES (?,?,?,?,?,?)`,
			d.ID, it.ProductID, it.VariantID, it.LocationID, it.Qty, it.UnitCost); err != nil {
			return err
		}
	}
	return nil
}

// LinkReturnCredit records the credit note minted for a return.
func (r *FinRepo) LinkReturnCredit(ctx context.Context, q db.Querier, returnID, noteID uint64) error {
	_, err := q.ExecContext(ctx,
		`UPDATE supplier_returns SET credit_note_id=? WHERE id=?`, noteID, returnID)
	return err
}

// Return loads one supplier return with its items.
func (r *FinRepo) Return(ctx context.Context, q db.Querier, tenantID uint64, publicID string) (Return, error) {
	var d Return
	if err := q.GetContext(ctx, &d, `SELECT `+retCols+retFrom+` WHERE d.tenant_id=? AND d.public_id=?`,
		tenantID, publicID); err != nil {
		return d, err
	}
	return d, q.SelectContext(ctx, &d.Items, retItemSelect, d.ID)
}

// Returns lists supplier returns, newest first.
func (r *FinRepo) Returns(ctx context.Context, tenantID, branchID, supplierID uint64, pg httpx.Page) ([]Return, int, error) {
	where, args := `d.tenant_id=?`, []any{tenantID}
	if branchID != 0 {
		where += ` AND d.branch_id=?`
		args = append(args, branchID)
	}
	if supplierID != 0 {
		where += ` AND d.supplier_id=?`
		args = append(args, supplierID)
	}
	var total int
	if err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM supplier_returns d WHERE `+where, args...); err != nil {
		return nil, 0, err
	}
	var out []Return
	if err := r.db.SelectContext(ctx, &out,
		`SELECT `+retCols+retFrom+` WHERE `+where+` ORDER BY d.id DESC LIMIT ? OFFSET ?`,
		append(args, pg.PerPage, pg.Offset())...); err != nil {
		return nil, 0, err
	}
	for i := range out {
		if err := r.db.SelectContext(ctx, &out[i].Items, retItemSelect, out[i].ID); err != nil {
			return nil, 0, err
		}
	}
	return out, total, nil
}

// ---- derived reads ---------------------------------------------------------------

// Payables derives each supplier's balance from documents: invoiced (not void),
// settled (live allocations), unallocated advance payments and unused credit.
func (r *FinRepo) Payables(ctx context.Context, tenantID uint64) ([]PayableRow, error) {
	var out []PayableRow
	err := r.db.SelectContext(ctx, &out,
		`SELECT s.id AS supplier_id, s.public_id AS supplier_public_id, s.name AS supplier_name,
			s.credit_limit,
			COALESCE((SELECT SUM(i.total) FROM supplier_invoices i
				WHERE i.tenant_id=s.tenant_id AND i.supplier_id=s.id AND i.status <> 'void'),0) AS invoiced,
			COALESCE((SELECT SUM(a.amount) FROM supplier_payment_allocations a
				JOIN supplier_payments p ON p.id=a.payment_id AND p.status='posted'
				JOIN supplier_invoices i2 ON i2.id=a.invoice_id AND i2.status <> 'void'
				WHERE p.tenant_id=s.tenant_id AND p.supplier_id=s.id),0)
			+ COALESCE((SELECT SUM(c.amount) FROM supplier_credit_allocations c
				JOIN supplier_credit_notes n ON n.id=c.credit_note_id AND n.status <> 'void'
				JOIN supplier_invoices i3 ON i3.id=c.invoice_id AND i3.status <> 'void'
				WHERE n.tenant_id=s.tenant_id AND n.supplier_id=s.id),0) AS settled,
			COALESCE((SELECT SUM(p2.amount) FROM supplier_payments p2
				WHERE p2.tenant_id=s.tenant_id AND p2.supplier_id=s.id AND p2.status='posted'),0)
			- COALESCE((SELECT SUM(a2.amount) FROM supplier_payment_allocations a2
				JOIN supplier_payments p3 ON p3.id=a2.payment_id AND p3.status='posted'
				WHERE p3.tenant_id=s.tenant_id AND p3.supplier_id=s.id),0) AS unallocated,
			COALESCE((SELECT SUM(n2.amount - n2.amount_used) FROM supplier_credit_notes n2
				WHERE n2.tenant_id=s.tenant_id AND n2.supplier_id=s.id AND n2.status='open'),0) AS unused_credit,
			COALESCE((SELECT SUM(i4.total - i4.amount_paid) FROM supplier_invoices i4
				WHERE i4.tenant_id=s.tenant_id AND i4.supplier_id=s.id
				  AND i4.status IN ('open','part_paid') AND i4.due_date < CURDATE()),0) AS overdue
		 FROM suppliers s
		 WHERE s.tenant_id=?
		 GROUP BY s.id, s.public_id, s.name, s.credit_limit
		 HAVING invoiced <> 0 OR settled <> 0 OR unallocated <> 0 OR unused_credit <> 0
		 ORDER BY s.name`, tenantID)
	for i := range out {
		out[i].Balance = out[i].Invoiced.Sub(out[i].Settled).Sub(out[i].Unallocated).Sub(out[i].UnusedCredit)
	}
	return out, err
}

// Prices compares supplier terms for one product: product_suppliers rows plus
// the last actually-received cost per supplier.
func (r *FinRepo) Prices(ctx context.Context, tenantID, productID uint64) ([]PriceRow, error) {
	var out []PriceRow
	err := r.db.SelectContext(ctx, &out,
		`SELECT s.id AS supplier_id, s.public_id AS supplier_public_id, s.name AS supplier_name,
			ps.supplier_sku, ps.cost AS list_cost, ps.lead_time_days, ps.is_preferred,
			(SELECT gi.unit_cost FROM goods_receipt_items gi
				JOIN goods_receipts g ON g.id=gi.receipt_id
				WHERE g.tenant_id=s.tenant_id AND g.supplier_id=s.id AND gi.product_id=?
				ORDER BY g.id DESC LIMIT 1) AS last_cost,
			(SELECT g2.created_at FROM goods_receipt_items gi2
				JOIN goods_receipts g2 ON g2.id=gi2.receipt_id
				WHERE g2.tenant_id=s.tenant_id AND g2.supplier_id=s.id AND gi2.product_id=?
				ORDER BY g2.id DESC LIMIT 1) AS last_received_at
		 FROM product_suppliers ps JOIN suppliers s ON s.id=ps.supplier_id
		 WHERE s.tenant_id=? AND ps.product_id=?
		 ORDER BY ps.is_preferred DESC, s.name`, productID, productID, tenantID, productID)
	return out, err
}

// History lists received-purchase lines (what actually landed in stock),
// newest first, filtered by product and/or supplier.
func (r *FinRepo) History(ctx context.Context, tenantID, productID, supplierID uint64, pg httpx.Page) ([]HistoryRow, int, error) {
	where, args := `g.tenant_id=?`, []any{tenantID}
	if productID != 0 {
		where += ` AND gi.product_id=?`
		args = append(args, productID)
	}
	if supplierID != 0 {
		where += ` AND g.supplier_id=?`
		args = append(args, supplierID)
	}
	from := ` FROM goods_receipt_items gi
		JOIN goods_receipts g ON g.id=gi.receipt_id
		JOIN purchase_orders po ON po.id=g.po_id
		JOIN branches br ON br.id=g.branch_id
		JOIN suppliers s ON s.id=g.supplier_id
		JOIN products p ON p.id=gi.product_id
		LEFT JOIN product_variants v ON v.id=gi.variant_id`
	var total int
	if err := r.db.GetContext(ctx, &total, `SELECT COUNT(*)`+from+` WHERE `+where, args...); err != nil {
		return nil, 0, err
	}
	var out []HistoryRow
	err := r.db.SelectContext(ctx, &out,
		`SELECT g.public_id AS receipt_public_id, po.public_id AS po_public_id,
			br.name AS branch_name, s.public_id AS supplier_public_id, s.name AS supplier_name,
			p.public_id AS product_public_id, p.name AS product_name,
			COALESCE(v.public_id,'') AS variant_public_id, COALESCE(v.name,'') AS variant_name,
			gi.qty, gi.unit_cost, g.created_at`+
			from+` WHERE `+where+` ORDER BY g.id DESC LIMIT ? OFFSET ?`,
		append(args, pg.PerPage, pg.Offset())...)
	return out, total, err
}
