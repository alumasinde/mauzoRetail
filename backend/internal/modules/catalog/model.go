// Package catalog owns the tenant's sellable data: categories, brands, units
// of measure, products with variants/barcodes/components and images, plus the
// barcode lookup the POS uses at scan time. Stock on shelves is Phase 5;
// this module never stores quantities.
package catalog

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// Product kinds.
const (
	KindStandard  = "standard"
	KindService   = "service"
	KindPackaged  = "packaged"
	KindComposite = "composite"
)

// Tracking modes â€” how inventory (Phase 5) tracks this product's stock.
const (
	TrackQuantity   = "quantity"   // plain counted stock
	TrackVariant    = "variant"    // per-variant rows
	TrackSerialized = "serialized" // one row per serial / dual-IMEI unit
	TrackBatch      = "batch"      // lot-tracked with expiry (FEFO)
	TrackWeighted   = "weighted"   // measured mass per sale
	TrackLength     = "length"     // measured length per sale
	TrackComposite  = "composite"  // stock derives from components
)

// TrackingModes lists every valid tracking mode.
var TrackingModes = []string{
	TrackQuantity, TrackVariant, TrackSerialized, TrackBatch,
	TrackWeighted, TrackLength, TrackComposite,
}

// Sell modes.
const (
	SellByUnit   = "unit"
	SellByWeight = "weight"
	SellByLength = "length"
)

// Tax categories on a product (KRA VAT classes). Whether prices include VAT
// is a tenant setting (tax.prices_include_vat), not a per-product flag.
const (
	TaxStandard  = "standard"
	TaxZeroRated = "zero_rated"
	TaxExempt    = "exempt"
)

// TaxCategories lists every valid tax category.
var TaxCategories = []string{TaxStandard, TaxZeroRated, TaxExempt}

// Product statuses.
const (
	StatusActive   = "active"
	StatusArchived = "archived"
)

// Unit kinds.
const (
	UnitKindCount  = "count"
	UnitKindMass   = "mass"
	UnitKindVolume = "volume"
	UnitKindLength = "length"
	UnitKindTime   = "time"
)

// Category is a node in the tenant's category tree; roots are departments.
type Category struct {
	ID        uint64    `db:"id"`
	TenantID  uint64    `db:"tenant_id"`
	PublicID  string    `db:"public_id"`
	ParentID  *uint64   `db:"parent_id"`
	Name      string    `db:"name"`
	Sort      int       `db:"sort"`
	CreatedAt time.Time `db:"created_at"`
	// ProductCount is populated by ListCategories only.
	ProductCount int `db:"product_count"`
}

// Brand is a flat product brand label.
type Brand struct {
	ID        uint64    `db:"id"`
	TenantID  uint64    `db:"tenant_id"`
	PublicID  string    `db:"public_id"`
	Name      string    `db:"name"`
	CreatedAt time.Time `db:"created_at"`
	// ProductCount is populated by ListBrands only.
	ProductCount int `db:"product_count"`
}

// Unit is a unit of measure. TenantID nil marks a shared built-in.
// Factor-to-base converts inside a Kind: qty*Factor is the base-unit amount.
type Unit struct {
	ID         uint64           `db:"id"`
	TenantID   *uint64          `db:"tenant_id"`
	Code       string           `db:"code"`
	Name       string           `db:"name"`
	Kind       string           `db:"kind"`
	BaseUnitID *uint64          `db:"base_unit_id"`
	Factor     *decimal.Decimal `db:"factor"`
}

// Product is one sellable thing (or a service).
type Product struct {
	ID           uint64           `db:"id"`
	TenantID     uint64           `db:"tenant_id"`
	PublicID     string           `db:"public_id"`
	SKU          string           `db:"sku"`
	Name         string           `db:"name"`
	Description  *string          `db:"description"`
	Kind         string           `db:"kind"`
	TrackingMode string           `db:"tracking_mode"`
	CategoryID   *uint64          `db:"category_id"`
	BrandID      *uint64          `db:"brand_id"`
	UnitID       *uint64          `db:"unit_id"`
	SellBy       string           `db:"sell_by"`
	Price        decimal.Decimal  `db:"price"`
	Cost         *decimal.Decimal `db:"cost"`
	VatRate      *decimal.Decimal `db:"vat_rate"`
	TaxCategory  string           `db:"tax_category"`
	Deposit      *decimal.Decimal `db:"deposit"`
	TrackStock   bool             `db:"track_stock"`
	Attributes   *json.RawMessage `db:"attributes"`
	Status       string           `db:"status"`
	CreatedAt    time.Time        `db:"created_at"`
	UpdatedAt    time.Time        `db:"updated_at"`

	// Hydrated on single-product reads only.
	Variants      []Variant         `db:"-"`
	Barcodes      []Barcode         `db:"-"`
	Components    []Component       `db:"-"`
	Images        []Image           `db:"-"`
	Suppliers     []ProductSupplier `db:"-"`
	ReorderLevels []ReorderLevel    `db:"-"`

	// Resolved references for responses (list join or hydration).
	CategoryPublicID *string `db:"-"`
	BrandPublicID    *string `db:"-"`
	UnitCode         *string `db:"-"`
}

