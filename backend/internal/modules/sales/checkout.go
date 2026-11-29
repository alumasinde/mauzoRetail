package sales

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"

	"mauzoretail/internal/core/audit"
	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/identity"
	"mauzoretail/internal/core/outbox"
	"mauzoretail/internal/core/security"
	"mauzoretail/internal/modules/catalog"
	"mauzoretail/internal/modules/customers"
	"mauzoretail/internal/modules/inventory"
	"mauzoretail/internal/modules/payments"
)

// CheckoutResult is what the till gets back: the completed sale plus tender
// detail (change, method labels) for the receipt.
type CheckoutResult struct {
	Sale     Sale            `json:"sale"`
	Tenders  []TenderResult  `json:"tenders"`
	Paid     decimal.Decimal `json:"-"`
	Change   decimal.Decimal `json:"-"`
	Repeated bool            `json:"repeated,omitempty"`
}

// TenderResult is one applied tender with its method label and the change it
// returned (cash overpayment gives change on the cash tender).
type TenderResult struct {
	PaymentID string `json:"payment_id"`
	Method    string `json:"method_code"`
	Kind      string `json:"kind"`
	Label     string `json:"label"`
	Amount    string `json:"amount"`
	Reference string `json:"reference,omitempty"`
}

// Checkout atomically completes a sale: sale row, items, stock movements,
// serial flips, payments, allocations, audit and the outbox event all commit
// or roll back together. Idempotent on the Idempotency-Key header — a retried
// request returns the original sale instead of double-charging.
//
// A nil-sale ("draft id" form) creates the document on the fly; an existing
// draft/held id completes that document.
func (s *Service) Checkout(ctx context.Context, actor identity.Actor, in SaleInput, idemKey string) (CheckoutResult, error) {
	// Fast path: the key already completed — replay the same response.
	if res, ok, err := s.replay(ctx, actor, idemKey); ok || err != nil {
		return res, err
	}
	branchID, err := s.branch(ctx, actor, in.BranchID)
	if err != nil {
		return CheckoutResult{}, err
	}
	cust, err := s.customer(ctx, actor.TenantID, in.CustomerID)
	if err != nil {
		return CheckoutResult{}, err
	}
	lines, err := s.buildLines(ctx, actor, in, cust, s.taxMode(ctx, actor.TenantID))
	if err != nil {
		return CheckoutResult{}, err
	}
	credit, err := s.creditAmount(actor, cust, in.Credit)
	if err != nil {
		return CheckoutResult{}, err
	}

	var res CheckoutResult
	err = db.WithTxRetry(ctx, s.conn, 3, func(tx *sqlx.Tx) error {
		res = CheckoutResult{}
		if err := s.checkCreditLimit(ctx, tx, actor, cust, credit); err != nil {
			return err
		}
		sale, err := s.newSale(ctx, tx, actor, in, branchID, cust, lines, idemKey)
		if err != nil {
			return err
		}
		if err := s.postSaleStock(ctx, tx, actor, branchID, &sale, lines); err != nil {
			return err
		}
		if err := s.sellSerials(ctx, tx, actor, branchID, &sale, lines); err != nil {
			return err
		}
		out, err := s.postTenders(ctx, tx, actor, &sale, in, credit)
		if err != nil {
			return err
		}
		res.Tenders, res.Paid, res.Change = out.Tenders, out.Paid, out.Change
		sale.AmountPaid, sale.OnCredit = out.Allocated, credit
		sale.Status = saleStatus(out.Allocated, sale.Total)
		if err := s.repo.Complete(ctx, tx, &sale); err != nil {
			return err
		}
		res.Sale = sale
		return s.commitAudit(ctx, tx, actor, branchID, sale, in, credit, len(res.Tenders))
	})
	if err != nil {
		// Unique-key collision on the idempotency key: a concurrent retry won —
		// return that sale instead of an error.
		if r, ok, rerr := s.replay(ctx, actor, idemKey); ok && rerr == nil {
			return r, nil
		}
		return CheckoutResult{}, err
	}
	full, err := s.Get(ctx, actor, res.Sale.PublicID)
	if err != nil {
		return CheckoutResult{}, err
	}
	res.Sale = full
	return res, nil
}

