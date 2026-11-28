package catalog

import (
	"context"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
)

// ProductRepo is the products store (plus variants, barcodes, components,
// images — all child rows of a product).
type ProductRepo struct {
	db *sqlx.DB
}

// NewProductRepo builds a ProductRepo.
func NewProductRepo(conn *sqlx.DB) *ProductRepo { return &ProductRepo{db: conn} }

const prodCols = `id, tenant_id, public_id, sku, name, description, kind, tracking_mode,
	category_id, brand_id, unit_id, sell_by, price, cost, vat_rate, tax_category, deposit,
	track_stock, attributes, status, created_at, updated_at`

// ListFilter narrows a product list.
type ListFilter struct {
	Query      string
	CategoryID uint64 // public-id resolved by the service
	BrandID    uint64 // public-id resolved by the handler
	Kind       string
	Status     string
}

// ListRow is a product plus its resolved taxonomy names for list display.
type ListRow struct {
	Product
	CategoryPublicID *string          `db:"category_public_id"`
	CategoryName     *string          `db:"category_name"`
	BrandPublicID    *string          `db:"brand_public_id"`
	BrandName        *string          `db:"brand_name"`
	UnitCode         *string          `db:"unit_code"`
	ImageID          *uint64          `db:"image_id"`
	Stock            *decimal.Decimal `db:"stock"`
	LowStock         bool             `db:"low_stock"`
}

// List returns a page of products matching f with taxonomy names resolved.
func (r *ProductRepo) List(ctx context.Context, tenantID uint64, f ListFilter, p httpx.Page) ([]ListRow, int, error) {
	where := `p.tenant_id = ?`
	args := []any{tenantID}
	if f.Query != "" {
		where += ` AND (p.name LIKE ? OR p.sku LIKE ?)`
		args = append(args, "%"+f.Query+"%", "%"+f.Query+"%")
	}
	if f.CategoryID != 0 {
		where += ` AND p.category_id = ?`
		args = append(args, f.CategoryID)
	}
	if f.BrandID != 0 {
		where += ` AND p.brand_id = ?`
		args = append(args, f.BrandID)
	}
	if f.Kind != "" {
		where += ` AND p.kind = ?`
		args = append(args, f.Kind)
	}
	if f.Status != "" {
		where += ` AND p.status = ?`
		args = append(args, f.Status)
	}
	var total int
	if err := r.db.GetContext(ctx, &total,
		`SELECT COUNT(*) FROM products p WHERE `+where, args...); err != nil {
		return nil, 0, err
	}
	var out []ListRow
	err := r.db.SelectContext(ctx, &out,
		`SELECT p.`+strings.ReplaceAll(prodCols, ", ", ", p.")+`,
				c.public_id AS category_public_id, c.name AS category_name,
				b.public_id AS brand_public_id, b.name AS brand_name,
				u.code AS unit_code,
				(SELECT i.id FROM product_images i WHERE i.product_id = p.id
				 ORDER BY i.sort, i.id LIMIT 1) AS image_id,
				-- Stock/low-stock are filled by the service's StockSource
				-- (Phase 5 inventory); until then they stay null/false.
				NULL AS stock, 0 AS low_stock
		 FROM products p
		 LEFT JOIN categories c ON c.id = p.category_id
		 LEFT JOIN brands b ON b.id = p.brand_id
		 LEFT JOIN units u ON u.id = p.unit_id
		 WHERE `+where+` ORDER BY p.name LIMIT ? OFFSET ?`,
		append(args, p.Limit(), p.Offset())...)
	return out, total, err
}

// ByPublicID loads a product without its child rows.
func (r *ProductRepo) ByPublicID(ctx context.Context, tenantID uint64, publicID string) (Product, error) {
	var p Product
	err := r.db.GetContext(ctx, &p,
		`SELECT `+prodCols+` FROM products WHERE tenant_id = ? AND public_id = ?`, tenantID, publicID)
	return p, err
}

