package customers

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"

	"mauzoretail/internal/core/audit"
	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
	"mauzoretail/internal/core/security"
	"mauzoretail/internal/modules/catalog"
)

var (
	// ErrGroupNotFound is raised for a missing or archived group.
	ErrGroupNotFound = httpx.NewError(404, "group_not_found", "Customer group not found.")
	// ErrGroupName is raised on a duplicate group name.
	ErrGroupName = httpx.NewError(409, "group_name_taken", "A group with that name already exists.")
	// ErrAdjustDenied is raised when a non-approver posts a balance adjustment.
	ErrAdjustDenied = httpx.NewError(403, "credit_adjust_denied",
		"Manual balance adjustments need the credit-adjust permission.")
	// ErrBadAdjustment is raised on an invalid adjustment kind or amount.
	ErrBadAdjustment = httpx.NewError(422, "bad_adjustment", "Adjustments need kind debit|credit and a positive amount.")
)

// Group is a pricing tier — members resolve its discount percent or its
// per-product price list at checkout (ADR 0006).
type Group struct {
	ID          uint64          `db:"id"`
	TenantID    uint64          `db:"tenant_id"`
	PublicID    string          `db:"public_id"`
	Name        string          `db:"name"`
	Description *string         `db:"description"`
	DiscountPct decimal.Decimal `db:"discount_pct"`
	Status      string          `db:"status"`
	CreatedAt   time.Time       `db:"created_at"`
	UpdatedAt   time.Time       `db:"updated_at"`
}

// GroupPrice is one tier-list row; VariantID 0 covers every variant.
type GroupPrice struct {
	ID        uint64          `db:"id"`
	GroupID   uint64          `db:"group_id"`
	ProductID uint64          `db:"product_id"`
	VariantID uint64          `db:"variant_id"`
	Price     decimal.Decimal `db:"price"`
	// join-only display fields
	ProductPublicID string `db:"product_public_id"`
	VariantPublicID string `db:"variant_public_id"`
	ProductName     string `db:"product_name"`
	SKU             string `db:"sku"`
}

// Adjustment is a manual credit-account move (append-only ledger).
type Adjustment struct {
	ID         uint64          `db:"id"`
	TenantID   uint64          `db:"tenant_id"`
	PublicID   string          `db:"public_id"`
	CustomerID uint64          `db:"customer_id"`
	Kind       string          `db:"kind"`
	Amount     decimal.Decimal `db:"amount"`
	Reason     string          `db:"reason"`
	CreatedBy  uint64          `db:"created_by"`
	CreatedAt  time.Time       `db:"created_at"`
	ActorName  string          `db:"actor_name"` // join-only
}

const groupCols = `id, tenant_id, public_id, name, description, discount_pct, status, created_at, updated_at`

// ---- groups repo ------------------------------------------------------------

func (r *Repo) groupByPublic(ctx context.Context, q db.Querier, tenantID uint64, pub string) (Group, error) {
	var g Group
	err := q.GetContext(ctx, &g,
		`SELECT `+groupCols+` FROM customer_groups WHERE public_id=? AND tenant_id=?`, pub, tenantID)
	return g, err
}

// ListGroups returns groups; archived are excluded unless all.
func (r *Repo) ListGroups(ctx context.Context, tenantID uint64, all bool) ([]Group, error) {
	where := `tenant_id=?`
	if !all {
		where += ` AND status='active'`
	}
	var out []Group
	err := r.db.SelectContext(ctx, &out,
		`SELECT `+groupCols+` FROM customer_groups WHERE `+where+` ORDER BY name`, tenantID)
	return out, err
}

// InsertGroup inserts a group.
func (r *Repo) InsertGroup(ctx context.Context, g *Group) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO customer_groups (tenant_id, public_id, name, description, discount_pct)
		 VALUES (?,?,?,?,?)`, g.TenantID, g.PublicID, g.Name, g.Description, g.DiscountPct)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	g.ID = db.U64(id)
	return nil
}

// UpdateGroup rewrites name/description/discount.
func (r *Repo) UpdateGroup(ctx context.Context, g *Group) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE customer_groups SET name=?, description=?, discount_pct=? WHERE id=? AND tenant_id=?`,
		g.Name, g.Description, g.DiscountPct, g.ID, g.TenantID)
	return err
}