// replay returns the already-completed sale for an Idempotency-Key retry
// (ok=false → the key has no completed sale yet).
func (s *Service) replay(ctx context.Context, actor identity.Actor, idemKey string) (CheckoutResult, bool, error) {
	if idemKey == "" {
		return CheckoutResult{}, false, nil
	}
	existing, err := s.repo.ByIdempotencyKey(ctx, s.conn, actor.TenantID, idemKey)
	if err != nil {
		return CheckoutResult{}, false, nil
	}
	full, err := s.Get(ctx, actor, existing.PublicID)
	if err != nil {
		return CheckoutResult{}, true, err
	}
	return CheckoutResult{Sale: full, Repeated: true}, true, nil
}

// newSale builds the completed document and writes it with its items.
func (s *Service) newSale(ctx context.Context, tx *sqlx.Tx, actor identity.Actor, in SaleInput,
	branchID uint64, cust *customers.Customer, lines []line, idemKey string) (Sale, error) {
	sub, disc, tax, total := totals(lines)
	no, err := s.repo.NextNo(ctx, tx, actor.TenantID, "sale")
	if err != nil {
		return Sale{}, err
	}
	now := time.Now()
	sale := Sale{
		TenantID: actor.TenantID, BranchID: branchID,
		PublicID: security.NewPublicID(), SaleNo: docNo("S", no),
		Status: StatusPendingPayment, UserID: actor.ID, Currency: "KES",
		Subtotal: sub, DiscountTotal: disc, TaxTotal: tax, Total: total,
		SaleDiscountPct: mustDec(orZero(in.SaleDiscountPct)),
		Note:            strPtr(in.Note), CompletedAt: &now, CreatedBy: actor.ID,
	}
	if cust != nil {
		sale.CustomerID = &cust.ID
	}
	if idemKey != "" {
		sale.IdempotencyKey = &idemKey
	}
	if err := s.attachTerminal(ctx, actor, &sale, in); err != nil {
		return Sale{}, err
	}
	for _, l := range lines {
		sale.Items = append(sale.Items, l.item)
	}
	if err := s.repo.InsertSale(ctx, tx, &sale); err != nil {
		return Sale{}, err
	}
	if err := s.repo.InsertItems(ctx, tx, &sale); err != nil {
		return Sale{}, err
	}
	return sale, nil
}

// postSaleStock writes one outbound movement group for every tracked line.
func (s *Service) postSaleStock(ctx context.Context, tx *sqlx.Tx, actor identity.Actor,
	branchID uint64, sale *Sale, lines []line) error {
	var stockLines []inventory.LineRequest
	for _, l := range lines {
		if l.product.Kind == catalog.KindService || !l.product.TrackStock {
			continue
		}
		lr := inventory.LineRequest{ProductID: l.product.PublicID, Qty: l.item.Qty.String()}
		if l.hasVar {
			lr.VariantID = l.variant.PublicID
		}
		stockLines = append(stockLines, lr)
	}
	if len(stockLines) == 0 {
		return nil
	}
	return s.stock.PostStockInTx(ctx, tx, actor.TenantID, actor.ID, branchID,
		inventory.MoveSale, "sale", sale.PublicID, "", saleNote(sale.Note), stockLines, -1)
}

// sellSerials flips each scanned unit to sold and links it to the sale line.
func (s *Service) sellSerials(ctx context.Context, tx *sqlx.Tx, actor identity.Actor,
	branchID uint64, sale *Sale, lines []line) error {
	itemIdx := map[uint64]int{}
	for i := range sale.Items {
		itemIdx[sale.Items[i].ProductID] = i
	}
	for _, l := range lines {
		if len(l.serialCodes) == 0 {
			continue
		}
		srs, err := s.stock.SellSerialsInTx(ctx, tx, actor.TenantID, branchID,
			l.serialCodes, sale.PublicID)
		if err != nil {
			return err
		}
		idx := itemIdx[l.product.ID]
		for _, sr := range srs {
			sale.Items[idx].SerialIDs = append(sale.Items[idx].SerialIDs, sr.ID)
		}
	}
	return s.repo.InsertSerialLinks(ctx, tx, sale.Items)
}

