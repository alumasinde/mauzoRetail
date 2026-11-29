// Package sales owns the sell-side documents: drafts, held carts, completed
// sales, quotations and the void/cancel lifecycle. Draft and held rows are
// mutable working documents; completed rows are append-only — a void posts
// compensating stock movements and voids the payment allocations, never
// deletes. Checkout is one transaction: sale + items + stock movements +
// serials + payments + allocations + audit + outbox.
package sales

import (
	"time"

	"github.com/shopspring/decimal"
)

// Sale statuses (docs/guide.md §8 lifecycle).
const (
	StatusDraft          = "draft"
	StatusHeld           = "held"
	StatusPendingPayment = "pending_payment"
	StatusCompleted      = "completed"
	StatusPartiallyPaid  = "partially_paid"
	StatusCancelled      = "cancelled"
	StatusVoided         = "voided"
)

// Quote statuses.
const (
	QuoteDraft     = "draft"
	QuoteSent      = "sent"
	QuoteAccepted  = "accepted"
	QuoteConverted = "converted"
	QuoteExpired   = "expired"
	QuoteCancelled = "cancelled"
)

// Sale is one sell-side document. Draft/held rows are mutable; once paid the
// row freezes and later changes are compensating records only.
type Sale struct {
	ID              uint64          `db:"id"`
	TenantID        uint64          `db:"tenant_id"`
	BranchID        uint64          `db:"branch_id"`
	PublicID        string          `db:"public_id"`
	SaleNo          string          `db:"sale_no"`
	Status          string          `db:"status"`
	CustomerID      *uint64         `db:"customer_id"`
	TerminalID      *uint64         `db:"terminal_id"`
	SessionID       *uint64         `db:"session_id"`
	UserID          uint64          `db:"user_id"`
	Currency        string          `db:"currency"`
	Subtotal        decimal.Decimal `db:"subtotal"`
	DiscountTotal   decimal.Decimal `db:"discount_total"`
	TaxTotal        decimal.Decimal `db:"tax_total"`
	Total           decimal.Decimal `db:"total"`
	SaleDiscountPct decimal.Decimal `db:"sale_discount_pct"`
	OnCredit        decimal.Decimal `db:"on_credit"`
	AmountPaid      decimal.Decimal `db:"amount_paid"`
	Note            *string         `db:"note"`
	IdempotencyKey  *string         `db:"idempotency_key"`
	CompletedAt     *time.Time      `db:"completed_at"`
	VoidedAt        *time.Time      `db:"voided_at"`
	VoidedBy        *uint64         `db:"voided_by"`
	VoidReason      *string         `db:"void_reason"`
	CreatedBy       uint64          `db:"created_by"`
	CreatedAt       time.Time       `db:"created_at"`

	// Joined/hydrated fields.
	BranchPublicID   string `db:"branch_public_id"`
	BranchName       string `db:"branch_name"`
	CustomerPublicID string `db:"customer_public_id"`
	CustomerName     string `db:"customer_name"`
	SellerName       string `db:"seller_name"`
	Items            []Item `db:"-"`
}

// Balance reports what is still owed on the sale.
func (s Sale) Balance() decimal.Decimal { return s.Total.Sub(s.AmountPaid) }

// Open reports whether the sale can still take payments.
func (s Sale) Open() bool {
	switch s.Status {
	case StatusPendingPayment, StatusPartiallyPaid:
		return true
	}
	return false
}

// Item is one sold line; price/cost/description are snapshots taken at
// checkout — later product edits never rewrite a sold line.
type Item struct {
	ID              uint64           `db:"id"`
	TenantID        uint64           `db:"tenant_id"` // sale_items only
	SaleID          uint64           `db:"sale_id"`   // sale_items only
	QuoteID         uint64           `db:"quote_id"`  // sales_quote_items only
	ProductID       uint64           `db:"product_id"`
	VariantID       uint64           `db:"variant_id"`
	Description     string           `db:"description"`
	SKU             string           `db:"sku"`
	Qty             decimal.Decimal  `db:"qty"`
	UnitPrice       decimal.Decimal  `db:"unit_price"`
	PriceOverridden bool             `db:"price_overridden"`
	DiscountPct     decimal.Decimal  `db:"discount_pct"`
	DiscountAmount  decimal.Decimal  `db:"discount_amount"`
	TaxRate         decimal.Decimal  `db:"tax_rate"`
	TaxAmount       decimal.Decimal  `db:"tax_amount"`
	UnitCost        *decimal.Decimal `db:"unit_cost"`
	LineTotal       decimal.Decimal  `db:"line_total"`

	ProductPublicID string `db:"product_public_id"`
	VariantPublicID string `db:"variant_public_id"`
	VariantName     string `db:"variant_name"`

	// SerialCodes are the exact physical units sold (serialised products).
	SerialIDs   []uint64 `db:"-"`
	SerialCodes []string `db:"-"`
}

// Quote is a quotation / sales order — the non-POS sell path that converts
// into a draft sale.
type Quote struct {
	ID              uint64          `db:"id"`
	TenantID        uint64          `db:"tenant_id"`
	BranchID        uint64          `db:"branch_id"`
	PublicID        string          `db:"public_id"`
	QuoteNo         string          `db:"quote_no"`
	Status          string          `db:"status"`
	CustomerID      *uint64         `db:"customer_id"`
	ValidUntil      *time.Time      `db:"valid_until"`
	Currency        string          `db:"currency"`
	Subtotal        decimal.Decimal `db:"subtotal"`
	DiscountTotal   decimal.Decimal `db:"discount_total"`
	TaxTotal        decimal.Decimal `db:"tax_total"`
	Total           decimal.Decimal `db:"total"`
	Note            *string         `db:"note"`
	ConvertedSaleID *uint64         `db:"converted_sale_id"`
	CreatedBy       uint64          `db:"created_by"`
	CreatedAt       time.Time       `db:"created_at"`
	UpdatedAt       time.Time       `db:"updated_at"`

	BranchPublicID   string `db:"branch_public_id"`
	BranchName       string `db:"branch_name"`
	CustomerPublicID string `db:"customer_public_id"`
	CustomerName     string `db:"customer_name"`
	ConvertedSalePub string `db:"converted_sale_public_id"`
	Items            []Item `db:"-"`
}

// Filter narrows the sales list.
type Filter struct {
	BranchID   uint64
	CustomerID uint64
	Status     string
	From, To   *time.Time
	Query      string // sale_no or customer name
}

// QuoteFilter narrows the quotes list.
type QuoteFilter struct {
	BranchID uint64
	Status   string
}