// ArchiveGroup flips a group to archived (members keep their history; the
// group stops resolving at checkout).
func (r *Repo) ArchiveGroup(ctx context.Context, tenantID, id uint64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE customer_groups SET status='archived' WHERE id=? AND tenant_id=?`, id, tenantID)
	return err
}

// GroupPrices lists the tier list with product display names.
func (r *Repo) GroupPrices(ctx context.Context, groupID uint64) ([]GroupPrice, error) {
	var out []GroupPrice
	err := r.db.SelectContext(ctx, &out,
		`SELECT gp.id, gp.group_id, gp.product_id, gp.variant_id, gp.price,
		        p.public_id AS product_public_id,
		        COALESCE(v.public_id,'') AS variant_public_id,
		        p.name AS product_name, p.sku
		 FROM customer_group_prices gp
		 JOIN products p ON p.id=gp.product_id
		 LEFT JOIN product_variants v ON v.id=gp.variant_id
		 WHERE gp.group_id=? ORDER BY p.name`, groupID)
	return out, err
}

// ReplaceGroupPrices rewrites a group's whole price list inside tx.
func (r *Repo) ReplaceGroupPrices(ctx context.Context, tx *sqlx.Tx, tenantID, groupID uint64, rows []GroupPrice) error {
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM customer_group_prices WHERE group_id=? AND tenant_id=?`, groupID, tenantID); err != nil {
		return err
	}
	for i := range rows {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO customer_group_prices (tenant_id, group_id, product_id, variant_id, price)
			 VALUES (?,?,?,?,?)`, tenantID, groupID, rows[i].ProductID, rows[i].VariantID, rows[i].Price); err != nil {
			return err
		}
	}
	return nil
}

// GroupPriceFor resolves the tier price for a product+variant: a
// variant-specific row wins over the product-wide (variant_id 0) row.
func (r *Repo) GroupPriceFor(ctx context.Context, q db.Querier, tenantID, groupID, productID, variantID uint64) (decimal.Decimal, bool, error) {
	var price decimal.Decimal
	err := q.GetContext(ctx, &price,
		`SELECT gp.price FROM customer_group_prices gp
		 JOIN customer_groups g ON g.id=gp.group_id
		 WHERE gp.tenant_id=? AND gp.group_id=? AND gp.product_id=?
		   AND gp.variant_id IN (0, ?) AND g.status='active'
		 ORDER BY gp.variant_id DESC LIMIT 1`,
		tenantID, groupID, productID, variantID)
	if db.IsNotFound(err) {
		return decimal.Zero, false, nil
	}
	if err != nil {
		return decimal.Zero, false, err
	}
	return price, true, nil
}

// GroupDiscountPct returns the active group's percent (0 when archived).
func (r *Repo) GroupDiscountPct(ctx context.Context, q db.Querier, tenantID, groupID uint64) (decimal.Decimal, error) {
	var pct decimal.Decimal
	err := q.GetContext(ctx, &pct,
		`SELECT discount_pct FROM customer_groups WHERE id=? AND tenant_id=? AND status='active'`,
		groupID, tenantID)
	if db.IsNotFound(err) {
		return decimal.Zero, nil
	}
	return pct, err
}

// ---- adjustments repo --------------------------------------------------------

// InsertAdjustment writes a ledger row.
func (r *Repo) InsertAdjustment(ctx context.Context, q db.Querier, a *Adjustment) error {
	res, err := q.ExecContext(ctx,
		`INSERT INTO customer_adjustments (tenant_id, public_id, customer_id, kind, amount, reason, created_by)
		 VALUES (?,?,?,?,?,?,?)`,
		a.TenantID, a.PublicID, a.CustomerID, a.Kind, a.Amount, a.Reason, a.CreatedBy)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	a.ID = db.U64(id)
	return nil
}

// AdjustmentsFor lists a customer's ledger rows, newest first.
func (r *Repo) AdjustmentsFor(ctx context.Context, tenantID, customerID uint64) ([]Adjustment, error) {
	var out []Adjustment
	err := r.db.SelectContext(ctx, &out,
		`SELECT a.id, a.public_id, a.customer_id, a.kind, a.amount, a.reason, a.created_by, a.created_at,
		        CONCAT_WS(' ', u.first_name, u.middle_name, u.last_name) AS actor_name
		 FROM customer_adjustments a LEFT JOIN users u ON u.id=a.created_by
		 WHERE a.tenant_id=? AND a.customer_id=? ORDER BY a.id DESC`, tenantID, customerID)
	return out, err
}

// ---- service ---------------------------------------------------------------

// GroupUpsert is the group create/update payload.
type GroupUpsert struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	DiscountPct string `json:"discount_pct"`
}

// GroupResponse is the API view.
type GroupResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	DiscountPct string `json:"discount_pct"`
	Members     int    `json:"members,omitempty"`
	Status      string `json:"status"`
}

// GroupPriceRow is one price-list line in a PUT payload/response.
type GroupPriceRow struct {
	ProductID       string `json:"product_id"`
	VariantID       string `json:"variant_id,omitempty"`
	Price           string `json:"price"`
	ProductName     string `json:"product_name,omitempty"`
	VariantPublicID string `json:"variant_public_id,omitempty"`
	SKU             string `json:"sku,omitempty"`
}

func groupResponse(g Group) GroupResponse {
	out := GroupResponse{ID: g.PublicID, Name: g.Name, DiscountPct: g.DiscountPct.String(), Status: g.Status}
	if g.Description != nil {
		out.Description = *g.Description
	}
	return out
}

func (s *Service) groupByPublic(ctx context.Context, tenantID uint64, pub string) (Group, error) {
	g, err := s.repo.groupByPublic(ctx, s.repo.db, tenantID, pub)
	if db.IsNotFound(err) {
		return g, ErrGroupNotFound
	}
	return g, err
}

// ListGroups returns groups for the picker/manage UI.
func (s *Service) ListGroups(ctx context.Context, actor identity.Actor, all bool) ([]Group, error) {
	return s.repo.ListGroups(ctx, actor.TenantID, all)
}

func parseGroup(in GroupUpsert) (Group, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return Group{}, httpx.ErrValidation.WithDetails(map[string]any{"name": "required"})
	}
	pct, err := decimal.NewFromString(in.DiscountPct)
	if in.DiscountPct == "" {
		pct = decimal.Zero
	} else if err != nil || pct.IsNegative() || pct.GreaterThan(decimal.NewFromInt(100)) {
		return Group{}, httpx.ErrValidation.WithDetails(map[string]any{"discount_pct": "0–100"})
	}
	g := Group{Name: name, Description: opt(in.Description), DiscountPct: pct, Status: "active"}
	return g, nil
}

// CreateGroup registers a pricing tier.
func (s *Service) CreateGroup(ctx context.Context, actor identity.Actor, in GroupUpsert) (Group, error) {
	g, err := parseGroup(in)
	if err != nil {
		return g, err
	}
	g.TenantID, g.PublicID = actor.TenantID, security.NewPublicID()
	if err := s.repo.InsertGroup(ctx, &g); err != nil {
		if db.IsDuplicate(err) {
			return g, ErrGroupName
		}
		return g, err
	}
	return g, nil
}

// UpdateGroup rewrites a group.
func (s *Service) UpdateGroup(ctx context.Context, actor identity.Actor, pub string, in GroupUpsert) (Group, error) {
	g, err := s.groupByPublic(ctx, actor.TenantID, pub)
	if err != nil {
		return g, err
	}
	parsed, err := parseGroup(in)
	if err != nil {
		return g, err
	}
	g.Name, g.Description, g.DiscountPct = parsed.Name, parsed.Description, parsed.DiscountPct
	if err := s.repo.UpdateGroup(ctx, &g); err != nil {
		if db.IsDuplicate(err) {
			return g, ErrGroupName
		}
		return g, err
	}
	return g, nil
}

// ArchiveGroup retires a group (members keep history; pricing stops resolving).
func (s *Service) ArchiveGroup(ctx context.Context, actor identity.Actor, pub string) error {
	g, err := s.groupByPublic(ctx, actor.TenantID, pub)
	if err != nil {
		return err
	}
	return s.repo.ArchiveGroup(ctx, actor.TenantID, g.ID)
}

// Products resolves public ids to product+variant internal ids for the
// price-list PUT — satisfied by catalog.Service.
type Products interface {
	Get(ctx context.Context, tenantID uint64, publicID string) (catalog.Product, error)
}

// SetProducts links the catalog resolver for price-list writes.
func (s *Service) SetProducts(p Products) { s.products = p }

// ListPrices returns a group's tier list.
func (s *Service) ListPrices(ctx context.Context, actor identity.Actor, pub string) ([]GroupPriceRow, error) {
	g, err := s.groupByPublic(ctx, actor.TenantID, pub)
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.GroupPrices(ctx, g.ID)
	if err != nil {
		return nil, err
	}
	out := make([]GroupPriceRow, len(rows))
	for i, r := range rows {
		out[i] = GroupPriceRow{
			ProductID: r.ProductPublicID, Price: r.Price.String(),
			ProductName: r.ProductName, SKU: r.SKU,
		}
		if r.VariantID != 0 {
			out[i].VariantID = r.VariantPublicID
		}
	}
	return out, nil
}

// ReplacePrices rewrites a group's tier list; every row's product/variant must
// resolve — the whole write is one transaction.
func (s *Service) ReplacePrices(ctx context.Context, actor identity.Actor, pub string, in []GroupPriceRow) ([]GroupPriceRow, error) {
	g, err := s.groupByPublic(ctx, actor.TenantID, pub)
	if err != nil {
		return nil, err
	}
	rows := make([]GroupPrice, 0, len(in))
	for i, r := range in {
		price, err := decimal.NewFromString(r.Price)
		if err != nil || !price.IsPositive() {
			return nil, httpx.ErrValidation.WithDetails(
				map[string]any{"rows." + strconv.Itoa(i) + ".price": "positive decimal required"})
		}
		p, err := s.products.Get(ctx, actor.TenantID, r.ProductID)
		if err != nil {
			return nil, httpx.ErrValidation.WithDetails(
				map[string]any{"rows." + strconv.Itoa(i) + ".product_id": "unknown product"})
		}
		var vid uint64
		if r.VariantID != "" {
			found := false
			for _, v := range p.Variants {
				if v.PublicID == r.VariantID {
					vid, found = v.ID, true
					break
				}
			}
			if !found {
				return nil, httpx.ErrValidation.WithDetails(
					map[string]any{"rows." + strconv.Itoa(i) + ".variant_id": "unknown variant for product"})
			}
		}
		rows = append(rows, GroupPrice{ProductID: p.ID, VariantID: vid, Price: price})
	}
	err = db.WithTxRetry(ctx, s.repo.db, 3, func(tx *sqlx.Tx) error {
		return s.repo.ReplaceGroupPrices(ctx, tx, actor.TenantID, g.ID, rows)
	})
	if err != nil {
		return nil, err
	}
	return s.ListPrices(ctx, actor, pub)
}

// Adjust posts a manual balance move: 'debit' raises what the customer owes,
// 'credit' lowers it (write-off, goodwill). Sensitive permission + audit.
func (s *Service) Adjust(ctx context.Context, actor identity.Actor, pub, kind, amount, reason string) (Adjustment, error) {
	if !actor.Can(PermCreditAdjust) {
		return Adjustment{}, ErrAdjustDenied
	}
	if kind != "debit" && kind != "credit" {
		return Adjustment{}, ErrBadAdjustment
	}
	amt, err := decimal.NewFromString(amount)
	if err != nil || !amt.IsPositive() {
		return Adjustment{}, ErrBadAdjustment
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return Adjustment{}, ErrBadAdjustment
	}
	c, err := s.byPublic(ctx, actor.TenantID, pub)
	if err != nil {
		return Adjustment{}, err
	}
	a := Adjustment{
		PublicID: security.NewPublicID(), CustomerID: c.ID, Kind: kind,
		Amount: amt, Reason: reason, CreatedBy: actor.ID,
	}
	err = db.WithTxRetry(ctx, s.repo.db, 3, func(tx *sqlx.Tx) error {
		a.TenantID = actor.TenantID
		if err := s.repo.InsertAdjustment(ctx, tx, &a); err != nil {
			return err
		}
		return audit.Insert(ctx, tx, audit.Entry{
			TenantID: &actor.TenantID, ActorType: string(actor.Type), ActorID: &actor.ID,
			Action: "customer.adjusted", EntityType: "customer", EntityID: c.PublicID,
			Data: map[string]any{
				"customer": c.Display(), "kind": kind, "amount": amt.String(), "reason": reason,
			},
		})
	})
	return a, err
}

// Adjustments lists a customer's manual ledger rows.
func (s *Service) Adjustments(ctx context.Context, actor identity.Actor, pub string) ([]Adjustment, error) {
	c, err := s.byPublic(ctx, actor.TenantID, pub)
	if err != nil {
		return nil, err
	}
	return s.repo.AdjustmentsFor(ctx, actor.TenantID, c.ID)
}

// ---- seams for sales checkout --------------------------------------------------

// GroupPriceFor resolves the tier price for a product+variant inside a
// customer's group; ok=false when the group has no matching row.
func (s *Service) GroupPriceFor(ctx context.Context, q db.Querier, tenantID, groupID, productID, variantID uint64) (decimal.Decimal, bool, error) {
	return s.repo.GroupPriceFor(ctx, q, tenantID, groupID, productID, variantID)
}

// GroupDiscountPct resolves the group's percent (0 without a group).
func (s *Service) GroupDiscountPct(ctx context.Context, q db.Querier, tenantID, groupID uint64) (decimal.Decimal, error) {
	return s.repo.GroupDiscountPct(ctx, q, tenantID, groupID)
}
