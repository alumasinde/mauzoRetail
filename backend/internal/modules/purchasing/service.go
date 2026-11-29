package purchasing

import (
	"context"
	"strconv"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
	"mauzoretail/internal/modules/catalog"
	"mauzoretail/internal/modules/inventory"
)

// Products is the slice of the catalog service purchasing needs: resolve a
// product (with variants) to internal ids and check it can be stocked.
type Products interface {
	Get(ctx context.Context, tenantID uint64, publicID string) (catalog.Product, error)
}

// Suppliers is the slice of the catalog supplier service purchasing needs:
// resolve a supplier public id to its record.
type Suppliers interface {
	ByPublicID(ctx context.Context, tenantID uint64, publicID string) (catalog.Supplier, error)
}

// Branches resolves branch public ids to internal ids within a tenant.
type Branches interface {
	BranchByPublicID(ctx context.Context, tenantID uint64, publicID string) (uint64, error)
}

// Stock is the inventory seam: goods receipts increment and supplier returns
// decrement stock inside the caller's transaction — never on the PO itself.
// LocationByPublicID resolves a location for the item rows' internal ids.
type Stock interface {
	PostStockInTx(ctx context.Context, tx *sqlx.Tx, tenantID, actorID, branchID uint64,
		kind, refType, refID, reason, note string, items []inventory.LineRequest, sign int) error
	LocationByPublicID(ctx context.Context, tenantID, branchID uint64, pub string) (inventory.Location, error)
}

// Service implements the procure-to-pay workflows.
type Service struct {
	conn      *sqlx.DB
	repo      *Repo
	fin       *FinRepo
	products  Products
	suppliers Suppliers
	branches  Branches
	stock     Stock
}

// NewService wires the purchasing service.
func NewService(conn *sqlx.DB, repo *Repo, fin *FinRepo, products Products,
	suppliers Suppliers, branches Branches, stock Stock) *Service {
	return &Service{conn: conn, repo: repo, fin: fin, products: products,
		suppliers: suppliers, branches: branches, stock: stock}
}

// ---- shared helpers --------------------------------------------------------------

// branch resolves a public id and enforces the actor's branch access.
func (s *Service) branch(ctx context.Context, actor identity.Actor, pub string) (uint64, error) {
	id, err := s.branches.BranchByPublicID(ctx, actor.TenantID, pub)
	if err != nil {
		return 0, err
	}
	if !actor.CanAccessBranch(id) {
		return 0, ErrBranchAccess
	}
	return id, nil
}

// supplier resolves an active supplier by public id.
func (s *Service) supplier(ctx context.Context, tenantID uint64, pub string) (catalog.Supplier, error) {
	sup, err := s.suppliers.ByPublicID(ctx, tenantID, pub)
	if db.IsNotFound(err) {
		return catalog.Supplier{}, ErrSupplierNotFound
	}
	if err != nil {
		return catalog.Supplier{}, err
	}
	if sup.Status != catalog.StatusActive {
		return catalog.Supplier{}, ErrSupplierInactive
	}
	return sup, nil
}

// resolveItem resolves a product/variant pair for a document line and checks
// the product can hold stock (POs and receipts only carry stocked goods).
func (s *Service) resolveItem(ctx context.Context, tenantID uint64, idx int, productPub, variantPub string) (catalog.Product, catalog.Variant, bool, error) {
	field := func(f string) *httpx.Error {
		return httpx.ErrValidation.WithDetails(map[string]any{
			"items." + strconv.Itoa(idx) + "." + f: "required or invalid",
		})
	}
	p, err := s.products.Get(ctx, tenantID, productPub)
	if err != nil {
		return catalog.Product{}, catalog.Variant{}, false, field("product_id")
	}
	if p.Kind == catalog.KindService || !p.TrackStock {
		return catalog.Product{}, catalog.Variant{}, false, ErrNotStocked
	}
	var v catalog.Variant
	if variantPub != "" {
		found := false
		for _, cand := range p.Variants {
			if cand.PublicID == variantPub {
				v, found = cand, true
				break
			}
		}
		if !found {
			return catalog.Product{}, catalog.Variant{}, false, field("variant_id")
		}
	}
	return p, v, variantPub != "", nil
}

// resolveRef resolves a product/variant pair without the stocked check —
// invoice lines may bill services as well as goods.
func (s *Service) resolveRef(ctx context.Context, tenantID uint64, idx int, productPub, variantPub string) (catalog.Product, catalog.Variant, bool, error) {
	field := func(f string) *httpx.Error {
		return httpx.ErrValidation.WithDetails(map[string]any{
			"items." + strconv.Itoa(idx) + "." + f: "required or invalid",
		})
	}
	p, err := s.products.Get(ctx, tenantID, productPub)
	if err != nil {
		return catalog.Product{}, catalog.Variant{}, false, field("product_id")
	}
	var v catalog.Variant
	if variantPub != "" {
		found := false
		for _, cand := range p.Variants {
			if cand.PublicID == variantPub {
				v, found = cand, true
				break
			}
		}
		if !found {
			return catalog.Product{}, catalog.Variant{}, false, field("variant_id")
		}
	}
	return p, v, variantPub != "", nil
}

// dec parses a positive decimal field.
func decField(raw, fieldPath string, positive bool) (decimal.Decimal, error) {
	d, err := decimal.NewFromString(raw)
	if err != nil {
		return decimal.Zero, fieldErr(fieldPath)
	}
	if positive && d.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero, fieldErr(fieldPath)
	}
	if !positive && d.IsNegative() {
		return decimal.Zero, fieldErr(fieldPath)
	}
	return d, nil
}

func fieldErr(path string) *httpx.Error {
	return httpx.ErrValidation.WithDetails(map[string]any{path: "required or invalid"})
}

// dateField parses an optional YYYY-MM-DD field.
func dateField(raw *string, path string) (*time.Time, error) {
	if raw == nil || *raw == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", *raw)
	if err != nil {
		return nil, fieldErr(path)
	}
	return &t, nil
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// parseTimestamp accepts RFC3339, "YYYY-MM-DD HH:MM:SS", or a bare date.
func parseTimestamp(raw string) (time.Time, error) {
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, strconv.ErrSyntax
}
