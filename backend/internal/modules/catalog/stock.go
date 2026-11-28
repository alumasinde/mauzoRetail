package catalog

import (
	"context"
	"time"

	"github.com/shopspring/decimal"
)

// ProductBranch keys a stock quantity by product and branch in the
// inventory projection.
type ProductBranch struct {
	ProductID uint64
	BranchID  uint64
}

// StockReader is the inventory module's projection API (Phase 5). Defined
// here so catalog never imports inventory — the container adapts it to
// StockSource via NewStockSource.
type StockReader interface {
	// Totals returns on-hand per product across the tenant.
	Totals(ctx context.Context, tenantID uint64) (map[uint64]decimal.Decimal, error)
	// BranchTotals returns on-hand per (product, branch).
	BranchTotals(ctx context.Context, tenantID uint64) (map[ProductBranch]decimal.Decimal, error)
	// DailyNet returns net movement per day per (product, branch) since t.
	DailyNet(ctx context.Context, tenantID uint64, since time.Time) (map[string]map[ProductBranch]decimal.Decimal, error)
}

// NewStockSource adapts an inventory StockReader to the StockSource seam.
func NewStockSource(r StockReader) StockSource { return stockSource{r} }

type stockSource struct{ r StockReader }

func (s stockSource) Totals(ctx context.Context, tenantID uint64) (map[uint64]decimal.Decimal, error) {
	return s.r.Totals(ctx, tenantID)
}

func (s stockSource) BranchTotals(ctx context.Context, tenantID uint64) (map[pb]decimal.Decimal, error) {
	in, err := s.r.BranchTotals(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	out := make(map[pb]decimal.Decimal, len(in))
	for k, v := range in {
		out[pb{k.ProductID, k.BranchID}] = v
	}
	return out, nil
}

func (s stockSource) DailyNet(ctx context.Context, tenantID uint64, since time.Time) (map[string]map[pb]decimal.Decimal, error) {
	in, err := s.r.DailyNet(ctx, tenantID, since)
	if err != nil {
		return nil, err
	}
	out := make(map[string]map[pb]decimal.Decimal, len(in))
	for day, rows := range in {
		m := make(map[pb]decimal.Decimal, len(rows))
		for k, v := range rows {
			m[pb{k.ProductID, k.BranchID}] = v
		}
		out[day] = m
	}
	return out, nil
}
