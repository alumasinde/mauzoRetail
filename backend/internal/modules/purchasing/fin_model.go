package purchasing

import (
	"time"

	"github.com/shopspring/decimal"
)

// Invoice is the supplier's bill — the payable document, tracked separately
// from goods receipts. amount_paid is a same-tx projection of live
// allocations (payments not voided + credit-note applications).
type Invoice struct {
	ID          uint64          `db:"id"`
	TenantID    uint64          `db:"tenant_id"`
	BranchID    *uint64         `db:"branch_id"`
	SupplierID  uint64          `db:"supplier_id"`
	PublicID    string          `db:"public_id"`
	InvoiceNo   string          `db:"invoice_no"`
	POID        *uint64         `db:"po_id"`
	Status      string          `db:"status"`
	InvoiceDate time.Time       `db:"invoice_date"`
	DueDate     *time.Time      `db:"due_date"`
	Currency    string          `db:"currency"`
	Subtotal    decimal.Decimal `db:"subtotal"`
	TaxTotal    decimal.Decimal `db:"tax_total"`
	Total       decimal.Decimal `db:"total"`
	AmountPaid  decimal.Decimal `db:"amount_paid"`
	Note        *string         `db:"note"`
	CreatedBy   uint64          `db:"created_by"`
	VoidedBy    *uint64         `db:"voided_by"`
	CreatedAt   time.Time       `db:"created_at"`

	BranchPublicID   string        `db:"branch_public_id"`
	BranchName       string        `db:"branch_name"`
	SupplierPublicID string        `db:"supplier_public_id"`
	SupplierName     string        `db:"supplier_name"`
	POPublicID       string        `db:"po_public_id"`
	Items            []InvoiceItem `db:"-"`
}

// Balance is what is still owed on the invoice.
func (i Invoice) Balance() decimal.Decimal {
	return i.Total.Sub(i.AmountPaid)
}

// InvoiceItem is one optional detail line on a supplier invoice.
type InvoiceItem struct {
	ID          uint64          `db:"id"`
	InvoiceID   uint64          `db:"invoice_id"`
	ProductID   *uint64         `db:"product_id"`
	VariantID   uint64          `db:"variant_id"`
	Description *string         `db:"description"`
	Qty         decimal.Decimal `db:"qty"`
	UnitCost    decimal.Decimal `db:"unit_cost"`
	TaxRate     decimal.Decimal `db:"tax_rate"`
	LineTotal   decimal.Decimal `db:"line_total"`

	ProductPublicID string `db:"product_public_id"`
	VariantPublicID string `db:"variant_public_id"`
	ProductName     string `db:"product_name"`
	VariantName     string `db:"variant_name"`
}

// Payment is an append-only settlement record. Voiding flips status and
// reverses its invoice projections — the row is never edited or deleted.
type Payment struct {
	ID         uint64          `db:"id"`
	TenantID   uint64          `db:"tenant_id"`
	SupplierID uint64          `db:"supplier_id"`
	PublicID   string          `db:"public_id"`
	Method     string          `db:"method"`
	Amount     decimal.Decimal `db:"amount"`
	Currency   string          `db:"currency"`
	Reference  *string         `db:"reference"`
	PaidAt     time.Time       `db:"paid_at"`
	Status     string          `db:"status"`
	Note       *string         `db:"note"`
	CreatedBy  uint64          `db:"created_by"`
	VoidedBy   *uint64         `db:"voided_by"`
	CreatedAt  time.Time       `db:"created_at"`

	SupplierPublicID string              `db:"supplier_public_id"`
	SupplierName     string              `db:"supplier_name"`
	Allocations      []PaymentAllocation `db:"-"`
	Allocated        decimal.Decimal     `db:"-"`
}

// PaymentAllocation ties part of a payment to an invoice.
type PaymentAllocation struct {
	ID        uint64          `db:"id"`
	PaymentID uint64          `db:"payment_id"`
	InvoiceID uint64          `db:"invoice_id"`
	Amount    decimal.Decimal `db:"amount"`

	InvoicePublicID string `db:"invoice_public_id"`
	InvoiceNo       string `db:"invoice_no"`
}

// CreditNote reduces what the tenant owes a supplier.
type CreditNote struct {
	ID         uint64          `db:"id"`
	TenantID   uint64          `db:"tenant_id"`
	SupplierID uint64          `db:"supplier_id"`
	PublicID   string          `db:"public_id"`
	ReturnID   *uint64         `db:"return_id"`
	InvoiceID  *uint64         `db:"invoice_id"`
	Amount     decimal.Decimal `db:"amount"`
	AmountUsed decimal.Decimal `db:"amount_used"`
	Status     string          `db:"status"`
	Reason     string          `db:"reason"`
	Note       *string         `db:"note"`
	CreatedBy  uint64          `db:"created_by"`
	VoidedBy   *uint64         `db:"voided_by"`
	CreatedAt  time.Time       `db:"created_at"`

	SupplierPublicID string `db:"supplier_public_id"`
	SupplierName     string `db:"supplier_name"`
	ReturnPublicID   string `db:"return_public_id"`
	InvoicePublicID  string `db:"invoice_public_id"`
}

