package purchasing

import (
	"context"
	"database/sql"
	"time"

	"github.com/jmoiron/sqlx"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
)

// Repo persists purchasing documents. All reads are tenant-scoped; writes run
// inside the caller's transaction.
type Repo struct {
	db *sqlx.DB
}

// NewRepo returns the purchasing repository.
func NewRepo(conn *sqlx.DB) *Repo { return &Repo{db: conn} }

const reqCols = `d.id, d.tenant_id, d.branch_id, d.public_id, d.status, d.note, d.needed_by,
	d.created_by, d.approved_by, d.created_at,
	br.public_id AS branch_public_id, br.name AS branch_name`
const reqFrom = ` FROM purchase_requisitions d JOIN branches br ON br.id=d.branch_id`

const reqItemSelect = `SELECT i.*, p.public_id AS product_public_id,
	COALESCE(v.public_id,'') AS variant_public_id, p.name AS product_name,
	COALESCE(v.name,'') AS variant_name
 FROM purchase_requisition_items i
 JOIN products p ON p.id=i.product_id
 LEFT JOIN product_variants v ON v.id=i.variant_id
 WHERE i.requisition_id=?`

// CreateRequisition inserts a draft requisition with its items.
func (r *Repo) CreateRequisition(ctx context.Context, q db.Querier, d *Requisition) error {
	res, err := q.ExecContext(ctx,
		`INSERT INTO purchase_requisitions (tenant_id, branch_id, public_id, status, note, needed_by, created_by)
		 VALUES (?,?,?,?,?,?,?)`,
		d.TenantID, d.BranchID, d.PublicID, d.Status, d.Note, d.NeededBy, d.CreatedBy)
	if err != nil {
		return err
	}
	d.ID = db.U64(mustID(res))
	for i := range d.Items {
		it := &d.Items[i]
		if _, err := q.ExecContext(ctx,
			`INSERT INTO purchase_requisition_items (requisition_id, product_id, variant_id, qty, note)
			 VALUES (?,?,?,?,?)`, d.ID, it.ProductID, it.VariantID, it.Qty, it.Note); err != nil {
			return err
		}
	}
	return nil
}

// Requisition loads one requisition with its items.
func (r *Repo) Requisition(ctx context.Context, q db.Querier, tenantID uint64, publicID string) (Requisition, error) {
	var d Requisition
	if err := q.GetContext(ctx, &d, `SELECT `+reqCols+reqFrom+` WHERE d.tenant_id=? AND d.public_id=?`,
		tenantID, publicID); err != nil {
		return d, err
	}
	return d, q.SelectContext(ctx, &d.Items, reqItemSelect, d.ID)
}