// ByID loads a product by internal id, scoped to a tenant.
func (r *ProductRepo) ByID(ctx context.Context, tenantID, id uint64) (Product, error) {
	var p Product
	err := r.db.GetContext(ctx, &p,
		`SELECT `+prodCols+` FROM products WHERE tenant_id = ? AND id = ?`, tenantID, id)
	return p, err
}

// BySKU finds a product by SKU.
func (r *ProductRepo) BySKU(ctx context.Context, tenantID uint64, sku string) (Product, error) {
	var p Product
	err := r.db.GetContext(ctx, &p,
		`SELECT `+prodCols+` FROM products WHERE tenant_id = ? AND sku = ?`, tenantID, sku)
	return p, err
}

// Create inserts a product inside tx and hydrates it.
func (r *ProductRepo) Create(ctx context.Context, q db.Querier, p *Product) error {
	res, err := q.ExecContext(ctx,
		`INSERT INTO products (tenant_id, public_id, sku, name, description, kind, tracking_mode,
			category_id, brand_id, unit_id, sell_by, price, cost, vat_rate, tax_category, deposit,
			track_stock, attributes, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.TenantID, p.PublicID, p.SKU, p.Name, p.Description, p.Kind, p.TrackingMode,
		p.CategoryID, p.BrandID, p.UnitID, p.SellBy, p.Price, p.Cost, p.VatRate, p.TaxCategory,
		p.Deposit, p.TrackStock, p.Attributes, p.Status)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	p.ID = db.U64(id)
	// Hydrate inside the same querier so callers in a transaction see the row.
	var fresh Product
	if err := q.GetContext(ctx, &fresh,
		`SELECT `+prodCols+` FROM products WHERE tenant_id = ? AND public_id = ?`,
		p.TenantID, p.PublicID); err != nil {
		return err
	}
	*p = fresh
	return nil
}

// Update rewrites the editable columns of a product inside tx.
func (r *ProductRepo) Update(ctx context.Context, q db.Querier, p *Product) error {
	_, err := q.ExecContext(ctx,
		`UPDATE products SET sku = ?, name = ?, description = ?, kind = ?, tracking_mode = ?,
			category_id = ?, brand_id = ?, unit_id = ?, sell_by = ?, price = ?, cost = ?, vat_rate = ?,
			tax_category = ?, deposit = ?, track_stock = ?, attributes = ?, status = ? WHERE id = ?`,
		p.SKU, p.Name, p.Description, p.Kind, p.TrackingMode, p.CategoryID, p.BrandID, p.UnitID,
		p.SellBy, p.Price, p.Cost, p.VatRate, p.TaxCategory, p.Deposit, p.TrackStock,
		p.Attributes, p.Status, p.ID)
	return err
}

// Archive soft-deletes a product.
func (r *ProductRepo) Archive(ctx context.Context, id uint64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE products SET status = 'archived' WHERE id = ?`, id)
	return err
}

const variantCols = `id, tenant_id, product_id, public_id, sku, name, price, attributes`

// VariantsOf returns a product's variants.
func (r *ProductRepo) VariantsOf(ctx context.Context, productID uint64) ([]Variant, error) {
	var out []Variant
	err := r.db.SelectContext(ctx, &out,
		`SELECT `+variantCols+` FROM product_variants WHERE product_id = ? ORDER BY id`, productID)
	return out, err
}