// CreditAllocation ties part of a credit note to an invoice.
type CreditAllocation struct {
	ID           uint64          `db:"id"`
	CreditNoteID uint64          `db:"credit_note_id"`
	InvoiceID    uint64          `db:"invoice_id"`
	Amount       decimal.Decimal `db:"amount"`

	InvoicePublicID string `db:"invoice_public_id"`
	InvoiceNo       string `db:"invoice_no"`
}

// Return is stock sent back to the vendor; posting it writes outbound
// 'supplier_return' movements and mints an open credit note.
type Return struct {
	ID           uint64          `db:"id"`
	TenantID     uint64          `db:"tenant_id"`
	BranchID     uint64          `db:"branch_id"`
	SupplierID   uint64          `db:"supplier_id"`
	PublicID     string          `db:"public_id"`
	Status       string          `db:"status"`
	Reason       string          `db:"reason"`
	Total        decimal.Decimal `db:"total"`
	CreditNoteID *uint64         `db:"credit_note_id"`
	Note         *string         `db:"note"`
	CreatedBy    uint64          `db:"created_by"`
	CreatedAt    time.Time       `db:"created_at"`

	BranchPublicID     string       `db:"branch_public_id"`
	BranchName         string       `db:"branch_name"`
	SupplierPublicID   string       `db:"supplier_public_id"`
	SupplierName       string       `db:"supplier_name"`
	CreditNotePublicID string       `db:"credit_note_public_id"`
	Items              []ReturnItem `db:"-"`
}

// ReturnItem is one line sent back to the supplier.
type ReturnItem struct {
	ID         uint64          `db:"id"`
	ReturnID   uint64          `db:"return_id"`
	ProductID  uint64          `db:"product_id"`
	VariantID  uint64          `db:"variant_id"`
	LocationID uint64          `db:"location_id"`
	Qty        decimal.Decimal `db:"qty"`
	UnitCost   decimal.Decimal `db:"unit_cost"`

	ProductPublicID  string `db:"product_public_id"`
	VariantPublicID  string `db:"variant_public_id"`
	ProductName      string `db:"product_name"`
	VariantName      string `db:"variant_name"`
	LocationPublicID string `db:"location_public_id"`
	LocationName     string `db:"location_name"`
}

// PayableRow is a supplier's derived balance: invoiced minus settled minus
// unallocated payments and unused credit notes.
type PayableRow struct {
	SupplierID       uint64           `db:"supplier_id"`
	SupplierPublicID string           `db:"supplier_public_id"`
	SupplierName     string           `db:"supplier_name"`
	Invoiced         decimal.Decimal  `db:"invoiced"`
	Settled          decimal.Decimal  `db:"settled"`
	Unallocated      decimal.Decimal  `db:"unallocated"` // advance payments not tied to invoices
	UnusedCredit     decimal.Decimal  `db:"unused_credit"`
	Overdue          decimal.Decimal  `db:"overdue"`
	Balance          decimal.Decimal  `db:"-"`
	CreditLimit      *decimal.Decimal `db:"credit_limit"`
}

// PriceRow is one supplier's current terms for a product — their SKU, last
// agreed cost and the most recent actually-received cost.
type PriceRow struct {
	SupplierID       uint64           `db:"supplier_id"`
	SupplierPublicID string           `db:"supplier_public_id"`
	SupplierName     string           `db:"supplier_name"`
	SupplierSKU      *string          `db:"supplier_sku"`
	ListCost         *decimal.Decimal `db:"list_cost"`
	LeadTimeDays     int              `db:"lead_time_days"`
	IsPreferred      bool             `db:"is_preferred"`
	LastCost         *decimal.Decimal `db:"last_cost"`
	LastReceivedAt   *time.Time       `db:"last_received_at"`
}

// HistoryRow is one received-purchase line for a product or supplier.
type HistoryRow struct {
	ReceiptPublicID  string          `db:"receipt_public_id"`
	POPublicID       string          `db:"po_public_id"`
	BranchName       string          `db:"branch_name"`
	SupplierPublicID string          `db:"supplier_public_id"`
	SupplierName     string          `db:"supplier_name"`
	ProductPublicID  string          `db:"product_public_id"`
	ProductName      string          `db:"product_name"`
	VariantPublicID  string          `db:"variant_public_id"`
	VariantName      string          `db:"variant_name"`
	Qty              decimal.Decimal `db:"qty"`
	UnitCost         decimal.Decimal `db:"unit_cost"`
	CreatedAt        time.Time       `db:"created_at"`
}