// Requisitions lists requisitions, newest first.
func (r *Repo) Requisitions(ctx context.Context, tenantID, branchID uint64, status string, pg httpx.Page) ([]Requisition, int, error) {
	where, args := `d.tenant_id=?`, []any{tenantID}
	if branchID != 0 {
		where += ` AND d.branch_id=?`
		args = append(args, branchID)
	}
	if status != "" {
		where += ` AND d.status=?`
		args = append(args, status)
	}
	var total int
	if err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM purchase_requisitions d WHERE `+where, args...); err != nil {
		return nil, 0, err
	}
	var out []Requisition
	if err := r.db.SelectContext(ctx, &out,
		`SELECT `+reqCols+reqFrom+` WHERE `+where+` ORDER BY d.id DESC LIMIT ? OFFSET ?`,
		append(args, pg.PerPage, pg.Offset())...); err != nil {
		return nil, 0, err
	}
	for i := range out {
		if err := r.db.SelectContext(ctx, &out[i].Items, reqItemSelect, out[i].ID); err != nil {
			return nil, 0, err
		}
	}
	return out, total, nil
}

// SetRequisitionStatus transitions a requisition, guarded by its current status
// so a stale read cannot flip a document that already moved on.
func (r *Repo) SetRequisitionStatus(ctx context.Context, q db.Querier, id uint64, from []string, to string, approver *uint64) error {
	res, err := q.ExecContext(ctx,
		`UPDATE purchase_requisitions SET status=?, approved_by=COALESCE(?, approved_by)
		 WHERE id=? AND status IN (`+placeholders(len(from))+`)`,
		append([]any{to, approver, id}, toAny(from)...)...)
	if err != nil {
		return err
	}
	return oneRow(res)
}

// ---- purchase orders ------------------------------------------------------------

const poCols = `d.id, d.tenant_id, d.branch_id, d.supplier_id, d.public_id, d.requisition_id,
	d.reference, d.status, d.expected_date, d.currency, d.subtotal, d.tax_total, d.total,
	d.note, d.created_by, d.approved_by, d.approved_at, d.closed_at, d.created_at,
	br.public_id AS branch_public_id, br.name AS branch_name,
	s.public_id AS supplier_public_id, s.name AS supplier_name,
	COALESCE(rq.public_id,'') AS requisition_public_id`
const poFrom = ` FROM purchase_orders d
	JOIN branches br ON br.id=d.branch_id
	JOIN suppliers s ON s.id=d.supplier_id
	LEFT JOIN purchase_requisitions rq ON rq.id=d.requisition_id`

const poItemSelect = `SELECT i.*, p.public_id AS product_public_id,
	COALESCE(v.public_id,'') AS variant_public_id, p.name AS product_name,
	COALESCE(v.name,'') AS variant_name
 FROM purchase_order_items i
 JOIN products p ON p.id=i.product_id
 LEFT JOIN product_variants v ON v.id=i.variant_id
 WHERE i.po_id=?`

// CreatePO inserts a purchase order with its items.
func (r *Repo) CreatePO(ctx context.Context, q db.Querier, po *PurchaseOrder) error {
	res, err := q.ExecContext(ctx,
		`INSERT INTO purchase_orders
		 (tenant_id, branch_id, supplier_id, public_id, requisition_id, reference, status,
		  expected_date, currency, subtotal, tax_total, total, note, created_by)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		po.TenantID, po.BranchID, po.SupplierID, po.PublicID, po.RequisitionID, po.Reference,
		po.Status, po.ExpectedDate, po.Currency, po.Subtotal, po.TaxTotal, po.Total, po.Note, po.CreatedBy)
	if err != nil {
		return err
	}
	po.ID = db.U64(mustID(res))
	return r.insertPOItems(ctx, q, po.ID, po.Items)
}

func (r *Repo) insertPOItems(ctx context.Context, q db.Querier, poID uint64, items []POItem) error {
	for i := range items {
		it := &items[i]
		if _, err := q.ExecContext(ctx,
			`INSERT INTO purchase_order_items
			 (po_id, public_id, product_id, variant_id, supplier_sku, qty_ordered, qty_received,
			  unit_cost, tax_rate, line_total, tax_amount)
			 VALUES (?,?,?,?,?,?,0,?,?,?,?)`,
			poID, it.PublicID, it.ProductID, it.VariantID, it.SupplierSKU, it.QtyOrdered,
			it.UnitCost, it.TaxRate, it.LineTotal, it.TaxAmount); err != nil {
			return err
		}
	}
	return nil
}

// ReplacePOItems rewrites a draft order's lines and totals (drafts only).
func (r *Repo) ReplacePOItems(ctx context.Context, q db.Querier, po *PurchaseOrder) error {
	res, err := q.ExecContext(ctx,
		`UPDATE purchase_orders SET expected_date=?, reference=?, note=?, currency=?,
		 subtotal=?, tax_total=?, total=?
		 WHERE id=? AND status='draft'`,
		po.ExpectedDate, po.Reference, po.Note, po.Currency,
		po.Subtotal, po.TaxTotal, po.Total, po.ID)
	if err != nil {
		return err
	}
	if err := oneRow(res); err != nil {
		return err
	}
	if _, err := q.ExecContext(ctx, `DELETE FROM purchase_order_items WHERE po_id=?`, po.ID); err != nil {
		return err
	}
	return r.insertPOItems(ctx, q, po.ID, po.Items)
}

// PO loads one order with items.
func (r *Repo) PO(ctx context.Context, q db.Querier, tenantID uint64, publicID string) (PurchaseOrder, error) {
	var po PurchaseOrder
	if err := q.GetContext(ctx, &po, `SELECT `+poCols+poFrom+` WHERE d.tenant_id=? AND d.public_id=?`,
		tenantID, publicID); err != nil {
		return po, err
	}
	return po, q.SelectContext(ctx, &po.Items, poItemSelect, po.ID)
}

