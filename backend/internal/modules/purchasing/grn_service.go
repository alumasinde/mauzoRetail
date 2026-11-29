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
	"mauzoretail/internal/modules/inventory"
)

// ---- goods receipts ------------------------------------------------------------

// ReceiptRequest is the receive payload. Items list what was physically
// accepted (and optionally rejected) per order line.
type ReceiptRequest struct {
	POID         string               `json:"po_id"`
	DeliveryNote string               `json:"delivery_note"`
	Note         string               `json:"note"`
	Items        []ReceiptItemRequest `json:"items"`
}

// ReceiptItemRequest is one received line.
type ReceiptItemRequest struct {
	POItemID        string                  `json:"po_item_id"` // order line public id
	Qty             string                  `json:"qty"`        // accepted into stock
	QtyRejected     string                  `json:"qty_rejected,omitempty"`
	RejectionReason string                  `json:"rejection_reason,omitempty"`
	LocationID      string                  `json:"location_id,omitempty"` // public id; default location when empty
	BatchNo         string                  `json:"batch_no,omitempty"`
	Expiry          *string                 `json:"expiry,omitempty"`
	Serials         []inventory.SerialInput `json:"serials,omitempty"`
}

// CreateReceipt posts a goods receipt against an approved/partial order: in
// one transaction it inserts the receipt rows, bumps received quantities,
// writes 'receive' movements (the only stock entry point) and re-evaluates the
// order's status. Retried as a unit on deadlock.
func (s *Service) CreateReceipt(ctx context.Context, actor identity.Actor, req ReceiptRequest) (Receipt, error) {
	if req.POID == "" {
		return Receipt{}, fieldErr("po_id")
	}
	var receipt Receipt
	err := db.WithTxRetry(ctx, s.conn, 3, func(tx *sqlx.Tx) error {
		po, err := s.repo.POForUpdate(ctx, tx, actor.TenantID, req.POID)
		if db.IsNotFound(err) {
			return ErrDocNotFound
		}
		if err != nil {
			return err
		}
		if !actor.CanAccessBranch(po.BranchID) {
			return ErrBranchAccess
		}
		if po.Status != POApproved && po.Status != POPartial {
			return ErrBadState
		}
		receipt = Receipt{
			TenantID: actor.TenantID, BranchID: po.BranchID, POID: po.ID, SupplierID: po.SupplierID,
			PublicID: security.NewPublicID(), Status: StatusPosted,
			DeliveryNote: strPtr(req.DeliveryNote), Note: strPtr(req.Note), ReceivedBy: actor.ID,
		}
		stockLines := make([]inventory.LineRequest, 0, len(req.Items))
		byID := map[string]POItem{}
		for _, it := range po.Items {
			byID[it.PublicID] = it
		}
		seen := map[string]bool{}
		for i, in := range req.Items {
			line, stock, err := s.receiptLine(ctx, tx, actor, po.BranchID, byID, seen, in, i)
			if err != nil {
				return err
			}
			receipt.Items = append(receipt.Items, line)
			if stock != nil {
				stockLines = append(stockLines, *stock)
			}
		}
		if len(receipt.Items) == 0 {
			return ErrNoItems
		}
		// Insert the receipt before posting stock so ref ids exist.
		if err := s.repo.CreateReceipt(ctx, tx, &receipt); err != nil {
			return err
		}
		for _, it := range receipt.Items {
			if it.POItemID != nil && it.Qty.IsPositive() {
				if err := s.repo.AddPOReceived(ctx, tx, *it.POItemID, it.Qty.String()); err != nil {
					return err
				}
			}
		}
		if len(stockLines) > 0 {
			if err := s.stock.PostStockInTx(ctx, tx, actor.TenantID, actor.ID, po.BranchID,
				inventory.MoveReceive, "goods_receipt", receipt.PublicID, "", req.Note, stockLines, +1); err != nil {
				return err
			}
		}
		full, err := s.repo.POFullyReceived(ctx, tx, po.ID)
		if err != nil {
			return err
		}
		next := POPartial
		if full {
			next = POReceived
		}
		return s.repo.SetPOStatus(ctx, tx, po.ID, []string{POApproved, POPartial}, next, nil)
	})
	if err != nil {
		return Receipt{}, err
	}
	return s.repo.Receipt(ctx, s.conn, actor.TenantID, receipt.PublicID)
}

