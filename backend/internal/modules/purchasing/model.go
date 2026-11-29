// Package purchasing owns the procure-to-pay documents: requisitions,
// purchase orders, goods receipts, supplier invoices, payments, credit notes
// and supplier returns. Purchase orders commit spend but never move stock —
// only a posted goods receipt writes 'receive' movements into the inventory
// ledger, inside one transaction. Payables are derived from documents:
// invoice totals minus payment and credit-note allocations.
package purchasing

import (
	"time"

	"github.com/shopspring/decimal"
)

// Requisition statuses.
const (
	ReqDraft     = "draft"
	ReqSubmitted = "submitted"
	ReqApproved  = "approved"
	ReqRejected  = "rejected"
	ReqConverted = "converted"
	ReqCancelled = "cancelled"
)

// Purchase order statuses.
const (
	PODraft     = "draft"
	POApproved  = "approved"
	POPartial   = "partial"
	POReceived  = "received"
	POClosed    = "closed"
	POCancelled = "cancelled"
)

// Receipt/invoice/payment/credit/return statuses.
const (
	StatusPosted   = "posted"
	StatusVoided   = "voided"
	StatusOpen     = "open"
	StatusPartPaid = "part_paid"
	StatusPaid     = "paid"
	StatusVoid     = "void"
	StatusApplied  = "applied"
)

// PaymentMethods is the accepted method set for supplier payments.
var PaymentMethods = []string{"cash", "mpesa", "bank", "cheque", "card", "other"}

// ReturnReasons is the accepted reason set for supplier returns.
var ReturnReasons = []string{"damaged", "wrong_item", "expired", "over_delivered", "quality", "other"}

// Requisition is an internal ask for stock before a PO exists.
type Requisition struct {
	ID         uint64     `db:"id"`
	TenantID   uint64     `db:"tenant_id"`
	BranchID   uint64     `db:"branch_id"`
	PublicID   string     `db:"public_id"`
	Status     string     `db:"status"`
	Note       *string    `db:"note"`
	NeededBy   *time.Time `db:"needed_by"`
	CreatedBy  uint64     `db:"created_by"`
	ApprovedBy *uint64    `db:"approved_by"`
	CreatedAt  time.Time  `db:"created_at"`

	BranchPublicID string            `db:"branch_public_id"`
	BranchName     string            `db:"branch_name"`
	Items          []RequisitionItem `db:"-"`
}

// RequisitionItem is one requested line.
type RequisitionItem struct {
	ID            uint64          `db:"id"`
	RequisitionID uint64          `db:"requisition_id"`
	ProductID     uint64          `db:"product_id"`
	VariantID     uint64          `db:"variant_id"`
	Qty           decimal.Decimal `db:"qty"`
	Note          *string         `db:"note"`

	ProductPublicID string `db:"product_public_id"`
	VariantPublicID string `db:"variant_public_id"`
	ProductName     string `db:"product_name"`
	VariantName     string `db:"variant_name"`
}

// PurchaseOrder commits spend with a supplier; stock moves only via receipts.
type PurchaseOrder struct {
	ID            uint64          `db:"id"`
	TenantID      uint64          `db:"tenant_id"`
	BranchID      uint64          `db:"branch_id"`
	SupplierID    uint64          `db:"supplier_id"`
	PublicID      string          `db:"public_id"`
	RequisitionID *uint64         `db:"requisition_id"`
	Reference     *string         `db:"reference"`
	Status        string          `db:"status"`
	ExpectedDate  *time.Time      `db:"expected_date"`
	Currency      string          `db:"currency"`
	Subtotal      decimal.Decimal `db:"subtotal"`
	TaxTotal      decimal.Decimal `db:"tax_total"`
	Total         decimal.Decimal `db:"total"`
	Note          *string         `db:"note"`
	CreatedBy     uint64          `db:"created_by"`
	ApprovedBy    *uint64         `db:"approved_by"`
	ApprovedAt    *time.Time      `db:"approved_at"`
	ClosedAt      *time.Time      `db:"closed_at"`
	CreatedAt     time.Time       `db:"created_at"`

	BranchPublicID      string   `db:"branch_public_id"`
	BranchName          string   `db:"branch_name"`
	SupplierPublicID    string   `db:"supplier_public_id"`
	SupplierName        string   `db:"supplier_name"`
	RequisitionPublicID string   `db:"requisition_public_id"`
	Items               []POItem `db:"-"`
}

// POItem is one ordered line; qty_received accumulates accepted receipts.
type POItem struct {
	ID          uint64          `db:"id"`
	POID        uint64          `db:"po_id"`
	PublicID    string          `db:"public_id"`
	ProductID   uint64          `db:"product_id"`
	VariantID   uint64          `db:"variant_id"`
	SupplierSKU *string         `db:"supplier_sku"`
	QtyOrdered  decimal.Decimal `db:"qty_ordered"`
	QtyReceived decimal.Decimal `db:"qty_received"`
	UnitCost    decimal.Decimal `db:"unit_cost"`
	TaxRate     decimal.Decimal `db:"tax_rate"`
	LineTotal   decimal.Decimal `db:"line_total"`
	TaxAmount   decimal.Decimal `db:"tax_amount"`

	ProductPublicID string `db:"product_public_id"`
	VariantPublicID string `db:"variant_public_id"`
	ProductName     string `db:"product_name"`
	VariantName     string `db:"variant_name"`
}

// Outstanding returns how much of the line can still be received.
func (i POItem) Outstanding() decimal.Decimal {
	return i.QtyOrdered.Sub(i.QtyReceived)
}

// Receipt is a goods-received note — the only PO→stock bridge.
type Receipt struct {
	ID           uint64    `db:"id"`
	TenantID     uint64    `db:"tenant_id"`
	BranchID     uint64    `db:"branch_id"`
	POID         uint64    `db:"po_id"`
	SupplierID   uint64    `db:"supplier_id"`
	PublicID     string    `db:"public_id"`
	DeliveryNote *string   `db:"delivery_note"`
	Status       string    `db:"status"`
	Note         *string   `db:"note"`
	ReceivedBy   uint64    `db:"received_by"`
	CreatedAt    time.Time `db:"created_at"`

	POPublicID       string        `db:"po_public_id"`
	BranchPublicID   string        `db:"branch_public_id"`
	BranchName       string        `db:"branch_name"`
	SupplierPublicID string        `db:"supplier_public_id"`
	SupplierName     string        `db:"supplier_name"`
	Items            []ReceiptItem `db:"-"`
}

// ReceiptItem is one received line; rejected qty is the discrepancy record.
type ReceiptItem struct {
	ID              uint64          `db:"id"`
	ReceiptID       uint64          `db:"receipt_id"`
	POItemID        *uint64         `db:"po_item_id"`
	ProductID       uint64          `db:"product_id"`
	VariantID       uint64          `db:"variant_id"`
	LocationID      uint64          `db:"location_id"`
	BatchID         uint64          `db:"batch_id"`
	Qty             decimal.Decimal `db:"qty"`
	QtyRejected     decimal.Decimal `db:"qty_rejected"`
	RejectionReason *string         `db:"rejection_reason"`
	UnitCost        decimal.Decimal `db:"unit_cost"`

	ProductPublicID  string `db:"product_public_id"`
	VariantPublicID  string `db:"variant_public_id"`
	ProductName      string `db:"product_name"`
	VariantName      string `db:"variant_name"`
	LocationPublicID string `db:"location_public_id"`
	LocationName     string `db:"location_name"`
}