// ReplaceVariants deletes all variants of a product and inserts vs inside tx.
func (r *ProductRepo) ReplaceVariants(ctx context.Context, q db.Querier, tenantID, productID uint64, vs []Variant) error {
	if _, err := q.ExecContext(ctx,
		`DELETE FROM product_variants WHERE product_id = ?`, productID); err != nil {
		return err
	}
	for i := range vs {
		vs[i].TenantID = tenantID
		vs[i].ProductID = productID
		res, err := q.ExecContext(ctx,
			`INSERT INTO product_variants (tenant_id, product_id, public_id, sku, name, price, attributes)
			 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			tenantID, productID, vs[i].PublicID, vs[i].SKU, vs[i].Name, vs[i].Price, vs[i].Attributes)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		vs[i].ID = db.U64(id)
	}
	return nil
}

const barcodeCols = `id, tenant_id, product_id, variant_id, barcode, pack_qty`

// BarcodesOf returns a product's barcodes.
func (r *ProductRepo) BarcodesOf(ctx context.Context, productID uint64) ([]Barcode, error) {
	var out []Barcode
	err := r.db.SelectContext(ctx, &out,
		`SELECT `+barcodeCols+` FROM product_barcodes WHERE product_id = ? ORDER BY id`, productID)
	return out, err
}

// BarcodeByCode finds the barcode row for a code, scoped to a tenant.
func (r *ProductRepo) BarcodeByCode(ctx context.Context, tenantID uint64, code string) (Barcode, error) {
	var b Barcode
	err := r.db.GetContext(ctx, &b,
		`SELECT `+barcodeCols+` FROM product_barcodes WHERE tenant_id = ? AND barcode = ?`,
		tenantID, code)
	return b, err
}

// ReplaceBarcodes rewrites a product's barcode rows inside tx.
func (r *ProductRepo) ReplaceBarcodes(ctx context.Context, q db.Querier, tenantID, productID uint64, bs []Barcode) error {
	if _, err := q.ExecContext(ctx,
		`DELETE FROM product_barcodes WHERE product_id = ?`, productID); err != nil {
		return err
	}
	for i := range bs {
		_, err := q.ExecContext(ctx,
			`INSERT INTO product_barcodes (tenant_id, product_id, variant_id, barcode, pack_qty)
			 VALUES (?, ?, ?, ?, ?)`,
			tenantID, productID, bs[i].VariantID, bs[i].Code, bs[i].PackQty)
		if err != nil {
			return err
		}
	}
	return nil
}

// ComponentsOf returns a composite product's ingredient rows with names.
func (r *ProductRepo) ComponentsOf(ctx context.Context, productID uint64) ([]Component, error) {
	var rows []struct {
		ProductID   uint64          `db:"product_id"`
		ComponentID uint64          `db:"component_id"`
		Qty         decimal.Decimal `db:"qty"`
		PublicID    string          `db:"public_id"`
		SKU         string          `db:"sku"`
		Name        string          `db:"name"`
	}
	err := r.db.SelectContext(ctx, &rows,
		`SELECT c.product_id, c.component_id, c.qty, p.public_id, p.sku, p.name
		 FROM product_components c JOIN products p ON p.id = c.component_id
		 WHERE c.product_id = ? ORDER BY p.name`, productID)
	if err != nil {
		return nil, err
	}
	out := make([]Component, len(rows))
	for i, row := range rows {
		out[i] = Component{ProductID: row.ProductID, ComponentID: row.ComponentID,
			Qty: row.Qty, ComponentPublicID: row.PublicID, ComponentSKU: row.SKU, ComponentName: row.Name}
	}
	return out, nil
}

// ReplaceComponents rewrites a product's component list inside tx.
func (r *ProductRepo) ReplaceComponents(ctx context.Context, q db.Querier, productID uint64, cs []Component) error {
	if _, err := q.ExecContext(ctx,
		`DELETE FROM product_components WHERE product_id = ?`, productID); err != nil {
		return err
	}
	for _, c := range cs {
		if _, err := q.ExecContext(ctx,
			`INSERT INTO product_components (product_id, component_id, qty) VALUES (?, ?, ?)`,
			productID, c.ComponentID, c.Qty); err != nil {
			return err
		}
	}
	return nil
}

// KindOf returns a product's kind — used to forbid composite components.
func (r *ProductRepo) KindOf(ctx context.Context, tenantID, id uint64) (string, error) {
	var kind string
	err := r.db.GetContext(ctx, &kind,
		`SELECT kind FROM products WHERE tenant_id = ? AND id = ?`, tenantID, id)
	return kind, err
}

const imageCols = `id, product_id, path, sort`

// ImagesOf returns a product's images.
func (r *ProductRepo) ImagesOf(ctx context.Context, productID uint64) ([]Image, error) {
	var out []Image
	err := r.db.SelectContext(ctx, &out,
		`SELECT `+imageCols+` FROM product_images WHERE product_id = ? ORDER BY sort, id`, productID)
	return out, err
}

// AddImage records a stored image and returns its id.
func (r *ProductRepo) AddImage(ctx context.Context, img *Image) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO product_images (product_id, path, sort) VALUES (?, ?, ?)`,
		img.ProductID, img.Path, img.Sort)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	img.ID = db.U64(id)
	return nil
}

// ImageByID loads one image row.
func (r *ProductRepo) ImageByID(ctx context.Context, id uint64) (Image, error) {
	var img Image
	err := r.db.GetContext(ctx, &img,
		`SELECT `+imageCols+` FROM product_images WHERE id = ?`, id)
	return img, err
}

// DeleteImage removes an image row.
func (r *ProductRepo) DeleteImage(ctx context.Context, id uint64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM product_images WHERE id = ?`, id)
	return err
}

// ExportRows returns flat rows for CSV export in SKU order.
func (r *ProductRepo) ExportRows(ctx context.Context, tenantID uint64) ([]ExportRow, error) {
	var rows []ExportRow
	err := r.db.SelectContext(ctx, &rows,
		`SELECT p.sku, p.name, p.kind, p.tracking_mode, p.sell_by, p.price, p.cost, p.vat_rate,
				p.tax_category, p.deposit,
				p.track_stock, p.status, c.name AS category, b.name AS brand, u.code AS unit,
				(SELECT GROUP_CONCAT(bc.barcode ORDER BY bc.id SEPARATOR '|')
				 FROM product_barcodes bc WHERE bc.product_id = p.id) AS barcodes,
				(SELECT GROUP_CONCAT(CONCAT(cp.sku, ':', c.qty + 0) ORDER BY c.id SEPARATOR '|')
				 FROM product_components c JOIN products cp ON cp.id = c.component_id
				 WHERE c.product_id = p.id) AS components
		 FROM products p
		 LEFT JOIN categories c ON c.id = p.category_id
		 LEFT JOIN brands b ON b.id = p.brand_id
		 LEFT JOIN units u ON u.id = p.unit_id
		 WHERE p.tenant_id = ? AND p.status <> 'archived'
		 ORDER BY p.sku`, tenantID)
	return rows, err
}

// ExportRow is one flat CSV line.
type ExportRow struct {
	SKU          string  `db:"sku"`
	Name         string  `db:"name"`
	Kind         string  `db:"kind"`
	TrackingMode string  `db:"tracking_mode"`
	SellBy       string  `db:"sell_by"`
	Price        string  `db:"price"`
	Cost         *string `db:"cost"`
	VatRate      *string `db:"vat_rate"`
	TaxCategory  string  `db:"tax_category"`
	Deposit      *string `db:"deposit"`
	TrackStock   bool    `db:"track_stock"`
	Status       string  `db:"status"`
	Category     *string `db:"category"`
	Brand        *string `db:"brand"`
	Unit         *string `db:"unit"`
	Barcodes     *string `db:"barcodes"`
	Components   *string `db:"components"`
}

// SuppliersOf returns a product's supplier links with names resolved.
func (r *ProductRepo) SuppliersOf(ctx context.Context, productID uint64) ([]ProductSupplier, error) {
	var rows []struct {
		ProductID    uint64           `db:"product_id"`
		SupplierID   uint64           `db:"supplier_id"`
		SupplierSKU  string           `db:"supplier_sku"`
		Cost         *decimal.Decimal `db:"cost"`
		LeadTimeDays int              `db:"lead_time_days"`
		IsPreferred  bool             `db:"is_preferred"`
		PublicID     string           `db:"public_id"`
		Name         string           `db:"name"`
	}
	err := r.db.SelectContext(ctx, &rows,
		`SELECT ps.product_id, ps.supplier_id, ps.supplier_sku, ps.cost, ps.lead_time_days,
				ps.is_preferred, s.public_id, s.name
		 FROM product_suppliers ps JOIN suppliers s ON s.id = ps.supplier_id
		 WHERE ps.product_id = ? ORDER BY ps.is_preferred DESC, s.name`, productID)
	if err != nil {
		return nil, err
	}
	out := make([]ProductSupplier, len(rows))
	for i, row := range rows {
		out[i] = ProductSupplier{ProductID: row.ProductID, SupplierID: row.SupplierID,
			SupplierSKU: row.SupplierSKU, Cost: row.Cost, LeadTimeDays: row.LeadTimeDays,
			IsPreferred: row.IsPreferred, SupplierPublicID: row.PublicID, SupplierName: row.Name}
	}
	return out, nil
}

// ReplaceSuppliers rewrites a product's supplier links inside tx.
func (r *ProductRepo) ReplaceSuppliers(ctx context.Context, q db.Querier, productID uint64, ps []ProductSupplier) error {
	if _, err := q.ExecContext(ctx,
		`DELETE FROM product_suppliers WHERE product_id = ?`, productID); err != nil {
		return err
	}
	for _, s := range ps {
		if _, err := q.ExecContext(ctx,
			`INSERT INTO product_suppliers (product_id, supplier_id, supplier_sku, cost, lead_time_days, is_preferred)
			 VALUES (?, ?, ?, ?, ?, ?)`,
			productID, s.SupplierID, s.SupplierSKU, s.Cost, s.LeadTimeDays, s.IsPreferred); err != nil {
			return err
		}
	}
	return nil
}

// ReorderOf returns a product's per-branch reorder levels, names resolved.
func (r *ProductRepo) ReorderOf(ctx context.Context, tenantID, productID uint64) ([]ReorderLevel, error) {
	var rows []struct {
		BranchID      uint64          `db:"branch_id"`
		ProductID     uint64          `db:"product_id"`
		VariantID     uint64          `db:"variant_id"`
		MinQty        decimal.Decimal `db:"min_qty"`
		TargetQty     decimal.Decimal `db:"target_qty"`
		BranchPublic  string          `db:"branch_public_id"`
		BranchName    string          `db:"branch_name"`
		VariantPublic *string         `db:"variant_public_id"`
	}
	err := r.db.SelectContext(ctx, &rows,
		`SELECT rl.branch_id, rl.product_id, rl.variant_id, rl.min_qty, rl.target_qty,
				b.public_id AS branch_public_id, b.name AS branch_name,
				v.public_id AS variant_public_id
		 FROM reorder_levels rl
		 JOIN branches b ON b.id = rl.branch_id
		 LEFT JOIN product_variants v ON v.id = rl.variant_id
		 WHERE rl.tenant_id = ? AND rl.product_id = ? ORDER BY b.name`, tenantID, productID)
	if err != nil {
		return nil, err
	}
	out := make([]ReorderLevel, len(rows))
	for i, row := range rows {
		out[i] = ReorderLevel{BranchID: row.BranchID, ProductID: row.ProductID, VariantID: row.VariantID,
			MinQty: row.MinQty, TargetQty: row.TargetQty,
			BranchPublicID: row.BranchPublic, BranchName: row.BranchName, VariantPublicID: row.VariantPublic}
	}
	return out, nil
}

// ReplaceReorder rewrites a product's reorder levels inside tx.
func (r *ProductRepo) ReplaceReorder(ctx context.Context, q db.Querier, tenantID, productID uint64, levels []ReorderLevel) error {
	if _, err := q.ExecContext(ctx,
		`DELETE FROM reorder_levels WHERE tenant_id = ? AND product_id = ?`, tenantID, productID); err != nil {
		return err
	}
	for _, l := range levels {
		if _, err := q.ExecContext(ctx,
			`INSERT INTO reorder_levels (tenant_id, branch_id, product_id, variant_id, min_qty, target_qty)
			 VALUES (?, ?, ?, ?, ?, ?)`,
			tenantID, l.BranchID, productID, l.VariantID, l.MinQty, l.TargetQty); err != nil {
			return err
		}
	}
	return nil
}