// receiptLine validates one incoming line against the order, resolves the
// stock location and builds the matching ledger request.
func (s *Service) receiptLine(ctx context.Context, tx *sqlx.Tx, actor identity.Actor, branchID uint64,
	byID map[string]POItem, seen map[string]bool, in ReceiptItemRequest, idx int) (ReceiptItem, *inventory.LineRequest, error) {
	base := "items." + strconv.Itoa(idx)
	poItem, ok := byID[in.POItemID]
	if !ok {
		return ReceiptItem{}, nil, fieldErr(base + ".po_item_id")
	}
	if seen[in.POItemID] {
		return ReceiptItem{}, nil, fieldErr(base + ".po_item_id")
	}
	seen[in.POItemID] = true
	qty, err := decField(in.Qty, base+".qty", false)
	if err != nil {
		return ReceiptItem{}, nil, err
	}
	rejected := decimal.Zero
	if in.QtyRejected != "" {
		rejected, err = decField(in.QtyRejected, base+".qty_rejected", false)
		if err != nil {
			return ReceiptItem{}, nil, err
		}
	}
	if qty.Add(rejected).LessThanOrEqual(decimal.Zero) {
		return ReceiptItem{}, nil, ErrBadQty
	}
	if rejected.IsPositive() && in.RejectionReason == "" {
		return ReceiptItem{}, nil, fieldErr(base + ".rejection_reason")
	}
	if qty.GreaterThan(poItem.Outstanding()) {
		return ReceiptItem{}, nil, ErrOverReceive
	}
	item := ReceiptItem{
		POItemID: &poItem.ID, ProductID: poItem.ProductID, VariantID: poItem.VariantID,
		Qty: qty, QtyRejected: rejected, UnitCost: poItem.UnitCost,
	}
	if rejected.IsPositive() {
		item.RejectionReason = &in.RejectionReason
	}
	if !qty.IsPositive() {
		return item, nil, nil // rejected-only line: recorded, no stock
	}
	// Resolve the receiving location (item rows store the internal id); the
	// ledger re-resolves the same public id on post.
	loc, err := s.stock.LocationByPublicID(ctx, actor.TenantID, branchID, in.LocationID)
	if err != nil {
		return ReceiptItem{}, nil, fieldErr(base + ".location_id")
	}
	item.LocationID = loc.ID
	// The ledger needs public ids; look them up on the product rows.
	lr := inventory.LineRequest{
		Qty: qty.String(), UnitCost: strPtr(poItem.UnitCost.String()),
		LocationID: loc.PublicID, BatchNo: in.BatchNo, Expiry: in.Expiry, Serials: in.Serials,
	}
	lr.ProductID, err = s.productPublicID(ctx, tx, poItem.ProductID)
	if err != nil {
		return ReceiptItem{}, nil, err
	}
	if poItem.VariantID != 0 {
		lr.VariantID, err = s.variantPublicID(ctx, tx, poItem.VariantID)
		if err != nil {
			return ReceiptItem{}, nil, err
		}
	}
	return item, &lr, nil
}

// productPublicID / variantPublicID translate internal item ids to the public
// ids the inventory service expects on inbound line requests.
func (s *Service) productPublicID(ctx context.Context, q db.Querier, id uint64) (string, error) {
	var pub string
	err := q.GetContext(ctx, &pub, `SELECT public_id FROM products WHERE id=?`, id)
	return pub, err
}

func (s *Service) variantPublicID(ctx context.Context, q db.Querier, id uint64) (string, error) {
	var pub string
	err := q.GetContext(ctx, &pub, `SELECT public_id FROM product_variants WHERE id=?`, id)
	return pub, err
}

// Receipts lists goods receipts.
func (s *Service) Receipts(ctx context.Context, actor identity.Actor, branchPub, supplierPub, poPub string, pg httpx.Page) ([]Receipt, int, error) {
	branchID, err := s.filterBranch(ctx, actor, branchPub)
	if err != nil {
		return nil, 0, err
	}
	supplierID, err := s.filterSupplier(ctx, actor, supplierPub)
	if err != nil {
		return nil, 0, err
	}
	var poID uint64
	if poPub != "" {
		po, err := s.repo.PO(ctx, s.conn, actor.TenantID, poPub)
		if db.IsNotFound(err) {
			return nil, 0, ErrDocNotFound
		}
		if err != nil {
			return nil, 0, err
		}
		poID = po.ID
	}
	return s.repo.Receipts(ctx, actor.TenantID, branchID, supplierID, poID, pg)
}

// GetReceipt loads one receipt.
func (s *Service) GetReceipt(ctx context.Context, actor identity.Actor, publicID string) (Receipt, error) {
	d, err := s.repo.Receipt(ctx, s.conn, actor.TenantID, publicID)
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
