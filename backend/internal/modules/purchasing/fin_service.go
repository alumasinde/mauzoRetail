package purchasing

import (
	"context"
	"slices"
	"strconv"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
	"mauzoretail/internal/core/security"
	"mauzoretail/internal/modules/catalog"
	"mauzoretail/internal/modules/inventory"
)

// ---- supplier invoices ------------------------------------------------------------

// InvoiceRequest is the create payload. Items are optional: when present the
// header totals are computed from them; otherwise the entered totals stand.
type InvoiceRequest struct {
	BranchID    string               `json:"branch_id,omitempty"`
	SupplierID  string               `json:"supplier_id"`
	InvoiceNo   string               `json:"invoice_no"`
	POID        string               `json:"po_id,omitempty"`
	InvoiceDate string               `json:"invoice_date"` // YYYY-MM-DD
	DueDate     *string              `json:"due_date,omitempty"`
	Currency    string               `json:"currency"`
	Subtotal    string               `json:"subtotal"`
	TaxTotal    string               `json:"tax_total"`
	Total       string               `json:"total"`
	Note        string               `json:"note"`
	Items       []InvoiceItemRequest `json:"items"`
}

// InvoiceItemRequest is one itemised invoice line.
type InvoiceItemRequest struct {
	ProductID   string `json:"product_id,omitempty"` // optional for non-stock charges
	VariantID   string `json:"variant_id,omitempty"`
	Description string `json:"description,omitempty"`
	Qty         string `json:"qty"`
	UnitCost    string `json:"unit_cost"`
	TaxRate     string `json:"tax_rate"`
}

// CreateInvoice records a supplier bill. Supplier invoice numbers are deduped
// per supplier (unique key) so the same bill can't be entered twice.
func (s *Service) CreateInvoice(ctx context.Context, actor identity.Actor, req InvoiceRequest) (Invoice, error) {
	sup, err := s.supplier(ctx, actor.TenantID, req.SupplierID)
	if err != nil {
		return Invoice{}, err
	}
	inv, err := s.invoiceHeader(ctx, actor, sup, req)
	if err != nil {
		return inv, err
	}
	if len(req.Items) > 0 {
		for i, in := range req.Items {
			it, err := s.invoiceLine(ctx, actor.TenantID, i, in)
			if err != nil {
				return inv, err
			}
			inv.Items = append(inv.Items, it)
			inv.Total = inv.Total.Add(it.LineTotal)
			inv.TaxTotal = inv.TaxTotal.Add(
				it.Qty.Mul(it.UnitCost).Mul(it.TaxRate).Div(decimal.NewFromInt(100)))
		}
		inv.Subtotal = inv.Total.Sub(inv.TaxTotal)
	} else if err := invTotals(&inv, req); err != nil {
		return inv, err
	}
	err = db.WithTx(ctx, s.conn, func(tx *sqlx.Tx) error {
		return s.fin.CreateInvoice(ctx, tx, &inv)
	})
	if err != nil {
		if db.IsDuplicate(err) {
			return inv, httpx.NewError(409, "duplicate_invoice",
				"This invoice number is already recorded for the supplier.")
		}
		return inv, err
	}
	return s.fin.Invoice(ctx, s.conn, actor.TenantID, inv.PublicID)
}

// invoiceHeader validates and fills the invoice header fields.
func (s *Service) invoiceHeader(ctx context.Context, actor identity.Actor, sup catalog.Supplier, req InvoiceRequest) (Invoice, error) {
	inv := Invoice{
		TenantID: actor.TenantID, SupplierID: sup.ID, PublicID: security.NewPublicID(),
		Status: StatusOpen, InvoiceNo: req.InvoiceNo, Currency: "KES", CreatedBy: actor.ID,
		Note: strPtr(req.Note),
	}
	if req.InvoiceNo == "" || len(req.InvoiceNo) > 60 {
		return inv, fieldErr("invoice_no")
	}
	if c := req.Currency; c != "" {
		if len(c) != 3 {
			return inv, fieldErr("currency")
		}
		inv.Currency = c
	}
	if req.BranchID != "" {
		id, err := s.branch(ctx, actor, req.BranchID)
		if err != nil {
			return inv, err
		}
		inv.BranchID = &id
	}
	d, err := dateField(&req.InvoiceDate, "invoice_date")
	if err != nil || d == nil {
		return inv, fieldErr("invoice_date")
	}
	inv.InvoiceDate = *d
	if inv.DueDate, err = dateField(req.DueDate, "due_date"); err != nil {
		return inv, err
	}
	if req.POID != "" {
		po, err := s.repo.PO(ctx, s.conn, actor.TenantID, req.POID)
		if db.IsNotFound(err) {
			return inv, ErrDocNotFound
		}
		if err != nil {
			return inv, err
		}
		if po.SupplierID != sup.ID {
			return inv, fieldErr("po_id")
		}
		inv.POID = &po.ID
	}
	return inv, nil
}