// Variant is a purchasable option of a product (size, colour, pack).
type Variant struct {
	ID         uint64           `db:"id"`
	TenantID   uint64           `db:"tenant_id"`
	ProductID  uint64           `db:"product_id"`
	PublicID   string           `db:"public_id"`
	SKU        *string          `db:"sku"`
	Name       string           `db:"name"`
	Price      *decimal.Decimal `db:"price"`
	Attributes *json.RawMessage `db:"attributes"`
}

// Barcode is one scannable code; PackQty>1 sells multiple units per scan.
type Barcode struct {
	ID        uint64          `db:"id"`
	TenantID  uint64          `db:"tenant_id"`
	ProductID uint64          `db:"product_id"`
	VariantID *uint64         `db:"variant_id"`
	Code      string          `db:"barcode"`
	PackQty   decimal.Decimal `db:"pack_qty"`
}

// Component is one ingredient row of a composite product.
type Component struct {
	ProductID   uint64          `db:"product_id"`
	ComponentID uint64          `db:"component_id"`
	Qty         decimal.Decimal `db:"qty"`

	// Hydrated for responses.
	ComponentPublicID string `db:"-"`
	ComponentSKU      string `db:"-"`
	ComponentName     string `db:"-"`
}

// Image is a stored product photo; Path is an ImageStore key, not a URL.
type Image struct {
	ID        uint64 `db:"id"`
	ProductID uint64 `db:"product_id"`
	Path      string `db:"path"`
	Sort      int    `db:"sort"`
}

// Supplier is a vendor the tenant buys from (the `suppliers` module).
type Supplier struct {
	ID           uint64           `db:"id"`
	TenantID     uint64           `db:"tenant_id"`
	PublicID     string           `db:"public_id"`
	Name         string           `db:"name"`
	Phone        *string          `db:"phone"`
	Email        *string          `db:"email"`
	TaxPIN       *string          `db:"tax_pin"` // KRA PIN
	PaymentTerms *string          `db:"payment_terms"`
	CreditLimit  *decimal.Decimal `db:"credit_limit"`
	Address      *string          `db:"address"`
	Notes        *string          `db:"notes"`
	Status       string           `db:"status"`
	CreatedAt    time.Time        `db:"created_at"`
	UpdatedAt    time.Time        `db:"updated_at"`
	// ProductCount is populated by ListSuppliers only.
	ProductCount int               `db:"product_count"`
	Contacts     []SupplierContact `db:"-"`
}

// SupplierContact is a named person at the supplier (names normalised —
// never a free-text blob).
type SupplierContact struct {
	ID         uint64    `db:"id"`
	TenantID   uint64    `db:"tenant_id"`
	SupplierID uint64    `db:"supplier_id"`
	FirstName  string    `db:"first_name"`
	MiddleName *string   `db:"middle_name"`
	LastName   string    `db:"last_name"`
	Phone      *string   `db:"phone"`
	Email      *string   `db:"email"`
	Role       *string   `db:"role"`
	IsPrimary  bool      `db:"is_primary"`
	CreatedAt  time.Time `db:"created_at"`
}

// ProductSupplier links a product to a supplier's own SKU (their catalogue
// code, not ours) â€” what a purchase order uses to reorder.
type ProductSupplier struct {
	ProductID    uint64           `db:"product_id"`
	SupplierID   uint64           `db:"supplier_id"`
	SupplierSKU  string           `db:"supplier_sku"`
	Cost         *decimal.Decimal `db:"cost"`
	LeadTimeDays int              `db:"lead_time_days"`
	IsPreferred  bool             `db:"is_preferred"`

	// Hydrated for responses.
	SupplierPublicID string `db:"-"`
	SupplierName     string `db:"-"`
}

// ReorderLevel is a per-branch reorder point for a product (variant_id 0 =
// the product itself). Phase 5's balances feed the low-stock comparison.
type ReorderLevel struct {
	BranchID  uint64          `db:"branch_id"`
	ProductID uint64          `db:"product_id"`
	VariantID uint64          `db:"variant_id"`
	MinQty    decimal.Decimal `db:"min_qty"`
	TargetQty decimal.Decimal `db:"target_qty"`

	// Hydrated for responses.
	BranchPublicID  string  `db:"-"`
	BranchName      string  `db:"-"`
	VariantPublicID *string `db:"-"`
}