// POForUpdate locks an order row inside a receipt's transaction.
func (r *Repo) POForUpdate(ctx context.Context, q db.Querier, tenantID uint64, publicID string) (PurchaseOrder, error) {
	var po PurchaseOrder
	if err := q.GetContext(ctx, &po, `SELECT `+poCols+poFrom+` WHERE d.tenant_id=? AND d.public_id=? FOR UPDATE`,
		tenantID, publicID); err != nil {
		return po, err
	}
	return po, q.SelectContext(ctx, &po.Items, poItemSelect+` FOR UPDATE`, po.ID)
}

// POs lists purchase orders, newest first.
func (r *Repo) POs(ctx context.Context, tenantID, branchID, supplierID uint64, status string, pg httpx.Page) ([]PurchaseOrder, int, error) {
	where, args := `d.tenant_id=?`, []any{tenantID}
	if branchID != 0 {
		where += ` AND d.branch_id=?`
		args = append(args, branchID)
	}
	if supplierID != 0 {
		where += ` AND d.supplier_id=?`
		args = append(args, supplierID)
	}
	if status != "" {
		where += ` AND d.status=?`
		args = append(args, status)
	}
	var total int
	if err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM purchase_orders d WHERE `+where, args...); err != nil {
		return nil, 0, err
	}
	var out []PurchaseOrder
	if err := r.db.SelectContext(ctx, &out,
		`SELECT `+poCols+poFrom+` WHERE `+where+` ORDER BY d.id DESC LIMIT ? OFFSET ?`,
		append(args, pg.PerPage, pg.Offset())...); err != nil {
		return nil, 0, err
	}
	for i := range out {
		if err := r.db.SelectContext(ctx, &out[i].Items, poItemSelect, out[i].ID); err != nil {
			return nil, 0, err
		}
	}
	return out, total, nil
}

// SetPOStatus transitions an order guarded by its allowed current statuses.
func (r *Repo) SetPOStatus(ctx context.Context, q db.Querier, id uint64, from []string, to string, approver *uint64) error {
	var res sql.Result
	var err error
	switch to {
	case POApproved:
		res, err = q.ExecContext(ctx,
			`UPDATE purchase_orders SET status=?, approved_by=?, approved_at=?
			 WHERE id=? AND status IN (`+placeholders(len(from))+`)`,
			append([]any{to, *approver, time.Now(), id}, toAny(from)...)...)
	case POClosed, POReceived:
		res, err = q.ExecContext(ctx,
			`UPDATE purchase_orders SET status=?, closed_at=?
			 WHERE id=? AND status IN (`+placeholders(len(from))+`)`,
			append([]any{to, time.Now(), id}, toAny(from)...)...)
	default:
		res, err = q.ExecContext(ctx,
			`UPDATE purchase_orders SET status=? WHERE id=? AND status IN (`+placeholders(len(from))+`)`,
			append([]any{to, id}, toAny(from)...)...)
	}
	if err != nil {
		return err
	}
	return oneRow(res)
}

// AddPOReceived bumps an item's accepted quantity by the received amount,
// refusing to exceed what was ordered.
func (r *Repo) AddPOReceived(ctx context.Context, q db.Querier, poItemID uint64, qty string) error {
	res, err := q.ExecContext(ctx,
		`UPDATE purchase_order_items SET qty_received = qty_received + ?
		 WHERE id=? AND qty_received + ? <= qty_ordered`, qty, poItemID, qty)
	if err != nil {
		return err
	}
	if err := oneRow(res); err != nil {
		return ErrOverReceive
	}
	return nil
}

// POFullyReceived reports whether every line of the order is fully received.
func (r *Repo) POFullyReceived(ctx context.Context, q db.Querier, poID uint64) (bool, error) {
	var open int
	if err := q.GetContext(ctx, &open,
		`SELECT COUNT(*) FROM purchase_order_items WHERE po_id=? AND qty_received < qty_ordered`, poID); err != nil {
		return false, err
	}
	return open == 0, nil
}

// ---- goods receipts -----------------------------------------------------------

const grnCols = `d.id, d.tenant_id, d.branch_id, d.po_id, d.supplier_id, d.public_id,
	d.delivery_note, d.status, d.note, d.received_by, d.created_at,
	po.public_id AS po_public_id,
	br.public_id AS branch_public_id, br.name AS branch_name,
	s.public_id AS supplier_public_id, s.name AS supplier_name`
const grnFrom = ` FROM goods_receipts d
	JOIN purchase_orders po ON po.id=d.po_id
	JOIN branches br ON br.id=d.branch_id
	JOIN suppliers s ON s.id=d.supplier_id`

const grnItemSelect = `SELECT i.*, p.public_id AS product_public_id,
	COALESCE(v.public_id,'') AS variant_public_id, p.name AS product_name,
	COALESCE(v.name,'') AS variant_name,
	l.public_id AS location_public_id, l.name AS location_name
 FROM goods_receipt_items i
 JOIN products p ON p.id=i.product_id
 LEFT JOIN product_variants v ON v.id=i.variant_id
 JOIN locations l ON l.id=i.location_id
 WHERE i.receipt_id=?`

// CreateReceipt inserts a posted goods receipt with its items.
func (r *Repo) CreateReceipt(ctx context.Context, q db.Querier, d *Receipt) error {
	res, err := q.ExecContext(ctx,
		`INSERT INTO goods_receipts
		 (tenant_id, branch_id, po_id, supplier_id, public_id, delivery_note, status, note, received_by)
		 VALUES (?,?,?,?,?,?,?,?,?)`,
		d.TenantID, d.BranchID, d.POID, d.SupplierID, d.PublicID, d.DeliveryNote, d.Status, d.Note, d.ReceivedBy)
	if err != nil {
		return err
	}
	d.ID = db.U64(mustID(res))
	for i := range d.Items {
		it := &d.Items[i]
		if _, err := q.ExecContext(ctx,
			`INSERT INTO goods_receipt_items
			 (receipt_id, po_item_id, product_id, variant_id, location_id, batch_id,
			  qty, qty_rejected, rejection_reason, unit_cost)
			 VALUES (?,?,?,?,?,?,?,?,?,?)`,
			d.ID, it.POItemID, it.ProductID, it.VariantID, it.LocationID, it.BatchID,
			it.Qty, it.QtyRejected, it.RejectionReason, it.UnitCost); err != nil {
			return err
		}
	}
	return nil
}

// Receipt loads one goods receipt with its items.
func (r *Repo) Receipt(ctx context.Context, q db.Querier, tenantID uint64, publicID string) (Receipt, error) {
	var d Receipt
	if err := q.GetContext(ctx, &d, `SELECT `+grnCols+grnFrom+` WHERE d.tenant_id=? AND d.public_id=?`,
		tenantID, publicID); err != nil {
		return d, err
	}
	return d, q.SelectContext(ctx, &d.Items, grnItemSelect, d.ID)
}

// Receipts lists goods receipts, newest first.
func (r *Repo) Receipts(ctx context.Context, tenantID, branchID, supplierID, poID uint64, pg httpx.Page) ([]Receipt, int, error) {
	where, args := `d.tenant_id=?`, []any{tenantID}
	if branchID != 0 {
		where += ` AND d.branch_id=?`
		args = append(args, branchID)
	}
	if supplierID != 0 {
		where += ` AND d.supplier_id=?`
		args = append(args, supplierID)
	}
	if poID != 0 {
		where += ` AND d.po_id=?`
		args = append(args, poID)
	}
	var total int
	if err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM goods_receipts d WHERE `+where, args...); err != nil {
		return nil, 0, err
	}
	var out []Receipt
	if err := r.db.SelectContext(ctx, &out,
		`SELECT `+grnCols+grnFrom+` WHERE `+where+` ORDER BY d.id DESC LIMIT ? OFFSET ?`,
		append(args, pg.PerPage, pg.Offset())...); err != nil {
		return nil, 0, err
	}
	for i := range out {
		if err := r.db.SelectContext(ctx, &out[i].Items, grnItemSelect, out[i].ID); err != nil {
			return nil, 0, err
		}
	}
	return out, total, nil
}

// ---- helpers -------------------------------------------------------------------

func mustID(res sql.Result) int64 {
	id, _ := res.LastInsertId()
	return id
}

// oneRow asserts a guarded update matched a row; zero means the document's
// state moved on under a concurrent request.
func oneRow(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrBadState
	}
	return nil
}

func placeholders(n int) string {
	s := ""
	for i := 0; i < n; i++ {
		if i > 0 {
			s += ","
		}
		s += "?"
	}
	return s
}

func toAny(in []string) []any {
	out := make([]any, len(in))
	for i, s := range in {
		out[i] = s
	}
	return out
}