// invTotals fills header totals when no itemised lines were sent.
func invTotals(inv *Invoice, req InvoiceRequest) error {
	var err error
	if inv.Total, err = decField(req.Total, "total", true); err != nil {
		return err
	}
	if req.Subtotal != "" {
		if inv.Subtotal, err = decField(req.Subtotal, "subtotal", false); err != nil {
			return err
		}
	} else {
		inv.Subtotal = inv.Total
	}
	if req.TaxTotal != "" {
		if inv.TaxTotal, err = decField(req.TaxTotal, "tax_total", false); err != nil {
			return err
		}
	}
	if inv.Subtotal.Add(inv.TaxTotal).Sub(inv.Total).Abs().GreaterThan(decimal.NewFromFloat(0.01)) {
		return ErrBadAmount
	}
	return nil
}

// invoiceLine resolves one optional itemised line.
func (s *Service) invoiceLine(ctx context.Context, tenantID uint64, idx int, in InvoiceItemRequest) (InvoiceItem, error) {
	base := "items." + strconv.Itoa(idx)
	qty, err := decField(in.Qty, base+".qty", true)
	if err != nil {
		return InvoiceItem{}, err
	}
	cost, err := decField(in.UnitCost, base+".unit_cost", false)
	if err != nil {
		return InvoiceItem{}, err
	}
	rate := decimal.Zero
	if in.TaxRate != "" {
		rate, err = decField(in.TaxRate, base+".tax_rate", false)
		if err != nil {
			return InvoiceItem{}, err
		}
	}
	it := InvoiceItem{Qty: qty, UnitCost: cost, TaxRate: rate, Description: strPtr(in.Description)}
	if in.ProductID != "" {
		p, v, hasVar, err := s.resolveRef(ctx, tenantID, idx, in.ProductID, in.VariantID)
		if err != nil {
			return InvoiceItem{}, err
		}
		it.ProductID = &p.ID
		if hasVar {
			it.VariantID = v.ID
		}
	}
	it.LineTotal = qty.Mul(cost).Mul(decimal.NewFromInt(1).Add(rate.Div(decimal.NewFromInt(100))))
	return it, nil
}

// VoidInvoice voids an invoice that has no allocations yet.
func (s *Service) VoidInvoice(ctx context.Context, actor identity.Actor, publicID string) (Invoice, error) {
	inv, err := s.openInvoice(ctx, actor, publicID)
	if err != nil {
		return inv, err
	}
	if inv.AmountPaid.IsPositive() {
		return inv, ErrInvoiceInUse
	}
	err = db.WithTx(ctx, s.conn, func(tx *sqlx.Tx) error {
		return s.fin.VoidInvoice(ctx, tx, inv.ID, actor.ID)
	})
	if err != nil {
		return inv, err
	}
	return s.fin.Invoice(ctx, s.conn, actor.TenantID, publicID)
}

func (s *Service) openInvoice(ctx context.Context, actor identity.Actor, publicID string) (Invoice, error) {
	inv, err := s.fin.Invoice(ctx, s.conn, actor.TenantID, publicID)
	if db.IsNotFound(err) {
		return inv, ErrDocNotFound
	}
	if err != nil {
		return inv, err
	}
	if inv.BranchID != nil && !actor.CanAccessBranch(*inv.BranchID) {
		return inv, ErrBranchAccess
	}
	return inv, nil
}

// Invoices lists invoices.
func (s *Service) Invoices(ctx context.Context, actor identity.Actor, supplierPub, status string, pg httpx.Page) ([]Invoice, int, error) {
	supplierID, err := s.filterSupplier(ctx, actor, supplierPub)
	if err != nil {
		return nil, 0, err
	}
	return s.fin.Invoices(ctx, actor.TenantID, supplierID, status, pg)
}

