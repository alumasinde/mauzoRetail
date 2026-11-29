package purchasing

import (
	"context"
	"strconv"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
	"mauzoretail/internal/core/security"
)

// ---- requisitions ------------------------------------------------------------

// RequisitionRequest is the create payload.
type RequisitionRequest struct {
	BranchID string                   `json:"branch_id"`
	Note     string                   `json:"note"`
	NeededBy *string                  `json:"needed_by"` // YYYY-MM-DD
	Items    []RequisitionItemRequest `json:"items"`
}

// RequisitionItemRequest is one requested line.
type RequisitionItemRequest struct {
	ProductID string `json:"product_id"`
	VariantID string `json:"variant_id,omitempty"`
	Qty       string `json:"qty"`
	Note      string `json:"note,omitempty"`
}

// CreateRequisition drafts a requisition.
func (s *Service) CreateRequisition(ctx context.Context, actor identity.Actor, req RequisitionRequest) (Requisition, error) {
	branchID, err := s.branch(ctx, actor, req.BranchID)
	if err != nil {
		return Requisition{}, err
	}
	needed, err := dateField(req.NeededBy, "needed_by")
	if err != nil {
		return Requisition{}, err
	}
	d := Requisition{
		TenantID: actor.TenantID, BranchID: branchID, PublicID: security.NewPublicID(),
		Status: ReqDraft, NeededBy: needed, CreatedBy: actor.ID,
	}
	if req.Note != "" {
		d.Note = &req.Note
	}
	for i, in := range req.Items {
		p, v, hasVar, err := s.resolveItem(ctx, actor.TenantID, i, in.ProductID, in.VariantID)
		if err != nil {
			return Requisition{}, err
		}
		qty, err := decField(in.Qty, "items."+strconv.Itoa(i)+".qty", true)
		if err != nil {
			return Requisition{}, err
		}
		it := RequisitionItem{ProductID: p.ID, Qty: qty, Note: strPtr(in.Note)}
		if hasVar {
			it.VariantID = v.ID
		}
		d.Items = append(d.Items, it)
	}
	if len(d.Items) == 0 {
		return Requisition{}, ErrNoItems
	}
	err = db.WithTx(ctx, s.conn, func(tx *sqlx.Tx) error {
		return s.repo.CreateRequisition(ctx, tx, &d)
	})
	return d, err
}

// DecideRequisition submits, approves or rejects a requisition. Approving
// requires a different user than the creator.
func (s *Service) DecideRequisition(ctx context.Context, actor identity.Actor, publicID, action string) (Requisition, error) {
	d, err := s.openRequisition(ctx, actor, publicID)
	if err != nil {
		return d, err
	}
	var from []string
	var to string
	switch action {
	case "submit":
		from, to = []string{ReqDraft}, ReqSubmitted
	case "approve":
		if d.CreatedBy == actor.ID {
			return d, ErrSelfApprove
		}
		from, to = []string{ReqSubmitted}, ReqApproved
	case "reject":
		if d.CreatedBy == actor.ID {
			return d, ErrSelfApprove
		}
		from, to = []string{ReqSubmitted}, ReqRejected
	default:
		return d, ErrBadState
	}
	var approver *uint64
	if to == ReqApproved || to == ReqRejected {
		approver = &actor.ID
	}
	if err := s.repo.SetRequisitionStatus(ctx, s.conn, d.ID, from, to, approver); err != nil {
		return d, err
	}
	return s.repo.Requisition(ctx, s.conn, actor.TenantID, publicID)
}

// CancelRequisition abandons a draft or submitted requisition.
func (s *Service) CancelRequisition(ctx context.Context, actor identity.Actor, publicID string) (Requisition, error) {
	d, err := s.openRequisition(ctx, actor, publicID)
	if err != nil {
		return d, err
	}
	if err := s.repo.SetRequisitionStatus(ctx, s.conn, d.ID,
		[]string{ReqDraft, ReqSubmitted}, ReqCancelled, nil); err != nil {
		return d, err
	}
	return s.repo.Requisition(ctx, s.conn, actor.TenantID, publicID)
}

