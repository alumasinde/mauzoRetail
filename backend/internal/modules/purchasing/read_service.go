package purchasing

import (
	"context"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
)

// ---- derived reads ------------------------------------------------------------

// Payables is the supplier balance sheet: what the tenant owes, broken into
// invoiced/settled/advances/credit, plus credit-limit headroom.
func (s *Service) Payables(ctx context.Context, actor identity.Actor) ([]PayableRow, error) {
	return s.fin.Payables(ctx, actor.TenantID)
}

// Prices compares supplier terms for one product (list cost vs last received).
func (s *Service) Prices(ctx context.Context, actor identity.Actor, productPub string) ([]PriceRow, error) {
	p, err := s.products.Get(ctx, actor.TenantID, productPub)
	if err != nil {
		return nil, ErrProductInvalid
	}
	return s.fin.Prices(ctx, actor.TenantID, p.ID)
}

// History is the received-purchases ledger filtered by product and/or supplier.
func (s *Service) History(ctx context.Context, actor identity.Actor, productPub, supplierPub string, pg httpx.Page) ([]HistoryRow, int, error) {
	var productID uint64
	if productPub != "" {
		p, err := s.products.Get(ctx, actor.TenantID, productPub)
		if err != nil {
			return nil, 0, ErrProductInvalid
		}
		productID = p.ID
	}
	supplierID, err := s.filterSupplier(ctx, actor, supplierPub)
	if err != nil {
		return nil, 0, err
	}
	return s.fin.History(ctx, actor.TenantID, productID, supplierID, pg)
}

// SupplierPayable is one supplier's row for the directory card.
func (s *Service) SupplierPayable(ctx context.Context, actor identity.Actor, supplierPub string) (PayableRow, error) {
	sup, err := s.suppliers.ByPublicID(ctx, actor.TenantID, supplierPub)
	if db.IsNotFound(err) {
		return PayableRow{}, ErrSupplierNotFound
	}
	if err != nil {
		return PayableRow{}, err
	}
	rows, err := s.fin.Payables(ctx, actor.TenantID)
	if err != nil {
		return PayableRow{}, err
	}
	for _, r := range rows {
		if r.SupplierID == sup.ID {
			return r, nil
		}
	}
	return PayableRow{SupplierPublicID: sup.PublicID, SupplierName: sup.Name, CreditLimit: sup.CreditLimit}, nil
}