// GetInvoice loads one invoice.
func (s *Service) GetInvoice(ctx context.Context, actor identity.Actor, publicID string) (Invoice, error) {
	return s.openInvoice(ctx, actor, publicID)
}

// OpenInvoices lists a supplier's unpaid invoices (payment form).
func (s *Service) OpenInvoices(ctx context.Context, actor identity.Actor, supplierPub string) ([]Invoice, error) {
	sup, err := s.suppliers.ByPublicID(ctx, actor.TenantID, supplierPub)
	if db.IsNotFound(err) {
		return nil, ErrSupplierNotFound
	}
	if err != nil {
		return nil, err
	}
	rows, err := s.fin.OpenInvoices(ctx, actor.TenantID, sup.ID)
	if err != nil {
		return nil, err
	}
	out := rows[:0]
	for _, inv := range rows {
		if inv.BranchID == nil || actor.CanAccessBranch(*inv.BranchID) {
			out = append(out, inv)
		}
	}
	return out, nil
}

// ---- payments ------------------------------------------------------------

// PaymentRequest records a payment to a supplier with invoice allocations.
type PaymentRequest struct {
	SupplierID  string              `json:"supplier_id"`
	Method      string              `json:"method"`
	Amount      string              `json:"amount"`
	Reference   string              `json:"reference"`
	PaidAt      *string             `json:"paid_at"` // ISO; defaults to now
	Note        string              `json:"note"`
	Allocations []AllocationRequest `json:"allocations"`
}

// AllocationRequest ties part of a payment to an invoice public id.
type AllocationRequest struct {
	InvoiceID string `json:"invoice_id"` // invoice public id
	Amount    string `json:"amount"`
}

// CreatePayment posts an append-only supplier payment. Allocations may not
// exceed either the payment amount or each invoice's open balance; the
// invoice projections update in the same transaction.
func (s *Service) CreatePayment(ctx context.Context, actor identity.Actor, req PaymentRequest) (Payment, error) {
	if !slices.Contains(PaymentMethods, req.Method) {
		return Payment{}, ErrBadMethod
	}
	sup, err := s.supplier(ctx, actor.TenantID, req.SupplierID)
	if err != nil {
		return Payment{}, err
	}
	amount, err := decField(req.Amount, "amount", true)
	if err != nil {
		return Payment{}, err
	}
	pay := Payment{
		TenantID: actor.TenantID, SupplierID: sup.ID, PublicID: security.NewPublicID(),
		Method: req.Method, Amount: amount, Currency: "KES", Status: StatusPosted,
		Reference: strPtr(req.Reference), Note: strPtr(req.Note), CreatedBy: actor.ID,
	}
	pay.PaidAt = time.Now().UTC()
	if req.PaidAt != nil && *req.PaidAt != "" {
		t, err := parseTimestamp(*req.PaidAt)
		if err != nil {
			return pay, fieldErr("paid_at")
		}
		pay.PaidAt = t
	}
	err = db.WithTxRetry(ctx, s.conn, 3, func(tx *sqlx.Tx) error {
		pay.Allocations = nil
		allocated := decimal.Zero
		seenInv := map[string]bool{}
		for i, in := range req.Allocations {
			base := "allocations." + strconv.Itoa(i)
			if seenInv[in.InvoiceID] {
				return fieldErr(base + ".invoice_id")
			}
			seenInv[in.InvoiceID] = true
			amt, err := decField(in.Amount, base+".amount", true)
			if err != nil {
				return err
			}
			inv, err := s.fin.InvoiceForUpdate(ctx, tx, actor.TenantID, in.InvoiceID)
			if db.IsNotFound(err) {
				return fieldErr(base + ".invoice_id")
			}
			if err != nil {
				return err
			}
			if inv.SupplierID != sup.ID || inv.Status == StatusVoid {
				return fieldErr(base + ".invoice_id")
			}
			if inv.BranchID != nil && !actor.CanAccessBranch(*inv.BranchID) {
				return ErrBranchAccess
			}
			if amt.GreaterThan(inv.Balance()) {
				return ErrBadAmount
			}
			if err := s.fin.AddInvoicePaid(ctx, tx, inv.ID, amt.String()); err != nil {
				return err
			}
			pay.Allocations = append(pay.Allocations, PaymentAllocation{InvoiceID: inv.ID, Amount: amt})
			allocated = allocated.Add(amt)
		}
		if allocated.GreaterThan(pay.Amount) {
			return ErrBadAmount
		}
		return s.fin.CreatePayment(ctx, tx, &pay)
	})
	if err != nil {
		return Payment{}, err
	}
	return s.fin.Payment(ctx, s.conn, actor.TenantID, pay.PublicID)
}

