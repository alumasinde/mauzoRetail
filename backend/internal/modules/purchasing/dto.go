package purchasing

import (
	"time"

	"github.com/shopspring/decimal"
)

// ---- shared line shape --------------------------------------------------------

// DocItemResponse is the shared line shape across purchasing documents.
type DocItemResponse struct {
	ID              string  `json:"id,omitempty"` // public id (PO lines — receipt lines reference it)
	ProductID       string  `json:"product_id"`
	ProductName     string  `json:"product_name"`
	VariantID       string  `json:"variant_id,omitempty"`
	VariantName     string  `json:"variant_name,omitempty"`
	LocationID      string  `json:"location_id,omitempty"`
	Location        string  `json:"location_name,omitempty"`
	SupplierSKU     *string `json:"supplier_sku,omitempty"`
	Description     *string `json:"description,omitempty"`
	Qty             string  `json:"qty,omitempty"`
	QtyOrdered      string  `json:"qty_ordered,omitempty"`
	QtyReceived     string  `json:"qty_received,omitempty"`
	QtyRejected     string  `json:"qty_rejected,omitempty"`
	RejectionReason *string `json:"rejection_reason,omitempty"`
	UnitCost        string  `json:"unit_cost,omitempty"`
	TaxRate         string  `json:"tax_rate,omitempty"`
	LineTotal       string  `json:"line_total,omitempty"`
	Note            *string `json:"note,omitempty"`
}

// ---- requisitions ---------------------------------------------------------------

// RequisitionResponse is a purchase requisition.
type RequisitionResponse struct {
	ID        string            `json:"id"`
	BranchID  string            `json:"branch_id"`
	Branch    string            `json:"branch_name"`
	Status    string            `json:"status"`
	NeededBy  *time.Time        `json:"needed_by,omitempty"`
	Note      *string           `json:"note,omitempty"`
	Items     []DocItemResponse `json:"items"`
	CreatedAt time.Time         `json:"created_at"`
}

func reqResponse(d Requisition) RequisitionResponse {
	out := RequisitionResponse{
		ID: d.PublicID, BranchID: d.BranchPublicID, Branch: d.BranchName, Status: d.Status,
		NeededBy: d.NeededBy, Note: d.Note, CreatedAt: d.CreatedAt,
	}
	for _, it := range d.Items {
		out.Items = append(out.Items, DocItemResponse{
			ProductID: it.ProductPublicID, ProductName: it.ProductName,
			VariantID: it.VariantPublicID, VariantName: it.VariantName,
			Qty: it.Qty.String(), Note: it.Note,
		})
	}
	return out
}

// ---- purchase orders --------------------------------------------------------------

// POResponse is a purchase order.
type POResponse struct {
	ID            string            `json:"id"`
	BranchID      string            `json:"branch_id"`
	Branch        string            `json:"branch_name"`
	SupplierID    string            `json:"supplier_id"`
	Supplier      string            `json:"supplier_name"`
	RequisitionID string            `json:"requisition_id,omitempty"`
	Reference     *string           `json:"reference,omitempty"`
	Status        string            `json:"status"`
	ExpectedDate  *time.Time        `json:"expected_date,omitempty"`
	Currency      string            `json:"currency"`
	Subtotal      string            `json:"subtotal"`
	TaxTotal      string            `json:"tax_total"`
	Total         string            `json:"total"`
	Note          *string           `json:"note,omitempty"`
	Items         []DocItemResponse `json:"items"`
	ApprovedAt    *time.Time        `json:"approved_at,omitempty"`
	ClosedAt      *time.Time        `json:"closed_at,omitempty"`
	CreatedAt     time.Time         `json:"created_at"`
}

func poResponse(d PurchaseOrder) POResponse {
	out := POResponse{
		ID: d.PublicID, BranchID: d.BranchPublicID, Branch: d.BranchName,
		SupplierID: d.SupplierPublicID, Supplier: d.SupplierName,
		RequisitionID: d.RequisitionPublicID, Reference: d.Reference,
		Status: d.Status, ExpectedDate: d.ExpectedDate, Currency: d.Currency,
		Subtotal: d.Subtotal.String(), TaxTotal: d.TaxTotal.String(), Total: d.Total.String(),
		Note: d.Note, ApprovedAt: d.ApprovedAt, ClosedAt: d.ClosedAt, CreatedAt: d.CreatedAt,
	}
	for _, it := range d.Items {
		out.Items = append(out.Items, DocItemResponse{
			ID: it.PublicID, ProductID: it.ProductPublicID, ProductName: it.ProductName,
			VariantID: it.VariantPublicID, VariantName: it.VariantName,
			SupplierSKU: it.SupplierSKU, QtyOrdered: it.QtyOrdered.String(),
			QtyReceived: it.QtyReceived.String(), UnitCost: it.UnitCost.String(),
			TaxRate: it.TaxRate.String(), LineTotal: it.LineTotal.String(),
		})
	}
	return out
}

