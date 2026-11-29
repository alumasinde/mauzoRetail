package sales

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
	"mauzoretail/internal/core/security"
)

// QuoteInput is the write payload for quotations.
type QuoteInput struct {
	BranchID   string      `json:"branch_id"`
	CustomerID string      `json:"customer_id"`
	ValidUntil string      `json:"valid_until"` // YYYY-MM-DD, optional
	Note       string      `json:"note"`
	Items      []ItemInput `json:"items"`
}

// CreateQuote writes a draft quotation.
func (s *Service) CreateQuote(ctx context.Context, actor identity.Actor, in QuoteInput) (Quote, error) {
	branchID, err := s.branch(ctx, actor, in.BranchID)
	if err != nil {
		return Quote{}, err
	}
	cust, err := s.customer(ctx, actor.TenantID, in.CustomerID)
	if err != nil {
		return Quote{}, err
	}
	validUntil, err := quoteDate(in.ValidUntil)
	if err != nil {
		return Quote{}, err
	}
	lines, err := s.buildLines(ctx, actor, SaleInput{
		BranchID: in.BranchID, CustomerID: in.CustomerID, Items: in.Items,
	}, cust, s.taxMode(ctx, actor.TenantID))
	if err != nil {
		return Quote{}, err
	}
	sub, disc, tax, total := totals(lines)
	var qt Quote
	err = db.WithTxRetry(ctx, s.conn, 3, func(tx *sqlx.Tx) error {
		no, err := s.repo.NextNo(ctx, tx, actor.TenantID, "quote")
		if err != nil {
			return err
		}
		qt = Quote{
			TenantID: actor.TenantID, BranchID: branchID,
			PublicID: security.NewPublicID(), QuoteNo: docNo("Q", no),
			Status: QuoteDraft, ValidUntil: validUntil, Currency: "KES",
			Subtotal: sub, DiscountTotal: disc, TaxTotal: tax, Total: total,
			Note: strPtr(in.Note), CreatedBy: actor.ID,
		}
		if cust != nil {
			qt.CustomerID = &cust.ID
		}
		for _, l := range lines {
			qt.Items = append(qt.Items, l.item)
		}
		if err := s.repo.InsertQuote(ctx, tx, &qt); err != nil {
			return err
		}
		return s.repo.InsertQuoteItems(ctx, tx, &qt)
	})
	if err != nil {
		return Quote{}, err
	}
	return s.GetQuote(ctx, actor, qt.PublicID)
}

// GetQuote loads a quote with items.
func (s *Service) GetQuote(ctx context.Context, actor identity.Actor, pub string) (Quote, error) {
	qt, err := s.repo.QuoteByPublicID(ctx, s.conn, actor.TenantID, pub)
	if err != nil {
		return Quote{}, mapQuoteNotFound(err)
	}
	if !actor.CanAccessBranch(qt.BranchID) {
		return Quote{}, ErrBranchAccess
	}
	qt.Items, err = s.repo.QuoteItems(ctx, s.conn, qt.ID)
	return qt, err
}

// ListQuotes returns filtered quotes.
func (s *Service) ListQuotes(ctx context.Context, actor identity.Actor, f QuoteFilter, pg httpx.Page) ([]Quote, int, error) {
	if f.BranchID != 0 && !actor.CanAccessBranch(f.BranchID) {
		return nil, 0, ErrBranchAccess
	}
	if f.BranchID == 0 && !actor.Access.AllBranches {
		if len(actor.Access.Branches) == 0 {
			return []Quote{}, 0, nil
		}
		f.BranchID = actor.Access.Branches[0]
	}
	return s.repo.ListQuotes(ctx, actor.TenantID, f, pg)
}