// tenderOutcome is the payment side of a completed sale.
type tenderOutcome struct {
	Tenders   []TenderResult
	Paid      decimal.Decimal
	Allocated decimal.Decimal
	Change    decimal.Decimal
}

// postTenders posts each tender and allocates it against the balance due
// (total − credit). A tender allocates at most what the sale still owes —
// an overpaid cash tender leaves the change unallocated on the payment.
// Overpayment is only legitimate as cash change: non-cash tenders pay at face
// value, so their sum may never exceed the amount due.
func (s *Service) postTenders(ctx context.Context, tx *sqlx.Tx, actor identity.Actor,
	sale *Sale, in SaleInput, credit decimal.Decimal) (tenderOutcome, error) {
	var out tenderOutcome
	var customerID, sessionID uint64
	if sale.CustomerID != nil {
		customerID = *sale.CustomerID
	}
	if sale.SessionID != nil {
		sessionID = *sale.SessionID
	}
	due := sale.Total.Sub(credit)
	for _, t := range in.Tenders {
		p, m, err := s.payments.PostInTx(ctx, tx, actor,
			payments.Tender{MethodCode: t.MethodCode, Amount: t.Amount, Reference: t.Reference},
			sessionID, customerID)
		if err != nil {
			return out, err
		}
		alloc := p.Amount
		if remaining := due.Sub(out.Allocated); alloc.GreaterThan(remaining) {
			alloc = remaining
		}
		if alloc.IsPositive() {
			if err := s.payments.AllocateInTx(ctx, tx, actor.TenantID, p.ID, sale.ID, alloc); err != nil {
				return out, err
			}
			out.Allocated = out.Allocated.Add(alloc)
		}
		out.Paid = out.Paid.Add(p.Amount)
		tr := TenderResult{PaymentID: p.PublicID, Method: m.Code, Kind: m.Kind,
			Label: m.Label, Amount: p.Amount.String()}
		if p.Reference != nil {
			tr.Reference = *p.Reference
		}
		out.Tenders = append(out.Tenders, tr)
	}
	if out.Paid.LessThan(due) {
		return out, ErrUnderpaid
	}
	nonCash := decimal.Zero
	for _, t := range out.Tenders {
		if t.Kind != payments.KindCash {
			nonCash = nonCash.Add(mustDec(t.Amount))
		}
	}
	if nonCash.GreaterThan(due) {
		return out, ErrOverpaid
	}
	out.Change = out.Paid.Sub(due) // zero unless cash overpaid
	return out, nil
}

func saleStatus(allocated, total decimal.Decimal) string {
	switch {
	case allocated.IsZero():
		return StatusPendingPayment
	case allocated.LessThan(total):
		return StatusPartiallyPaid
	default:
		return StatusCompleted
	}
}

// commitAudit writes the sale.completed audit entry and outbox event inside
// the checkout transaction.
func (s *Service) commitAudit(ctx context.Context, tx *sqlx.Tx, actor identity.Actor,
	branchID uint64, sale Sale, in SaleInput, credit decimal.Decimal, tenders int) error {
	if err := audit.Insert(ctx, tx, audit.Entry{
		TenantID: &actor.TenantID, BranchID: &branchID,
		ActorType: string(actor.Type), ActorID: &actor.ID,
		Action: "sale.completed", EntityType: "sale", EntityID: sale.PublicID,
		Data: map[string]any{
			"sale_no": sale.SaleNo, "total": sale.Total.String(),
			"paid": sale.AmountPaid.String(), "on_credit": credit.String(),
			"items": len(sale.Items), "tenders": tenders,
		},
	}); err != nil {
		return err
	}
	return outbox.Emit(ctx, tx, actor.TenantID, outbox.KindSaleCompleted, map[string]any{
		"sale_id": sale.PublicID, "sale_no": sale.SaleNo,
		"total": sale.Total.String(), "currency": sale.Currency,
		"customer_id": in.CustomerID, "branch_id": in.BranchID,
	})
}