// ---- goods receipts ---------------------------------------------------------------

// ReceiptResponse is a goods receipt note.
type ReceiptResponse struct {
	ID           string            `json:"id"`
	BranchID     string            `json:"branch_id"`
	Branch       string            `json:"branch_name"`
	POID         string            `json:"po_id"`
	SupplierID   string            `json:"supplier_id"`
	Supplier     string            `json:"supplier_name"`
	DeliveryNote *string           `json:"delivery_note,omitempty"`
	Status       string            `json:"status"`
	Note         *string           `json:"note,omitempty"`
	Items        []DocItemResponse `json:"items"`
	CreatedAt    time.Time         `json:"created_at"`
}

func grnResponse(d Receipt) ReceiptResponse {
	out := ReceiptResponse{
		ID: d.PublicID, BranchID: d.BranchPublicID, Branch: d.BranchName, POID: d.POPublicID,
		SupplierID: d.SupplierPublicID, Supplier: d.SupplierName,
		DeliveryNote: d.DeliveryNote, Status: d.Status, Note: d.Note, CreatedAt: d.CreatedAt,
	}
	for _, it := range d.Items {
		out.Items = append(out.Items, DocItemResponse{
			ProductID: it.ProductPublicID, ProductName: it.ProductName,
			VariantID: it.VariantPublicID, VariantName: it.VariantName,
			LocationID: it.LocationPublicID, Location: it.LocationName,
			Qty: it.Qty.String(), QtyRejected: it.QtyRejected.String(),
			RejectionReason: it.RejectionReason, UnitCost: it.UnitCost.String(),
		})
	}
	return out
}

// ---- supplier invoices --------------------------------------------------------------

// InvoiceResponse is a supplier bill.
type InvoiceResponse struct {
	ID          string            `json:"id"`
	BranchID    string            `json:"branch_id,omitempty"`
	Branch      string            `json:"branch_name,omitempty"`
	SupplierID  string            `json:"supplier_id"`
	Supplier    string            `json:"supplier_name"`
	POID        string            `json:"po_id,omitempty"`
	InvoiceNo   string            `json:"invoice_no"`
	Status      string            `json:"status"`
	InvoiceDate time.Time         `json:"invoice_date"`
	DueDate     *time.Time        `json:"due_date,omitempty"`
	Currency    string            `json:"currency"`
	Subtotal    string            `json:"subtotal"`
	TaxTotal    string            `json:"tax_total"`
	Total       string            `json:"total"`
	AmountPaid  string            `json:"amount_paid"`
	Balance     string            `json:"balance"`
	Note        *string           `json:"note,omitempty"`
	Items       []DocItemResponse `json:"items"`
	CreatedAt   time.Time         `json:"created_at"`
}

func invResponse(d Invoice) InvoiceResponse {
	out := InvoiceResponse{
		ID: d.PublicID, BranchID: d.BranchPublicID, Branch: d.BranchName,
		SupplierID: d.SupplierPublicID, Supplier: d.SupplierName, POID: d.POPublicID,
		InvoiceNo: d.InvoiceNo, Status: d.Status, InvoiceDate: d.InvoiceDate, DueDate: d.DueDate,
		Currency: d.Currency, Subtotal: d.Subtotal.String(), TaxTotal: d.TaxTotal.String(),
		Total: d.Total.String(), AmountPaid: d.AmountPaid.String(), Balance: d.Balance().String(),
		Note: d.Note, CreatedAt: d.CreatedAt,
	}
	for _, it := range d.Items {
		out.Items = append(out.Items, DocItemResponse{
			ProductID: it.ProductPublicID, ProductName: it.ProductName,
			VariantID: it.VariantPublicID, VariantName: it.VariantName,
			Description: it.Description, Qty: it.Qty.String(),
			UnitCost: it.UnitCost.String(), TaxRate: it.TaxRate.String(),
			LineTotal: it.LineTotal.String(),
		})
	}
	return out
}