// ConvertRequisition turns an approved requisition into a draft purchase
// order for the chosen supplier.
func (s *Service) ConvertRequisition(ctx context.Context, actor identity.Actor, publicID, supplierPub string) (PurchaseOrder, error) {
	d, err := s.openRequisition(ctx, actor, publicID)
	if err != nil {
		return PurchaseOrder{}, err
	}
	if d.Status != ReqApproved {
		return PurchaseOrder{}, ErrBadState
	}
	po := PurchaseOrder{}
	err = db.WithTx(ctx, s.conn, func(tx *sqlx.Tx) error {
		built, err := s.buildPO(ctx, actor, PORequest{
			BranchID: d.BranchPublicID, SupplierID: supplierPub, Items: nil,
		}, d.Items, &d.ID)
		if err != nil {
			return err
		}
		if err := s.repo.CreatePO(ctx, tx, &built); err != nil {
			return err
		}
		if err := s.repo.SetRequisitionStatus(ctx, tx, d.ID, []string{ReqApproved}, ReqConverted, nil); err != nil {
			return err
		}
		po = built
		return nil
	})
	if err != nil {
		return PurchaseOrder{}, err
	}
	return s.repo.PO(ctx, s.conn, actor.TenantID, po.PublicID)
}

func (s *Service) openRequisition(ctx context.Context, actor identity.Actor, publicID string) (Requisition, error) {
	d, err := s.repo.Requisition(ctx, s.conn, actor.TenantID, publicID)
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

// Requisitions lists requisitions.
func (s *Service) Requisitions(ctx context.Context, actor identity.Actor, branchPub, status string, pg httpx.Page) ([]Requisition, int, error) {
	branchID, err := s.filterBranch(ctx, actor, branchPub)
	if err != nil {
		return nil, 0, err
	}
	return s.repo.Requisitions(ctx, actor.TenantID, branchID, status, pg)
}

// GetRequisition loads one requisition.
func (s *Service) GetRequisition(ctx context.Context, actor identity.Actor, publicID string) (Requisition, error) {
	return s.openRequisition(ctx, actor, publicID)
}

// ---- purchase orders ------------------------------------------------------------

// PORequest is the create/update payload.
type PORequest struct {
	BranchID     string          `json:"branch_id"`
	SupplierID   string          `json:"supplier_id"`
	Reference    string          `json:"reference"`
	ExpectedDate *string         `json:"expected_date"` // YYYY-MM-DD
	Currency     string          `json:"currency"`
	Note         string          `json:"note"`
	Items        []POItemRequest `json:"items"`
}

// POItemRequest is one order line.
type POItemRequest struct {
	ProductID   string  `json:"product_id"`
	VariantID   string  `json:"variant_id,omitempty"`
	SupplierSKU string  `json:"supplier_sku,omitempty"`
	Qty         string  `json:"qty"`
	UnitCost    string  `json:"unit_cost"`
	TaxRate     *string `json:"tax_rate,omitempty"` // % override; default from product
}

// CreatePO drafts a purchase order.
func (s *Service) CreatePO(ctx context.Context, actor identity.Actor, req PORequest) (PurchaseOrder, error) {
	var po PurchaseOrder
	err := db.WithTx(ctx, s.conn, func(tx *sqlx.Tx) error {
		built, err := s.buildPO(ctx, actor, req, nil, nil)
		if err != nil {
			return err
		}
		if err := s.repo.CreatePO(ctx, tx, &built); err != nil {
			return err
		}
		po = built
		return nil
	})
	if err != nil {
		return po, err
	}
	return s.repo.PO(ctx, s.conn, actor.TenantID, po.PublicID)
}

// UpdatePO rewrites a draft order (lines replaced wholesale).
func (s *Service) UpdatePO(ctx context.Context, actor identity.Actor, publicID string, req PORequest) (PurchaseOrder, error) {
	po, err := s.openPO(ctx, actor, publicID)
	if err != nil {
		return po, err
	}
	if po.Status != PODraft {
		return po, ErrBadState
	}
	err = db.WithTx(ctx, s.conn, func(tx *sqlx.Tx) error {
		built, err := s.buildPO(ctx, actor, req, nil, nil)
		if err != nil {
			return err
		}
		built.ID = po.ID
		built.PublicID = po.PublicID
		return s.repo.ReplacePOItems(ctx, tx, &built)
	})
	if err != nil {
		return po, err
	}
	return s.repo.PO(ctx, s.conn, actor.TenantID, publicID)
}

// buildPO validates header + lines and computes totals. When lines come from a
// requisition (reqItems set), the request's Items field is ignored and each
// requisition line maps to an order line at the product's last cost.
func (s *Service) buildPO(ctx context.Context, actor identity.Actor, req PORequest,
	reqItems []RequisitionItem, reqID *uint64) (PurchaseOrder, error) {
	branchID, err := s.branch(ctx, actor, req.BranchID)
	if err != nil {
		return PurchaseOrder{}, err
	}
	sup, err := s.supplier(ctx, actor.TenantID, req.SupplierID)
	if err != nil {
		return PurchaseOrder{}, err
	}
	expected, err := dateField(req.ExpectedDate, "expected_date")
	if err != nil {
		return PurchaseOrder{}, err
	}
	po := PurchaseOrder{
		TenantID: actor.TenantID, BranchID: branchID, SupplierID: sup.ID,
		PublicID: security.NewPublicID(), RequisitionID: reqID, Status: PODraft,
		ExpectedDate: expected, Currency: "KES", CreatedBy: actor.ID,
	}
	if c := req.Currency; c != "" {
		if len(c) != 3 {
			return PurchaseOrder{}, fieldErr("currency")
		}
		po.Currency = c
	}
	po.Reference = strPtr(req.Reference)
	po.Note = strPtr(req.Note)

	if reqItems != nil {
		// Requisition conversion: take requested quantities, cost from product.
		for _, ri := range reqItems {
			p, err := s.products.Get(ctx, actor.TenantID, ri.ProductPublicID)
			if err != nil {
				return PurchaseOrder{}, fieldErr("items.product_id")
			}
			cost := decimal.Zero
			if p.Cost != nil {
				cost = *p.Cost
			}
			it, err := s.poLine(ctx, actor.TenantID, len(po.Items), POItemRequest{
				ProductID: ri.ProductPublicID, VariantID: ri.VariantPublicID,
				Qty: ri.Qty.String(), UnitCost: cost.String(),
			})
			if err != nil {
				return PurchaseOrder{}, err
			}
			po.Items = append(po.Items, it)
		}
	} else {
		for i, in := range req.Items {
			it, err := s.poLine(ctx, actor.TenantID, i, in)
			if err != nil {
				return PurchaseOrder{}, err
			}
			po.Items = append(po.Items, it)
		}
	}
	if len(po.Items) == 0 {
		return PurchaseOrder{}, ErrNoItems
	}
	for _, it := range po.Items {
		po.Subtotal = po.Subtotal.Add(it.LineTotal)
		po.TaxTotal = po.TaxTotal.Add(it.TaxAmount)
	}
	po.Total = po.Subtotal.Add(po.TaxTotal)
	return po, nil
}

// poLine resolves and prices one order line.
func (s *Service) poLine(ctx context.Context, tenantID uint64, idx int, in POItemRequest) (POItem, error) {
	p, v, hasVar, err := s.resolveItem(ctx, tenantID, idx, in.ProductID, in.VariantID)
	if err != nil {
		return POItem{}, err
	}
	base := "items." + strconv.Itoa(idx)
	qty, err := decField(in.Qty, base+".qty", true)
	if err != nil {
		return POItem{}, err
	}
	cost, err := decField(in.UnitCost, base+".unit_cost", false)
	if err != nil {
		return POItem{}, err
	}
	rate := decimal.Zero
	if in.TaxRate != nil {
		rate, err = decField(*in.TaxRate, base+".tax_rate", false)
		if err != nil {
			return POItem{}, err
		}
	} else if p.TaxCategory == "standard" && p.VatRate != nil {
		rate = *p.VatRate
	}
	it := POItem{
		PublicID: security.NewPublicID(), ProductID: p.ID, QtyOrdered: qty,
		UnitCost: cost, TaxRate: rate, SupplierSKU: strPtr(in.SupplierSKU),
	}
	if hasVar {
		it.VariantID = v.ID
	}
	it.LineTotal = qty.Mul(cost)
	it.TaxAmount = it.LineTotal.Mul(rate).Div(decimal.NewFromInt(100))
	return it, nil
}

// ApprovePO moves a draft to approved — commit-ready. Creators cannot approve
// their own order.
func (s *Service) ApprovePO(ctx context.Context, actor identity.Actor, publicID string) (PurchaseOrder, error) {
	po, err := s.openPO(ctx, actor, publicID)
	if err != nil {
		return po, err
	}
	if po.CreatedBy == actor.ID {
		return po, ErrSelfApprove
	}
	if err := s.repo.SetPOStatus(ctx, s.conn, po.ID, []string{PODraft}, POApproved, &actor.ID); err != nil {
		return po, err
	}
	return s.repo.PO(ctx, s.conn, actor.TenantID, publicID)
}

// CancelPO abandons an order before any receipt lands.
func (s *Service) CancelPO(ctx context.Context, actor identity.Actor, publicID string) (PurchaseOrder, error) {
	po, err := s.openPO(ctx, actor, publicID)
	if err != nil {
		return po, err
	}
	if err := s.repo.SetPOStatus(ctx, s.conn, po.ID, []string{PODraft, POApproved}, POCancelled, nil); err != nil {
		return po, err
	}
	return s.repo.PO(ctx, s.conn, actor.TenantID, publicID)
}

// ClosePO stops receiving on an approved or partially received order (the
// supplier can't deliver the rest) — the received part stays.
func (s *Service) ClosePO(ctx context.Context, actor identity.Actor, publicID string) (PurchaseOrder, error) {
	po, err := s.openPO(ctx, actor, publicID)
	if err != nil {
		return po, err
	}
	if err := s.repo.SetPOStatus(ctx, s.conn, po.ID, []string{POApproved, POPartial}, POClosed, nil); err != nil {
		return po, err
	}
	return s.repo.PO(ctx, s.conn, actor.TenantID, publicID)
}

func (s *Service) openPO(ctx context.Context, actor identity.Actor, publicID string) (PurchaseOrder, error) {
	po, err := s.repo.PO(ctx, s.conn, actor.TenantID, publicID)
	if db.IsNotFound(err) {
		return po, ErrDocNotFound
	}
	if err != nil {
		return po, err
	}
	if !actor.CanAccessBranch(po.BranchID) {
		return po, ErrBranchAccess
	}
	return po, nil
}

// POs lists purchase orders.
func (s *Service) POs(ctx context.Context, actor identity.Actor, branchPub, supplierPub, status string, pg httpx.Page) ([]PurchaseOrder, int, error) {
	branchID, err := s.filterBranch(ctx, actor, branchPub)
	if err != nil {
		return nil, 0, err
	}
	supplierID, err := s.filterSupplier(ctx, actor, supplierPub)
	if err != nil {
		return nil, 0, err
	}
	return s.repo.POs(ctx, actor.TenantID, branchID, supplierID, status, pg)
}

// GetPO loads one order.
func (s *Service) GetPO(ctx context.Context, actor identity.Actor, publicID string) (PurchaseOrder, error) {
	return s.openPO(ctx, actor, publicID)
}

// ---- filters ----------------------------------------------------------------

func (s *Service) filterBranch(ctx context.Context, actor identity.Actor, pub string) (uint64, error) {
	if pub == "" {
		return 0, nil
	}
	return s.branch(ctx, actor, pub)
}

func (s *Service) filterSupplier(ctx context.Context, actor identity.Actor, pub string) (uint64, error) {
	if pub == "" {
		return 0, nil
	}
	sup, err := s.suppliers.ByPublicID(ctx, actor.TenantID, pub)
	if db.IsNotFound(err) {
		return 0, ErrSupplierNotFound
	}
	if err != nil {
		return 0, err
	}
	return sup.ID, nil
}
