package inventory

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/modules/catalog"
)

// Repo persists locations, the movement ledger, derived balances, batches
// and reorder levels.
type Repo struct {
	db *sqlx.DB
}

// NewRepo returns the inventory repository.
func NewRepo(conn *sqlx.DB) *Repo { return &Repo{db: conn} }

const locationCols = `id, tenant_id, branch_id, public_id, code, name, type, is_default, status, created_at`

// Locations lists a branch's active locations.
func (r *Repo) Locations(ctx context.Context, tenantID, branchID uint64) ([]Location, error) {
	var out []Location
	return out, r.db.SelectContext(ctx, &out,
		`SELECT `+locationCols+` FROM locations
		 WHERE tenant_id=? AND branch_id=? AND status='active' ORDER BY name`,
		tenantID, branchID)
}

// LocationByPublicID resolves a location public id (scoped to tenant+branch).
func (r *Repo) LocationByPublicID(ctx context.Context, tenantID, branchID uint64, publicID string) (Location, error) {
	var l Location
	err := r.db.GetContext(ctx, &l,
		`SELECT `+locationCols+` FROM locations
		 WHERE tenant_id=? AND branch_id=? AND public_id=? AND status='active'`,
		tenantID, branchID, publicID)
	if db.IsNotFound(err) {
		return l, ErrLocationNotFound
	}
	return l, err
}

// DefaultLocation returns the branch's default (or first active) location.
// The locations module auto-creates one per branch, so a miss is an error.
func (r *Repo) DefaultLocation(ctx context.Context, q db.Querier, tenantID, branchID uint64) (Location, error) {
	var l Location
	err := q.GetContext(ctx, &l,
		`SELECT `+locationCols+` FROM locations
		 WHERE tenant_id=? AND branch_id=? AND status='active'
		 ORDER BY is_default DESC, id LIMIT 1`, tenantID, branchID)
	if db.IsNotFound(err) {
		return l, ErrLocationNotFound
	}
	return l, err
}

// LocationUsed reports whether a location has movements or balances.
func (r *Repo) LocationUsed(ctx context.Context, id uint64) (bool, error) {
	var used bool
	return used, r.db.GetContext(ctx, &used,
		`SELECT EXISTS(SELECT 1 FROM inventory_movements WHERE location_id=? UNION
		               SELECT 1 FROM inventory_balances WHERE location_id=? AND qty<>0)`, id, id)
}