// SetQuoteStatus moves a quote between lifecycle states: draft → sent →
// accepted (or expired/cancelled from any open state).
func (s *Service) SetQuoteStatus(ctx context.Context, actor identity.Actor, pub, to string) (Quote, error) {
	allowed := map[string][]string{
		QuoteSent:      {QuoteDraft},
		QuoteAccepted:  {QuoteDraft, QuoteSent},
		QuoteExpired:   {QuoteDraft, QuoteSent},
		QuoteCancelled: {QuoteDraft, QuoteSent, QuoteAccepted},
	}
	from, ok := allowed[to]
	if !ok {
		return Quote{}, ErrQuoteState
	}
	err := db.WithTxRetry(ctx, s.conn, 3, func(tx *sqlx.Tx) error {
		qt, err := s.repo.QuoteForUpdate(ctx, tx, actor.TenantID, pub)
		if err != nil {
			return mapQuoteNotFound(err)
		}
		if !actor.CanAccessBranch(qt.BranchID) {
			return ErrBranchAccess
		}
		return s.repo.SetQuoteStatus(ctx, tx, qt.ID, from, to)
	})
	if err != nil {
		return Quote{}, err
	}
	return s.GetQuote(ctx, actor, pub)
}

// ConvertQuote turns an accepted/sent/draft quote into a draft sale the
// cashier can then check out. Conversion is atomic with the status flip.
func (s *Service) ConvertQuote(ctx context.Context, actor identity.Actor, pub string) (Sale, error) {
	var sale Sale
	err := db.WithTxRetry(ctx, s.conn, 3, func(tx *sqlx.Tx) error {
		qt, err := s.repo.QuoteForUpdate(ctx, tx, actor.TenantID, pub)
		if err != nil {
			return mapQuoteNotFound(err)
		}
		if !actor.CanAccessBranch(qt.BranchID) {
			return ErrBranchAccess
		}
		if qt.Status == QuoteConverted {
			return ErrAlreadyConverted
		}
		if qt.Status != QuoteDraft && qt.Status != QuoteSent && qt.Status != QuoteAccepted {
			return ErrQuoteState
		}
		items, err := s.repo.QuoteItems(ctx, tx, qt.ID)
		if err != nil {
			return err
		}
		no, err := s.repo.NextNo(ctx, tx, actor.TenantID, "sale")
		if err != nil {
			return err
		}
		sale = Sale{
			TenantID: actor.TenantID, BranchID: qt.BranchID,
			PublicID: security.NewPublicID(), SaleNo: docNo("S", no),
			Status: StatusDraft, CustomerID: qt.CustomerID,
			UserID: actor.ID, Currency: qt.Currency,
			Subtotal: qt.Subtotal, DiscountTotal: qt.DiscountTotal,
			TaxTotal: qt.TaxTotal, Total: qt.Total,
			Note: qt.Note, CreatedBy: actor.ID,
		}
		for _, it := range items {
			sale.Items = append(sale.Items, Item{
				ProductID: it.ProductID, VariantID: it.VariantID,
				Description: it.Description, SKU: it.SKU, Qty: it.Qty,
				UnitPrice: it.UnitPrice, DiscountPct: it.DiscountPct,
				DiscountAmount: it.DiscountAmount, TaxRate: it.TaxRate,
				TaxAmount: it.TaxAmount, LineTotal: it.LineTotal,
			})
		}
		if err := s.repo.InsertSale(ctx, tx, &sale); err != nil {
			return err
		}
		if err := s.repo.InsertItems(ctx, tx, &sale); err != nil {
			return err
		}
		return s.repo.MarkQuoteConverted(ctx, tx, qt.ID, sale.ID)
	})
	if err != nil {
		return Sale{}, err
	}
	return s.Get(ctx, actor, sale.PublicID)
}

func quoteDate(raw string) (*time.Time, error) {
	if raw == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return nil, httpx.ErrValidation.WithDetails(map[string]any{"valid_until": "YYYY-MM-DD"})
	}
	return &t, nil
}

func mapQuoteNotFound(err error) error {
	if db.IsNotFound(err) {
		return ErrQuoteNotFound
	}
	return err
}