// CompleteDraft finishes an existing draft/held document through the same
// single-transaction checkout (the draft row is completed in place).
func (s *Service) CompleteDraft(ctx context.Context, actor identity.Actor, pub string,
	in SaleInput, idemKey string) (CheckoutResult, error) {
	if res, ok, err := s.replay(ctx, actor, idemKey); ok || err != nil {
		return res, err
	}
	draft, err := s.repo.ByPublicID(ctx, s.conn, actor.TenantID, pub)
	if err != nil {
		return CheckoutResult{}, mapNotFound(err)
	}
	if draft.Status != StatusDraft && draft.Status != StatusHeld {
		return CheckoutResult{}, ErrBadState
	}
	if !actor.CanAccessBranch(draft.BranchID) {
		return CheckoutResult{}, ErrBranchAccess
	}
	// Cancel the draft then run the normal checkout against its branch —
	// the draft's mutable row yields to the append-only completed document.
	// (The draft keeps its own sale_no; the completed sale gets a new one —
	// that is correct: no-obligation carts are not receipts.)
	if err := s.repo.Cancel(ctx, s.conn, actor.TenantID, pub); err != nil {
		return CheckoutResult{}, err
	}
	in.BranchID = draft.BranchPublicID
	return s.Checkout(ctx, actor, in, idemKey)
}

// Void reverses a completed sale: compensating inbound stock movements, the
// sold serials return to stock, payment allocations void, and the head row
// freezes to voided — nothing is deleted.
func (s *Service) Void(ctx context.Context, actor identity.Actor, pub, reason string) (Sale, error) {
	if !actor.Can(PermVoid) {
		return Sale{}, ErrVoidDenied
	}
	err := db.WithTxRetry(ctx, s.conn, 3, func(tx *sqlx.Tx) error {
		sale, err := s.repo.ByPublicIDForUpdate(ctx, tx, actor.TenantID, pub)
		if err != nil {
			return mapNotFound(err)
		}
		if !actor.CanAccessBranch(sale.BranchID) {
			return ErrBranchAccess
		}
		if sale.Status != StatusCompleted && sale.Status != StatusPartiallyPaid && sale.Status != StatusPendingPayment {
			return ErrBadState
		}
		items, err := s.repo.Items(ctx, tx, sale.ID)
		if err != nil {
			return err
		}
		// Restock: +qty movements against the same document.
		var stockLines []inventory.LineRequest
		for _, it := range items {
			if it.ProductID == 0 {
				continue
			}
			lr := inventory.LineRequest{ProductID: it.ProductPublicID, Qty: it.Qty.String()}
			if it.VariantPublicID != "" {
				lr.VariantID = it.VariantPublicID
			}
			stockLines = append(stockLines, lr)
		}
		if len(stockLines) > 0 {
			if err := s.stock.PostStockInTx(ctx, tx, actor.TenantID, actor.ID, sale.BranchID,
				inventory.MoveSale, "sale", sale.PublicID, "void_restock",
				"void "+sale.SaleNo, stockLines, 1); err != nil {
				return err
			}
		}
		// Serials back to in_stock.
		serialIDs, err := s.repo.SerialIDsForSale(ctx, tx, sale.ID)
		if err != nil {
			return err
		}
		if len(serialIDs) > 0 {
			if err := s.stock.ReturnSerialsInTx(ctx, tx, serialIDs, sale.PublicID); err != nil {
				return err
			}
		}
		// Void payment allocations, then the head row.
		if err := s.payments.VoidAllocationsForSaleInTx(ctx, tx, sale.ID); err != nil {
			return err
		}
		if err := s.repo.Void(ctx, tx, sale.ID, actor.ID, reason); err != nil {
			return err
		}
		return audit.Insert(ctx, tx, audit.Entry{
			TenantID: &actor.TenantID, BranchID: &sale.BranchID,
			ActorType: string(actor.Type), ActorID: &actor.ID,
			Action: "sale.voided", EntityType: "sale", EntityID: sale.PublicID,
			Data: map[string]any{"sale_no": sale.SaleNo, "reason": reason,
				"total": sale.Total.String()},
		})
	})
	if err != nil {
		return Sale{}, err
	}
	return s.Get(ctx, actor, pub)
}

func saleNote(n *string) string {
	if n == nil {
		return ""
	}
	return *n
}