// ---- payments ---------------------------------------------------------------

// AllocationResponse is one payment/credit allocation.
type AllocationResponse struct {
	InvoiceID string `json:"invoice_id"`
	InvoiceNo string `json:"invoice_no"`
	Amount    string `json:"amount"`
}

func allocResponse(a PaymentAllocation) AllocationResponse {
	return AllocationResponse{InvoiceID: a.InvoicePublicID, InvoiceNo: a.InvoiceNo, Amount: a.Amount.String()}
}

// PaymentResponse is a supplier payment.
type PaymentResponse struct {
	ID          string               `json:"id"`
	SupplierID  string               `json:"supplier_id"`
	Supplier    string               `json:"supplier_name"`
	Method      string               `json:"method"`
	Amount      string               `json:"amount"`
	Allocated   string               `json:"allocated"`
	Unallocated string               `json:"unallocated"`
	Currency    string               `json:"currency"`
	Reference   *string              `json:"reference,omitempty"`
	PaidAt      time.Time            `json:"paid_at"`
	Status      string               `json:"status"`
	Note        *string              `json:"note,omitempty"`
	Allocations []AllocationResponse `json:"allocations"`
	CreatedAt   time.Time            `json:"created_at"`
}

func payResponse(d Payment) PaymentResponse {
	out := PaymentResponse{
		ID: d.PublicID, SupplierID: d.SupplierPublicID, Supplier: d.SupplierName,
		Method: d.Method, Amount: d.Amount.String(), Currency: d.Currency,
		Reference: d.Reference, PaidAt: d.PaidAt, Status: d.Status, Note: d.Note, CreatedAt: d.CreatedAt,
	}
	allocated := decimal.Zero
	for _, a := range d.Allocations {
		out.Allocations = append(out.Allocations, allocResponse(a))
		allocated = allocated.Add(a.Amount)
	}
	out.Allocated = allocated.String()
	out.Unallocated = d.Amount.Sub(allocated).String()
	return out
}

// ---- credit notes ---------------------------------------------------------------

// CreditNoteResponse is a supplier credit note.
type CreditNoteResponse struct {
	ID         string               `json:"id"`
	SupplierID string               `json:"supplier_id"`
	Supplier   string               `json:"supplier_name"`
	ReturnID   string               `json:"return_id,omitempty"`
	InvoiceID  string               `json:"invoice_id,omitempty"`
	Amount     string               `json:"amount"`
	AmountUsed string               `json:"amount_used"`
	Status     string               `json:"status"`
	Reason     string               `json:"reason"`
	Note       *string              `json:"note,omitempty"`
	Applied    []AllocationResponse `json:"applied,omitempty"`
	CreatedAt  time.Time            `json:"created_at"`
}

func cnResponse(d CreditNote, allocs []CreditAllocation) CreditNoteResponse {
	out := CreditNoteResponse{
		ID: d.PublicID, SupplierID: d.SupplierPublicID, Supplier: d.SupplierName,
		ReturnID: d.ReturnPublicID, Amount: d.Amount.String(), AmountUsed: d.AmountUsed.String(),
		Status: d.Status, Reason: d.Reason, Note: d.Note, CreatedAt: d.CreatedAt,
	}
	if d.InvoicePublicID != "" {
		out.InvoiceID = d.InvoicePublicID
	}
	for _, a := range allocs {
		out.Applied = append(out.Applied, AllocationResponse{
			InvoiceID: a.InvoicePublicID, InvoiceNo: a.InvoiceNo, Amount: a.Amount.String(),
		})
	}
	return out
}

// ---- supplier returns ---------------------------------------------------------------

// ReturnResponse is a supplier return.
type ReturnResponse struct {
	ID           string            `json:"id"`
	BranchID     string            `json:"branch_id"`
	Branch       string            `json:"branch_name"`
	SupplierID   string            `json:"supplier_id"`
	Supplier     string            `json:"supplier_name"`
	Status       string            `json:"status"`
	Reason       string            `json:"reason"`
	Total        string            `json:"total"`
	CreditNoteID string            `json:"credit_note_id,omitempty"`
	Note         *string           `json:"note,omitempty"`
	Items        []DocItemResponse `json:"items"`
	CreatedAt    time.Time         `json:"created_at"`
}

