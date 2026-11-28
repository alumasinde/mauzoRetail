package inventory

import (
	"context"
	"time"

	"github.com/shopspring/decimal"

	"mauzoretail/internal/modules/catalog"
)

// Totals reports on-hand per product across the tenant — the catalog
// StockSource seam (list badges + overview low-stock).
func (s *Service) Totals(ctx context.Context, tenantID uint64) (map[uint64]decimal.Decimal, error) {
	return s.repo.TotalByProduct(ctx, tenantID)
}

// BranchTotals reports on-hand per (product, branch).
func (s *Service) BranchTotals(ctx context.Context, tenantID uint64) (map[catalog.ProductBranch]decimal.Decimal, error) {
	return s.repo.TotalByProductBranch(ctx, tenantID)
}

// DailyNet reports net movement per day per (product, branch) since t.
func (s *Service) DailyNet(ctx context.Context, tenantID uint64, since time.Time) (map[string]map[catalog.ProductBranch]decimal.Decimal, error) {
	return s.repo.NetByDay(ctx, tenantID, since)
}