// VoidPayment reverses a posted payment: the row stays (append-only) but its
// allocations stop counting toward invoices — re-settled in the same tx.
func (s *Service) VoidPayment(ctx context.Context, actor identity.Actor, publicID string) (Payment, error) {
	pay, err := s.fin.Payment(ctx, s.conn, actor.TenantID, publicID)
	if db.IsNotFound(err) {
		return pay, ErrDocNotFound
	}
	if err != nil {
		return pay, err
	}
	err = db.WithTx(ctx, s.conn, func(tx *sqlx.Tx) error {
		allocs, err := s.fin.VoidPayment(ctx, tx, pay.ID, actor.ID)
		if err != nil {
			return err
		}
		for _, a := range allocs {
			if err := s.fin.SettleInvoice(ctx, tx, a.InvoiceID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return pay, err
	}
	return s.fin.Payment(ctx, s.conn, actor.TenantID, publicID)
}

// Payments lists payments.
func (s *Service) Payments(ctx context.Context, actor identity.Actor, supplierPub string, pg httpx.Page) ([]Payment, int, error) {
	supplierID, err := s.filterSupplier(ctx, actor, supplierPub)
	if err != nil {
		return nil, 0, err
	}
	return s.fin.Payments(ctx, actor.TenantID, supplierID, pg)
}

// GetPayment loads one payment.
func (s *Service) GetPayment(ctx context.Context, actor identity.Actor, publicID string) (Payment, error) {
	pay, err := s.fin.Payment(ctx, s.conn, actor.TenantID, publicID)
	if db.IsNotFound(err) {
		return pay, ErrDocNotFound
	}
	return pay, err
}

// ---- credit notes ------------------------------------------------------------

// CreditNoteRequest creates a supplier credit note.
type CreditNoteRequest struct {
	SupplierID string `json:"supplier_id"`
	Amount     string `json:"amount"`
	Reason     string `json:"reason"`
	InvoiceID  string `json:"invoice_id,omitempty"` // the invoice it corrects
	Note       string `json:"note"`
}

// CreateCreditNote records an open supplier credit.
func (s *Service) CreateCreditNote(ctx context.Context, actor identity.Actor, req CreditNoteRequest) (CreditNote, error) {
	sup, err := s.supplier(ctx, actor.TenantID, req.SupplierID)
	if err != nil {
		return CreditNote{}, err
	}
	amount, err := decField(req.Amount, "amount", true)
	if err != nil {
		return CreditNote{}, err
	}
	if req.Reason == "" {
		return CreditNote{}, fieldErr("reason")
	}
	cn := CreditNote{
		TenantID: actor.TenantID, SupplierID: sup.ID, PublicID: security.NewPublicID(),
		Amount: amount, Status: StatusOpen, Reason: req.Reason, Note: strPtr(req.Note),
		CreatedBy: actor.ID,
	}
	if req.InvoiceID != "" {
		inv, err := s.fin.Invoice(ctx, s.conn, actor.TenantID, req.InvoiceID)
		if db.IsNotFound(err) {
			return cn, fieldErr("invoice_id")
		}
		if err != nil {
			return cn, err
		}
		if inv.SupplierID != sup.ID {
			return cn, fieldErr("invoice_id")
		}
		cn.InvoiceID = &inv.ID
	}
	err = db.WithTx(ctx, s.conn, func(tx *sqlx.Tx) error {
		return s.fin.CreateCreditNote(ctx, tx, &cn)
	})
	if err != nil {
		return cn, err
	}
	return s.fin.CreditNote(ctx, s.conn, actor.TenantID, cn.PublicID)
}

// ApplyCreditRequest applies part of a credit note to invoices.
type ApplyCreditRequest struct {
	Allocations []AllocationRequest `json:"allocations"`
}

// ApplyCredit settles invoices against a credit note — same projection rules
// as a payment allocation.
func (s *Service) ApplyCredit(ctx context.Context, actor identity.Actor, publicID string, req ApplyCreditRequest) (CreditNote, error) {
	note, err := s.fin.CreditNote(ctx, s.conn, actor.TenantID, publicID)
	if db.IsNotFound(err) {
		return note, ErrDocNotFound
	}
	if err != nil {
		return note, err
	}
	if note.Status != StatusOpen {
		return note, ErrBadState
	}
	err = db.WithTxRetry(ctx, s.conn, 3, func(tx *sqlx.Tx) error {
		locked, err := s.fin.CreditNoteForUpdate(ctx, tx, note.ID)
		if err != nil {
			return err
		}
		if locked.Status != StatusOpen {
			return ErrBadState
		}
		seen := map[string]bool{}
		for i, in := range req.Allocations {
			base := "allocations." + strconv.Itoa(i)
			if seen[in.InvoiceID] {
				return fieldErr(base + ".invoice_id")
			}
			seen[in.InvoiceID] = true
			amt, err := decField(in.Amount, base+".amount", true)
			if err != nil {
				return err
			}
			inv, err := s.fin.InvoiceForUpdate(ctx, tx, actor.TenantID, in.InvoiceID)
			if db.IsNotFound(err) {
				return fieldErr(base + ".invoice_id")
			}
			if err != nil {
				return err
			}
			if inv.SupplierID != note.SupplierID || inv.Status == StatusVoid {
				return fieldErr(base + ".invoice_id")
			}
			if inv.BranchID != nil && !actor.CanAccessBranch(*inv.BranchID) {
				return ErrBranchAccess
			}
			if amt.GreaterThan(inv.Balance()) {
				return ErrBadAmount
			}
			if err := s.fin.ApplyCredit(ctx, tx, locked.ID, inv.ID, amt.String()); err != nil {
				return err
			}
			if err := s.fin.AddInvoicePaid(ctx, tx, inv.ID, amt.String()); err != nil {
				return err
			}
		}
		if len(req.Allocations) == 0 {
			return ErrBadAmount
		}
		return nil
	})
	if err != nil {
		return note, err
	}
	return s.fin.CreditNote(ctx, s.conn, actor.TenantID, publicID)
}

// VoidCreditNote voids an unused credit note.
func (s *Service) VoidCreditNote(ctx context.Context, actor identity.Actor, publicID string) (CreditNote, error) {
	note, err := s.fin.CreditNote(ctx, s.conn, actor.TenantID, publicID)
	if db.IsNotFound(err) {
		return note, ErrDocNotFound
	}
	if err != nil {
		return note, err
	}
	err = db.WithTx(ctx, s.conn, func(tx *sqlx.Tx) error {
		return s.fin.VoidCreditNote(ctx, tx, note.ID, actor.ID)
	})
	if err != nil {
		return note, err
	}
	return s.fin.CreditNote(ctx, s.conn, actor.TenantID, publicID)
}

// CreditNotes lists credit notes.
func (s *Service) CreditNotes(ctx context.Context, actor identity.Actor, supplierPub, status string, pg httpx.Page) ([]CreditNote, int, error) {
	supplierID, err := s.filterSupplier(ctx, actor, supplierPub)
	if err != nil {
		return nil, 0, err
	}
	return s.fin.CreditNotes(ctx, actor.TenantID, supplierID, status, pg)
}

// GetCreditNote loads one credit note with its applications.
func (s *Service) GetCreditNote(ctx context.Context, actor identity.Actor, publicID string) (CreditNote, []CreditAllocation, error) {
	note, err := s.fin.CreditNote(ctx, s.conn, actor.TenantID, publicID)
	if db.IsNotFound(err) {
		return note, nil, ErrDocNotFound
	}
	if err != nil {
		return note, nil, err
	}
	allocs, err := s.fin.CreditAllocations(ctx, s.conn, note.ID)
	return note, allocs, err
}

// ---- supplier returns ------------------------------------------------------------

// ReturnRequest sends stock back to a supplier.
type ReturnRequest struct {
	BranchID   string              `json:"branch_id"`
	SupplierID string              `json:"supplier_id"`
	Reason     string              `json:"reason"`
	Note       string              `json:"note"`
	Items      []ReturnItemRequest `json:"items"`
}

// ReturnItemRequest is one line sent back.
type ReturnItemRequest struct {
	ProductID  string `json:"product_id"`
	VariantID  string `json:"variant_id,omitempty"`
	LocationID string `json:"location_id,omitempty"`
	Qty        string `json:"qty"`
	UnitCost   string `json:"unit_cost"`
}

// CreateReturn posts a supplier return: outbound 'supplier_return' movements
// and an open credit note for the returned value, all in one transaction.
func (s *Service) CreateReturn(ctx context.Context, actor identity.Actor, req ReturnRequest) (Return, error) {
	if !slices.Contains(ReturnReasons, req.Reason) {
		return Return{}, ErrBadReason
	}
	branchID, err := s.branch(ctx, actor, req.BranchID)
	if err != nil {
		return Return{}, err
	}
	sup, err := s.supplier(ctx, actor.TenantID, req.SupplierID)
	if err != nil {
		return Return{}, err
	}
	ret := Return{
		TenantID: actor.TenantID, BranchID: branchID, SupplierID: sup.ID,
		PublicID: security.NewPublicID(), Status: StatusPosted, Reason: req.Reason,
		Note: strPtr(req.Note), CreatedBy: actor.ID,
	}
	stockLines := make([]inventory.LineRequest, 0, len(req.Items))
	err = db.WithTxRetry(ctx, s.conn, 3, func(tx *sqlx.Tx) error {
		ret.Items = nil
		ret.Total = decimal.Zero
		stockLines = stockLines[:0]
		for i, in := range req.Items {
			base := "items." + strconv.Itoa(i)
			p, v, hasVar, err := s.resolveItem(ctx, actor.TenantID, i, in.ProductID, in.VariantID)
			if err != nil {
				return err
			}
			qty, err := decField(in.Qty, base+".qty", true)
			if err != nil {
				return err
			}
			cost, err := decField(in.UnitCost, base+".unit_cost", false)
			if err != nil {
				return err
			}
			loc, err := s.stock.LocationByPublicID(ctx, actor.TenantID, branchID, in.LocationID)
			if err != nil {
				return fieldErr(base + ".location_id")
			}
			it := ReturnItem{ProductID: p.ID, LocationID: loc.ID, Qty: qty, UnitCost: cost}
			if hasVar {
				it.VariantID = v.ID
			}
			ret.Items = append(ret.Items, it)
			ret.Total = ret.Total.Add(qty.Mul(cost))
			stockLines = append(stockLines, inventory.LineRequest{
				ProductID: in.ProductID, VariantID: in.VariantID,
				LocationID: loc.PublicID, Qty: in.Qty, UnitCost: strPtr(in.UnitCost),
			})
		}
		if len(ret.Items) == 0 {
			return ErrNoItems
		}
		if err := s.fin.CreateReturn(ctx, tx, &ret); err != nil {
			return err
		}
		cn := CreditNote{
			TenantID: actor.TenantID, SupplierID: sup.ID, PublicID: security.NewPublicID(),
			ReturnID: &ret.ID, Amount: ret.Total, Status: StatusOpen,
			Reason: "supplier return " + ret.PublicID, CreatedBy: actor.ID,
		}
		if err := s.fin.CreateCreditNote(ctx, tx, &cn); err != nil {
			return err
		}
		if err := s.fin.LinkReturnCredit(ctx, tx, ret.ID, cn.ID); err != nil {
			return err
		}
		ret.CreditNoteID = &cn.ID
		return s.stock.PostStockInTx(ctx, tx, actor.TenantID, actor.ID, branchID,
			"supplier_return", "supplier_return", ret.PublicID, req.Reason, req.Note, stockLines, -1)
	})
	if err != nil {
		return Return{}, err
	}
	return s.fin.Return(ctx, s.conn, actor.TenantID, ret.PublicID)
}

// Returns lists supplier returns.
func (s *Service) Returns(ctx context.Context, actor identity.Actor, branchPub, supplierPub string, pg httpx.Page) ([]Return, int, error) {
	branchID, err := s.filterBranch(ctx, actor, branchPub)
	if err != nil {
		return nil, 0, err
	}
	supplierID, err := s.filterSupplier(ctx, actor, supplierPub)
	if err != nil {
		return nil, 0, err
	}
	return s.fin.Returns(ctx, actor.TenantID, branchID, supplierID, pg)
}

// GetReturn loads one return.
func (s *Service) GetReturn(ctx context.Context, actor identity.Actor, publicID string) (Return, error) {
	d, err := s.fin.Return(ctx, s.conn, actor.TenantID, publicID)
	if db.IsNotFound(err) {
		return d, ErrDocNotFound
	}
	if err != nil {
		return d, err
	}
	if !actor.CanAccessBranch(d.BranchID) {
		return d, ErrBranchAccess
	}
	return d, nil
}