func retResponse(d Return) ReturnResponse {
	out := ReturnResponse{
		ID: d.PublicID, BranchID: d.BranchPublicID, Branch: d.BranchName,
		SupplierID: d.SupplierPublicID, Supplier: d.SupplierName, Status: d.Status,
		Reason: d.Reason, Total: d.Total.String(), Note: d.Note, CreatedAt: d.CreatedAt,
	}
	if d.CreditNoteID != nil {
		out.CreditNoteID = d.CreditNotePublicID
	}
	for _, it := range d.Items {
		out.Items = append(out.Items, DocItemResponse{
			ProductID: it.ProductPublicID, ProductName: it.ProductName,
			VariantID: it.VariantPublicID, VariantName: it.VariantName,
			LocationID: it.LocationPublicID, Location: it.LocationName,
			Qty: it.Qty.String(), UnitCost: it.UnitCost.String(),
		})
	}
	return out
}

// ---- derived reads ---------------------------------------------------------------

// PayableResponse is one supplier's derived balance.
type PayableResponse struct {
	SupplierID   string  `json:"supplier_id"`
	Supplier     string  `json:"supplier_name"`
	Invoiced     string  `json:"invoiced"`
	Settled      string  `json:"settled"`
	Unallocated  string  `json:"unallocated"`
	UnusedCredit string  `json:"unused_credit"`
	Overdue      string  `json:"overdue"`
	Balance      string  `json:"balance"`
	CreditLimit  *string `json:"credit_limit,omitempty"`
}

func payableResponse(r PayableRow) PayableResponse {
	out := PayableResponse{
		SupplierID: r.SupplierPublicID, Supplier: r.SupplierName,
		Invoiced: r.Invoiced.String(), Settled: r.Settled.String(),
		Unallocated: r.Unallocated.String(), UnusedCredit: r.UnusedCredit.String(),
		Overdue: r.Overdue.String(), Balance: r.Balance.String(),
	}
	if r.CreditLimit != nil {
		s := r.CreditLimit.String()
		out.CreditLimit = &s
	}
	return out
}

// PriceResponse compares one supplier's terms for a product.
type PriceResponse struct {
	SupplierID     string     `json:"supplier_id"`
	Supplier       string     `json:"supplier_name"`
	SupplierSKU    *string    `json:"supplier_sku,omitempty"`
	ListCost       *string    `json:"list_cost,omitempty"`
	LeadTimeDays   int        `json:"lead_time_days"`
	IsPreferred    bool       `json:"is_preferred"`
	LastCost       *string    `json:"last_cost,omitempty"`
	LastReceivedAt *time.Time `json:"last_received_at,omitempty"`
}

func priceResponse(r PriceRow) PriceResponse {
	out := PriceResponse{
		SupplierID: r.SupplierPublicID, Supplier: r.SupplierName, SupplierSKU: r.SupplierSKU,
		LeadTimeDays: r.LeadTimeDays, IsPreferred: r.IsPreferred, LastReceivedAt: r.LastReceivedAt,
	}
	if r.ListCost != nil {
		s := r.ListCost.String()
		out.ListCost = &s
	}
	if r.LastCost != nil {
		s := r.LastCost.String()
		out.LastCost = &s
	}
	return out
}

// HistoryResponse is one received-purchase line.
type HistoryResponse struct {
	ReceiptID  string    `json:"receipt_id"`
	POID       string    `json:"po_id"`
	Branch     string    `json:"branch_name"`
	SupplierID string    `json:"supplier_id"`
	Supplier   string    `json:"supplier_name"`
	ProductID  string    `json:"product_id"`
	Product    string    `json:"product_name"`
	Variant    string    `json:"variant_name,omitempty"`
	Qty        string    `json:"qty"`
	UnitCost   string    `json:"unit_cost"`
	ReceivedAt time.Time `json:"received_at"`
}

func historyResponse(r HistoryRow) HistoryResponse {
	return HistoryResponse{
		ReceiptID: r.ReceiptPublicID, POID: r.POPublicID, Branch: r.BranchName,
		SupplierID: r.SupplierPublicID, Supplier: r.SupplierName,
		ProductID: r.ProductPublicID, Product: r.ProductName, Variant: r.VariantName,
		Qty: r.Qty.String(), UnitCost: r.UnitCost.String(), ReceivedAt: r.CreatedAt,
	}
}