// InsertMovements appends ledger rows inside q's transaction.
func (r *Repo) InsertMovements(ctx context.Context, q db.Querier, movs []Movement) error {
	for i := range movs {
		res, err := q.ExecContext(ctx,
			`INSERT INTO inventory_movements
			 (tenant_id, branch_id, location_id, product_id, variant_id, batch_id,
			  qty, unit_cost, kind, ref_type, ref_public_id, reason, note, actor_id)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			movs[i].TenantID, movs[i].BranchID, movs[i].LocationID, movs[i].ProductID,
			movs[i].VariantID, movs[i].BatchID, movs[i].Qty, movs[i].UnitCost, movs[i].Kind,
			movs[i].RefType, movs[i].RefPublicID, movs[i].Reason, movs[i].Note, movs[i].ActorID)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		movs[i].ID = db.U64(id)
	}
	return nil
}

// AddBalance applies a signed delta to the (tenant, location, product,
// variant, batch) balance row inside q's transaction, maintaining the
// weighted-average cost on inbound moves that carry a unit cost.
func (r *Repo) AddBalance(ctx context.Context, q db.Querier, m Movement) error {
	if m.UnitCost != nil && m.Qty.GreaterThan(decimal.Zero) {
		// Merge new inbound cost into the existing weighted average:
		// avg = (qty*avg + in*cost) / (qty + in).
		_, err := q.ExecContext(ctx,
			`INSERT INTO inventory_balances
			 (tenant_id, branch_id, location_id, product_id, variant_id, batch_id, qty, avg_cost)
			 VALUES (?,?,?,?,?,?,?,?)
			 ON DUPLICATE KEY UPDATE
			   avg_cost = IF(qty + VALUES(qty) > 0,
			     (qty*avg_cost + VALUES(qty)*VALUES(avg_cost)) / (qty + VALUES(qty)),
			     VALUES(avg_cost)),
			   qty = qty + VALUES(qty)`,
			m.TenantID, m.BranchID, m.LocationID, m.ProductID, m.VariantID, m.BatchID,
			m.Qty, *m.UnitCost)
		return err
	}
	_, err := q.ExecContext(ctx,
		`INSERT INTO inventory_balances
		 (tenant_id, branch_id, location_id, product_id, variant_id, batch_id, qty)
		 VALUES (?,?,?,?,?,?,?)
		 ON DUPLICATE KEY UPDATE qty = qty + VALUES(qty)`,
		m.TenantID, m.BranchID, m.LocationID, m.ProductID, m.VariantID, m.BatchID, m.Qty)
	return err
}

// BalanceFilter narrows the balance list.
type BalanceFilter struct {
	BranchID   uint64
	LocationID uint64
	ProductID  uint64
	LowStock   bool // only rows at/below their reorder level
}

const balanceSelect = `SELECT b.branch_id, b.location_id, b.product_id, b.variant_id, b.batch_id,
	b.qty, b.reserved_qty, b.avg_cost, p.name AS product_name, p.sku AS product_sku,
	p.public_id AS product_public_id, COALESCE(v.public_id,'') AS variant_public_id,
	COALESCE(v.name,'') AS variant_name, l.name AS location_name, l.public_id AS location_public_id,
	br.name AS branch_name, br.public_id AS branch_public_id
 FROM inventory_balances b
 JOIN products p ON p.id=b.product_id
 LEFT JOIN product_variants v ON v.id=b.variant_id
 JOIN locations l ON l.id=b.location_id
 JOIN branches br ON br.id=b.branch_id`

// Balances lists non-zero balances for a tenant, newest-touched first.
func (r *Repo) Balances(ctx context.Context, tenantID uint64, f BalanceFilter, pg httpx.Page) ([]Balance, int, error) {
	where := `b.tenant_id=? AND b.qty<>0`
	args := []any{tenantID}
	if f.BranchID != 0 {
		where += ` AND b.branch_id=?`
		args = append(args, f.BranchID)
	}
	if f.LocationID != 0 {
		where += ` AND b.location_id=?`
		args = append(args, f.LocationID)
	}
	if f.ProductID != 0 {
		where += ` AND b.product_id=?`
		args = append(args, f.ProductID)
	}
	if f.LowStock {
		where += ` AND EXISTS (SELECT 1 FROM reorder_levels rl
			WHERE rl.tenant_id=b.tenant_id AND rl.branch_id=b.branch_id
			  AND rl.product_id=b.product_id AND rl.variant_id=b.variant_id
			  AND b.qty <= rl.min_qty)`
	}
	var total int
	if err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM inventory_balances b WHERE `+where, args...); err != nil {
		return nil, 0, err
	}
	var out []Balance
	err := r.db.SelectContext(ctx, &out, balanceSelect+` WHERE `+where+
		` ORDER BY p.name, l.id LIMIT ? OFFSET ?`, append(args, pg.PerPage, pg.Offset())...)
	return out, total, err
}

// MovementFilter narrows the ledger view.
type MovementFilter struct {
	BranchID  uint64
	ProductID uint64
	Kind      string
	RefType   string
	RefID     string
}

// Movements lists ledger rows, newest first.
func (r *Repo) Movements(ctx context.Context, tenantID uint64, f MovementFilter, pg httpx.Page) ([]Movement, int, error) {
	where := `m.tenant_id=?`
	args := []any{tenantID}
	if f.BranchID != 0 {
		where += ` AND m.branch_id=?`
		args = append(args, f.BranchID)
	}
	if f.ProductID != 0 {
		where += ` AND m.product_id=?`
		args = append(args, f.ProductID)
	}
	if f.Kind != "" {
		where += ` AND m.kind=?`
		args = append(args, f.Kind)
	}
	if f.RefType != "" && f.RefID != "" {
		where += ` AND m.ref_type=? AND m.ref_public_id=?`
		args = append(args, f.RefType, f.RefID)
	}
	var total int
	if err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM inventory_movements m WHERE `+where, args...); err != nil {
		return nil, 0, err
	}
	var out []Movement
	err := r.db.SelectContext(ctx, &out,
		`SELECT m.*, p.name AS product_name, p.sku AS product_sku,
			COALESCE(v.name,'') AS variant_name, l.name AS location_name, br.name AS branch_name
		 FROM inventory_movements m
		 JOIN products p ON p.id=m.product_id
		 LEFT JOIN product_variants v ON v.id=m.variant_id
		 JOIN locations l ON l.id=m.location_id
		 JOIN branches br ON br.id=m.branch_id
		 WHERE `+where+` ORDER BY m.id DESC LIMIT ? OFFSET ?`,
		append(args, pg.PerPage, pg.Offset())...)
	return out, total, err
}

// BranchBalance is the summed quantity for a product across a branch's
// locations (used by counts and low-stock alerts).
func (r *Repo) BranchBalance(ctx context.Context, q db.Querier, tenantID, branchID, productID, variantID, batchID uint64) (decimal.Decimal, error) {
	var qty decimal.NullDecimal
	if err := q.GetContext(ctx, &qty,
		`SELECT SUM(qty) FROM inventory_balances
		 WHERE tenant_id=? AND branch_id=? AND product_id=? AND variant_id=? AND batch_id=?`,
		tenantID, branchID, productID, variantID, batchID); err != nil {
		return decimal.Zero, err
	}
	if !qty.Valid {
		return decimal.Zero, nil
	}
	return qty.Decimal, nil
}

// BatchBalance is one (batch, on-hand) pair used by FEFO allocation.
type BatchBalance struct {
	BatchID uint64
	Qty     decimal.Decimal
}

// BatchBalances returns per-batch on-hand quantities for a product at a
// branch, FEFO ordered (earliest expiry first, unexpired last, then oldest).
func (r *Repo) BatchBalances(ctx context.Context, q db.Querier, tenantID, locationID, productID, variantID uint64) ([]BatchBalance, error) {
	var rows []struct {
		BatchID uint64          `db:"batch_id"`
		Qty     decimal.Decimal `db:"qty"`
	}
	if err := q.SelectContext(ctx, &rows,
		`SELECT b.batch_id, b.qty FROM inventory_balances b
		 LEFT JOIN product_batches pb ON pb.id=b.batch_id
		 WHERE b.tenant_id=? AND b.location_id=? AND b.product_id=? AND b.variant_id=?
		   AND b.batch_id<>0 AND b.qty>0
		 ORDER BY pb.expiry_date IS NULL, pb.expiry_date, pb.received_at`,
		tenantID, locationID, productID, variantID); err != nil {
		return nil, err
	}
	out := make([]BatchBalance, len(rows))
	for i, r := range rows {
		out[i] = BatchBalance{BatchID: r.BatchID, Qty: r.Qty}
	}
	return out, nil
}

// AvgCost returns the weighted-average cost of a product at a branch
// (positive balances only); zero when no stock is held.
func (r *Repo) AvgCost(ctx context.Context, q db.Querier, tenantID, branchID, productID, variantID uint64) (decimal.Decimal, error) {
	var v decimal.NullDecimal
	err := q.GetContext(ctx, &v,
		`SELECT SUM(qty*avg_cost)/SUM(qty) FROM inventory_balances
		 WHERE tenant_id=? AND branch_id=? AND product_id=? AND variant_id=? AND qty>0`,
		tenantID, branchID, productID, variantID)
	if err != nil {
		return decimal.Zero, err
	}
	if !v.Valid {
		return decimal.Zero, nil
	}
	return v.Decimal, nil
}

// ExpectedRows lists balance rows a count covers (all positive balances in
// the branch, optionally one location).
func (r *Repo) ExpectedRows(ctx context.Context, tenantID, branchID uint64, locationID *uint64) ([]Balance, error) {
	where := `b.tenant_id=? AND b.branch_id=? AND b.qty<>0`
	args := []any{tenantID, branchID}
	if locationID != nil {
		where += ` AND b.location_id=?`
		args = append(args, *locationID)
	}
	var out []Balance
	return out, r.db.SelectContext(ctx, &out, balanceSelect+` WHERE `+where+` ORDER BY p.name`, args...)
}

// UpsertBatch finds or creates a batch for a product/variant/batch_no.
func (r *Repo) UpsertBatch(ctx context.Context, q db.Querier, b *Batch) error {
	err := q.GetContext(ctx, b,
		`SELECT * FROM product_batches
		 WHERE tenant_id=? AND product_id=? AND variant_id=? AND batch_no=?`,
		b.TenantID, b.ProductID, b.VariantID, b.BatchNo)
	if err == nil {
		return nil
	}
	if !db.IsNotFound(err) {
		return err
	}
	res, err := q.ExecContext(ctx,
		`INSERT INTO product_batches (tenant_id, product_id, variant_id, batch_no, expiry_date)
		 VALUES (?,?,?,?,?)`, b.TenantID, b.ProductID, b.VariantID, b.BatchNo, b.ExpiryDate)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	b.ID = db.U64(id)
	return nil
}

// Batches lists a product's batches (expiry first).
func (r *Repo) Batches(ctx context.Context, tenantID, productID uint64) ([]Batch, error) {
	var out []Batch
	return out, r.db.SelectContext(ctx, &out,
		`SELECT * FROM product_batches WHERE tenant_id=? AND product_id=?
		 ORDER BY expiry_date IS NULL, expiry_date`, tenantID, productID)
}

// ExpiringRow is one soon-to-expire batch still in stock.
type ExpiringRow struct {
	Batch
	Qty         decimal.Decimal `db:"qty"`
	BranchName  string          `db:"branch_name"`
	ProductName string          `db:"product_name"`
}

// Expiring lists batches with positive stock expiring within days.
func (r *Repo) Expiring(ctx context.Context, tenantID uint64, days int) ([]ExpiringRow, error) {
	var out []ExpiringRow
	return out, r.db.SelectContext(ctx, &out,
		`SELECT pb.*, b.qty, br.name AS branch_name, p.name AS product_name
		 FROM product_batches pb
		 JOIN inventory_balances b ON b.batch_id=pb.id AND b.qty>0
		 JOIN branches br ON br.id=b.branch_id
		 JOIN products p ON p.id=pb.product_id
		 WHERE pb.tenant_id=? AND pb.expiry_date IS NOT NULL
		   AND pb.expiry_date <= DATE_ADD(CURDATE(), INTERVAL ? DAY)
		 ORDER BY pb.expiry_date`, tenantID, days)
}

// ReorderRows lists reorder levels with current branch stock.
func (r *Repo) ReorderRows(ctx context.Context, tenantID, branchID uint64) ([]ReorderRow, error) {
	var out []ReorderRow
	return out, r.db.SelectContext(ctx, &out,
		`SELECT rl.branch_id, rl.product_id, rl.variant_id, rl.min_qty, rl.target_qty,
			p.name AS product_name, p.sku AS product_sku, p.public_id AS product_public_id,
			COALESCE(v.public_id,'') AS variant_public_id, COALESCE(v.name,'') AS variant_name,
			COALESCE((SELECT SUM(b.qty) FROM inventory_balances b
				WHERE b.tenant_id=rl.tenant_id AND b.branch_id=rl.branch_id
				  AND b.product_id=rl.product_id AND b.variant_id=rl.variant_id),0) AS qty
		 FROM reorder_levels rl
		 JOIN products p ON p.id=rl.product_id
		 LEFT JOIN product_variants v ON v.id=rl.variant_id
		 WHERE rl.tenant_id=? AND rl.branch_id=? ORDER BY p.name`, tenantID, branchID)
}

// ReorderRow is a reorder level plus its current branch stock.
type ReorderRow struct {
	ReorderLevel
	ProductName     string          `db:"product_name"`
	ProductSKU      string          `db:"product_sku"`
	ProductPublicID string          `db:"product_public_id"`
	VariantPublicID string          `db:"variant_public_id"`
	VariantName     string          `db:"variant_name"`
	Qty             decimal.Decimal `db:"qty"`
}

// Valuation is the stock-on-hand value for a branch at weighted average cost.
type Valuation struct {
	BranchID       uint64          `db:"branch_id"`
	BranchPublicID string          `db:"branch_public_id"`
	BranchName     string          `db:"branch_name"`
	SkuCount       int             `db:"sku_count"`
	Units          decimal.Decimal `db:"units"`
	Value          decimal.Decimal `db:"value"`
}

// Valuations sums balance values per branch.
func (r *Repo) Valuations(ctx context.Context, tenantID uint64) ([]Valuation, error) {
	var out []Valuation
	return out, r.db.SelectContext(ctx, &out,
		`SELECT b.branch_id, br.public_id AS branch_public_id, br.name AS branch_name,
			COUNT(DISTINCT b.product_id, b.variant_id) AS sku_count,
			COALESCE(SUM(b.qty),0) AS units, COALESCE(SUM(b.qty*b.avg_cost),0) AS value
		 FROM inventory_balances b JOIN branches br ON br.id=b.branch_id
		 WHERE b.tenant_id=? AND b.qty>0
		 GROUP BY b.branch_id, br.name ORDER BY br.name`, tenantID)
}

// ---- stock projection (catalog StockSource) --------------------------------

// TotalByProduct sums on-hand qty per product across the tenant.
func (r *Repo) TotalByProduct(ctx context.Context, tenantID uint64) (map[uint64]decimal.Decimal, error) {
	var rows []struct {
		ProductID uint64          `db:"product_id"`
		Qty       decimal.Decimal `db:"qty"`
	}
	if err := r.db.SelectContext(ctx, &rows,
		`SELECT product_id, SUM(qty) AS qty FROM inventory_balances
		 WHERE tenant_id=? GROUP BY product_id`, tenantID); err != nil {
		return nil, err
	}
	out := make(map[uint64]decimal.Decimal, len(rows))
	for _, row := range rows {
		out[row.ProductID] = row.Qty
	}
	return out, nil
}

// TotalByProductBranch sums on-hand qty per (product, branch).
func (r *Repo) TotalByProductBranch(ctx context.Context, tenantID uint64) (map[catalog.ProductBranch]decimal.Decimal, error) {
	var rows []struct {
		ProductID uint64          `db:"product_id"`
		BranchID  uint64          `db:"branch_id"`
		Qty       decimal.Decimal `db:"qty"`
	}
	if err := r.db.SelectContext(ctx, &rows,
		`SELECT product_id, branch_id, SUM(qty) AS qty FROM inventory_balances
		 WHERE tenant_id=? GROUP BY product_id, branch_id`, tenantID); err != nil {
		return nil, err
	}
	out := make(map[catalog.ProductBranch]decimal.Decimal, len(rows))
	for _, row := range rows {
		out[catalog.ProductBranch{ProductID: row.ProductID, BranchID: row.BranchID}] = row.Qty
	}
	return out, nil
}

// NetByDay sums signed movement qty per calendar day per (product, branch)
// since t — the catalogue trend chart's data.
func (r *Repo) NetByDay(ctx context.Context, tenantID uint64, since time.Time) (map[string]map[catalog.ProductBranch]decimal.Decimal, error) {
	var rows []struct {
		Day       string          `db:"day"`
		ProductID uint64          `db:"product_id"`
		BranchID  uint64          `db:"branch_id"`
		Net       decimal.Decimal `db:"net"`
	}
	if err := r.db.SelectContext(ctx, &rows,
		`SELECT DATE(created_at) AS day, product_id, branch_id, SUM(qty) AS net
		 FROM inventory_movements WHERE tenant_id=? AND created_at>=?
		 GROUP BY day, product_id, branch_id ORDER BY day`, tenantID, since); err != nil {
		return nil, err
	}
	out := map[string]map[catalog.ProductBranch]decimal.Decimal{}
	for _, row := range rows {
		if out[row.Day] == nil {
			out[row.Day] = map[catalog.ProductBranch]decimal.Decimal{}
		}
		out[row.Day][catalog.ProductBranch{ProductID: row.ProductID, BranchID: row.BranchID}] = row.Net
	}
	return out, nil
}

// ---- negative stock ---------------------------------------------------------

// LockBalanceQty locks the balance row a movement touches (FOR UPDATE) and
// returns its current qty, zero when the row does not exist yet.
func (r *Repo) LockBalanceQty(ctx context.Context, q db.Querier, m Movement) (decimal.Decimal, error) {
	var qty decimal.Decimal
	err := q.GetContext(ctx, &qty,
		`SELECT qty FROM inventory_balances
		 WHERE tenant_id=? AND location_id=? AND product_id=? AND variant_id=? AND batch_id=?
		 FOR UPDATE`, m.TenantID, m.LocationID, m.ProductID, m.VariantID, m.BatchID)
	if db.IsNotFound(err) {
		return decimal.Zero, nil
	}
	return qty, err
}

// ---- serialized items --------------------------------------------------------

// InsertSerials registers received serialised units inside q's transaction.
func (r *Repo) InsertSerials(ctx context.Context, q db.Querier, rows []Serial) error {
	for i := range rows {
		s := &rows[i]
		if _, err := q.ExecContext(ctx,
			`INSERT INTO inventory_serials
			 (tenant_id, branch_id, location_id, product_id, variant_id,
			  serial_no, imei1, imei2, status, ref_type, ref_public_id)
			 VALUES (?,?,?,?,?,?,?,?,'in_stock',?,?)`,
			s.TenantID, s.BranchID, s.LocationID, s.ProductID, s.VariantID,
			s.SerialNo, s.IMEI1, s.IMEI2, s.RefType, s.RefPublicID); err != nil {
			if db.IsDuplicate(err) {
				return ErrDuplicateSerial
			}
			return err
		}
	}
	return nil
}

const serialSelect = `SELECT s.*, p.public_id AS product_public_id, p.name AS product_name,
	p.sku AS product_sku, br.name AS branch_name, l.name AS location_name
 FROM inventory_serials s
 JOIN products p ON p.id=s.product_id
 JOIN branches br ON br.id=s.branch_id
 JOIN locations l ON l.id=s.location_id`

// Serials lists serialized units, optionally filtered.
func (r *Repo) Serials(ctx context.Context, tenantID uint64, f SerialFilter, pg httpx.Page) ([]Serial, int, error) {
	where := `s.tenant_id=?`
	args := []any{tenantID}
	if f.BranchID != 0 {
		where += ` AND s.branch_id=?`
		args = append(args, f.BranchID)
	}
	if f.ProductID != 0 {
		where += ` AND s.product_id=?`
		args = append(args, f.ProductID)
	}
	if f.Status != "" {
		where += ` AND s.status=?`
		args = append(args, f.Status)
	}
	var total int
	if err := r.db.GetContext(ctx, &total,
		`SELECT COUNT(*) FROM inventory_serials s WHERE `+where, args...); err != nil {
		return nil, 0, err
	}
	var out []Serial
	if err := r.db.SelectContext(ctx, &out,
		serialSelect+` WHERE `+where+` ORDER BY s.id DESC LIMIT ? OFFSET ?`,
		append(args, pg.PerPage, pg.Offset())...); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

// SerialFilter narrows the serial list.
type SerialFilter struct {
	BranchID  uint64
	ProductID uint64
	Status    string
}

// LookupSerial finds one unit by serial number or IMEI for till scanning.
func (r *Repo) LookupSerial(ctx context.Context, tenantID uint64, code string) (Serial, error) {
	var s Serial
	err := r.db.GetContext(ctx, &s,
		serialSelect+` WHERE s.tenant_id=? AND (s.serial_no=? OR s.imei1=? OR s.imei2=?) LIMIT 1`,
		tenantID, code, code, code)
	if db.IsNotFound(err) {
		return s, ErrSerialNotFound
	}
	return s, err
}

// SerialByCodeForUpdate locks one serialized unit by serial number or IMEI
// inside q's transaction. Callers must check status/branch before mutating.
func (r *Repo) SerialByCodeForUpdate(ctx context.Context, q db.Querier, tenantID uint64, code string) (Serial, error) {
	var s Serial
	err := q.GetContext(ctx, &s,
		`SELECT * FROM inventory_serials
		 WHERE tenant_id=? AND (serial_no=? OR imei1=? OR imei2=?) LIMIT 1 FOR UPDATE`,
		tenantID, code, code, code)
	if db.IsNotFound(err) {
		return s, ErrSerialNotFound
	}
	return s, err
}

// MarkSerialSold flips a locked unit to sold and stamps the moving document.
// Fails cleanly when the row is not in stock.
func (r *Repo) MarkSerialSold(ctx context.Context, q db.Querier, serialID uint64, refType, refPublicID string) error {
	res, err := q.ExecContext(ctx,
		`UPDATE inventory_serials SET status='sold', ref_type=?, ref_public_id=?
		 WHERE id=? AND status='in_stock'`,
		refType, refPublicID, serialID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrSerialNotInStock
	}
	return nil
}

// MarkSerialInStock returns a sold unit to stock when its sale is voided.
// Guards on the owning document so a restock can never free a unit another
// sale sold.
func (r *Repo) MarkSerialInStock(ctx context.Context, q db.Querier, serialID uint64, refPublicID string) error {
	res, err := q.ExecContext(ctx,
		`UPDATE inventory_serials SET status='in_stock', ref_type=NULL, ref_public_id=NULL
		 WHERE id=? AND status='sold' AND ref_type='sale' AND ref_public_id=?`,
		serialID, refPublicID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrSerialNotInStock
	}
	return nil
}

// AvailableQty sums sellable stock (qty − reserved) for a product at a branch
// across all its locations.
func (r *Repo) AvailableQty(ctx context.Context, q db.Querier, tenantID, branchID, productID, variantID uint64) (decimal.Decimal, error) {
	var qty decimal.NullDecimal
	err := q.GetContext(ctx, &qty,
		`SELECT COALESCE(SUM(qty - reserved_qty), 0) FROM inventory_balances
		 WHERE tenant_id=? AND branch_id=? AND product_id=? AND variant_id=?`,
		tenantID, branchID, productID, variantID)
	if err != nil {
		return decimal.Zero, err
	}
	return qty.Decimal, nil
}

// AddReserved adjusts reserved_qty by a signed delta, guarded so reserved
// stock never exceeds on-hand (reserve) or drops below zero (release). m
// carries the balance-row key.
func (r *Repo) AddReserved(ctx context.Context, q db.Querier, m Movement, delta decimal.Decimal) error {
	res, err := q.ExecContext(ctx,
		`UPDATE inventory_balances
		 SET reserved_qty = reserved_qty + ?
		 WHERE tenant_id=? AND location_id=? AND product_id=? AND variant_id=? AND batch_id=?
		   AND reserved_qty + ? >= 0 AND reserved_qty + ? <= qty`,
		delta, m.TenantID, m.LocationID, m.ProductID, m.VariantID, m.BatchID, delta, delta)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNegativeStock
	}
	return nil
}
