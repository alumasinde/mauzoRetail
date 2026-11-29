package sales

import (
	"context"
	"fmt"
	"strconv"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
	"mauzoretail/internal/core/security"
	"mauzoretail/internal/modules/catalog"
	"mauzoretail/internal/modules/customers"
	"mauzoretail/internal/modules/inventory"
	"mauzoretail/internal/modules/payments"
	"mauzoretail/internal/modules/roles"
	"mauzoretail/internal/modules/tenants"
)

// Products is the catalog seam: resolve a product (with variants) for pricing
// and stock decisions.
type Products interface {
	Get(ctx context.Context, tenantID uint64, publicID string) (catalog.Product, error)
}

// Customers resolves a customer public id to its record (credit checks read
// the limit here) and answers the group's pricing tier.
type Customers interface {
	ByPublicID(ctx context.Context, tenantID uint64, publicID string) (customers.Customer, error)
	// GroupPriceFor resolves a customer's group price-list row (ok=false when
	// no row matches); the caller falls back to the group discount percent.
	GroupPriceFor(ctx context.Context, q db.Querier, tenantID, groupID, productID, variantID uint64) (decimal.Decimal, bool, error)
	// GroupDiscountPct resolves the group's percent (0 without a group).
	GroupDiscountPct(ctx context.Context, q db.Querier, tenantID, groupID uint64) (decimal.Decimal, error)
}

// Branches resolves branch public ids within a tenant.
type Branches interface {
	BranchByPublicID(ctx context.Context, tenantID uint64, publicID string) (uint64, error)
}

// Terminals resolves a terminal public id for till sales.
type Terminals interface {
	TerminalByPublicID(ctx context.Context, tenantID uint64, publicID string) (uint64, error)
}

// Stock is the inventory seam: checkout decrements stock and flips serials
// inside the sale's transaction; a void posts the compensating movements.
type Stock interface {
	PostStockInTx(ctx context.Context, tx *sqlx.Tx, tenantID, actorID, branchID uint64,
		kind, refType, refID, reason, note string, items []inventory.LineRequest, sign int) error
	SellSerialsInTx(ctx context.Context, tx *sqlx.Tx, tenantID, branchID uint64,
		codes []string, refPublicID string) ([]inventory.Serial, error)
	ReturnSerialsInTx(ctx context.Context, tx *sqlx.Tx, serialIDs []uint64, refPublicID string) error
	AvailableQty(ctx context.Context, tenantID, branchID uint64, productPub, variantPub string) (decimal.Decimal, error)
}

// Payments is the payments seam: tenders are written and allocated inside the
// checkout transaction; a void reverses the allocations.
type Payments interface {
	PostInTx(ctx context.Context, tx *sqlx.Tx, actor identity.Actor, t payments.Tender,
		sessionID, customerID uint64) (payments.Payment, payments.PaymentMethod, error)
	AllocateInTx(ctx context.Context, tx *sqlx.Tx, tenantID, paymentID, saleID uint64, amount decimal.Decimal) error
	VoidAllocationsForSaleInTx(ctx context.Context, tx *sqlx.Tx, saleID uint64) error
	CustomerOutstanding(ctx context.Context, q db.Querier, tenantID, customerID uint64) (decimal.Decimal, error)
	TendersForSale(ctx context.Context, q db.Querier, saleID uint64) ([]payments.Payment, error)
}

// RoleLimits reads the actor's role caps (discount ceiling) at checkout.
type RoleLimits interface {
	LimitsByRoleID(ctx context.Context, tenantID, roleID uint64) (roles.Limits, error)
}

// Sessions resolves an open cash session for till sales — implemented by the
// pos module and linked post-construction to avoid an import cycle.
type Sessions interface {
	// OpenSessionByPublicID returns (session, terminal, branch) internal ids
	// for an open session; err when missing or closed.
	OpenSessionByPublicID(ctx context.Context, tenantID uint64, publicID string) (sessionID, terminalID, branchID uint64, err error)
}

// Tenants loads the tenant record for the receipt header.
type Tenants interface {
	ByID(ctx context.Context, id uint64) (tenants.Tenant, error)
}

// Service implements the sell-side workflows.
type Service struct {
	conn         *sqlx.DB
	repo         *Repo
	products     Products
	customers    Customers
	branches     Branches
	terminals    Terminals
	stock        Stock
	payments     Payments
	limits       RoleLimits
	sessions     Sessions
	tenants      Tenants
	taxInclusive func(ctx context.Context, tenantID uint64) bool
	receipt      func(ctx context.Context, tenantID uint64) (footer string, paperMM int)
}

// NewService wires the sales service.
func NewService(conn *sqlx.DB, repo *Repo, products Products, customers Customers,
	branches Branches, terminals Terminals, stock Stock, payments Payments,
	limits RoleLimits, tenants Tenants) *Service {
	return &Service{conn: conn, repo: repo, products: products, customers: customers,
		branches: branches, terminals: terminals, stock: stock, payments: payments,
		limits: limits, tenants: tenants}
}

// SetSessions links the pos session resolver after both services exist.
func (s *Service) SetSessions(sess Sessions) { s.sessions = sess }

// SetTaxResolver links the tenant's tax.prices_include_vat setting — prices
// carry VAT inside them unless the tenant sells tax-exclusive.
func (s *Service) SetTaxResolver(fn func(ctx context.Context, tenantID uint64) bool) {
	s.taxInclusive = fn
}

func (s *Service) taxMode(ctx context.Context, tenantID uint64) bool {
	if s.taxInclusive == nil {
		return true // VAT-inclusive is the Kenyan retail default
	}
	return s.taxInclusive(ctx, tenantID)
}

// SetReceiptSettings links the receipt.footer / receipt.paper_width settings
// for the printed document.
func (s *Service) SetReceiptSettings(fn func(ctx context.Context, tenantID uint64) (string, int)) {
	s.receipt = fn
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

// customer resolves an active customer; empty pub → no customer.
func (s *Service) customer(ctx context.Context, tenantID uint64, pub string) (*customers.Customer, error) {
	if pub == "" {
		return nil, nil
	}
	c, err := s.customers.ByPublicID(ctx, tenantID, pub)
	if err != nil || c.Status != "active" {
		return nil, ErrCustomer
	}
	return &c, nil
}

// maxDiscount reads the actor's role discount ceiling (nil limit = unlimited).
func (s *Service) maxDiscount(ctx context.Context, actor identity.Actor) (*decimal.Decimal, error) {
	if s.limits == nil || actor.RoleID == 0 {
		return nil, nil
	}
	l, err := s.limits.LimitsByRoleID(ctx, actor.TenantID, actor.RoleID)
	if err != nil {
		return nil, err
	}
	if !l.MaxDiscountPercent.Valid {
		return nil, nil
	}
	return &l.MaxDiscountPercent.Decimal, nil
}

// parseSalePct validates the sale-level discount percent (0–100).
func parseSalePct(raw string) (decimal.Decimal, error) {
	pct, err := decimal.NewFromString(orZero(raw))
	if err != nil || pct.IsNegative() || pct.GreaterThan(decimal.NewFromInt(100)) {
		return decimal.Zero, httpx.ErrValidation.WithDetails(map[string]any{"sale_discount_pct": "0–100"})
	}
	return pct, nil
}

// creditAmount validates the on-account portion of a sale: credit needs a
// customer and the sales.credit.create permission.
func (s *Service) creditAmount(actor identity.Actor, cust *customers.Customer, raw string) (decimal.Decimal, error) {
	credit, err := decimal.NewFromString(orZero(raw))
	if err != nil || credit.IsNegative() {
		return decimal.Zero, fieldErr(0, "credit")
	}
	if credit.IsPositive() {
		if cust == nil {
			return decimal.Zero, ErrCustomerRequired
		}
		if !actor.Can(PermCredit) {
			return decimal.Zero, ErrCreditDenied
		}
	}
	return credit, nil
}

// checkCreditLimit caps (open balance + this credit) at the customer's limit;
// sales.credit.override bypasses. Runs inside the checkout tx so the
// outstanding read sees committed rows only.
func (s *Service) checkCreditLimit(ctx context.Context, q db.Querier, actor identity.Actor,
	cust *customers.Customer, credit decimal.Decimal) error {
	if !credit.IsPositive() {
		return nil
	}
	outstanding, err := s.payments.CustomerOutstanding(ctx, q, actor.TenantID, cust.ID)
	if err != nil {
		return err
	}
	if outstanding.Add(credit).GreaterThan(cust.CreditLimit) && !actor.Can(PermCreditOverride) {
		return ErrCreditLimit
	}
	return nil
}

// fieldErr builds a validation error for items.N.field.
func fieldErr(i int, f string) *httpx.Error {
	return httpx.ErrValidation.WithDetails(map[string]any{
		"items." + strconv.Itoa(i) + "." + f: "required or invalid"})
}

func decField(i int, f, raw string, positive bool) (decimal.Decimal, error) {
	d, err := decimal.NewFromString(raw)
	if err != nil || (positive && d.LessThanOrEqual(decimal.Zero)) || (!positive && d.IsNegative()) {
		return decimal.Zero, fieldErr(i, f)
	}
	return d, nil
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// ---- draft / held lifecycle ---------------------------------------------------------

// SaleInput is the write payload for drafts, holds and checkout.
type SaleInput struct {
	BranchID        string        `json:"branch_id"`
	CustomerID      string        `json:"customer_id"`
	TerminalID      string        `json:"terminal_id,omitempty"`
	SessionID       string        `json:"session_id,omitempty"`
	SaleDiscountPct string        `json:"sale_discount_pct"`
	Note            string        `json:"note"`
	Credit          string        `json:"credit,omitempty"` // amount left on the customer's account
	Items           []ItemInput   `json:"items"`
	Tenders         []TenderInput `json:"tenders,omitempty"`
}

// ItemInput is one sale line in a request.
type ItemInput struct {
	ProductID   string   `json:"product_id"`
	VariantID   string   `json:"variant_id,omitempty"`
	Qty         string   `json:"qty"`
	UnitPrice   string   `json:"unit_price,omitempty"`   // override; needs sales.price.override
	DiscountPct string   `json:"discount_pct,omitempty"` // 0–100
	Serials     []string `json:"serials,omitempty"`      // scanned codes, serialised products
}

// TenderInput is one payment line of a checkout.
type TenderInput struct {
	MethodCode string `json:"method_code"`
	Amount     string `json:"amount"`
	Reference  string `json:"reference,omitempty"`
}

// line is a fully resolved item ready to write.
type line struct {
	item        Item
	product     catalog.Product
	variant     catalog.Variant
	hasVar      bool
	serialCodes []string
}

// buildLines resolves products, prices, discounts and tax for a sale. Actor
// perms decide whether price overrides and over-limit discounts pass.
func (s *Service) buildLines(ctx context.Context, actor identity.Actor, in SaleInput,
	cust *customers.Customer, taxInclusive bool) ([]line, error) {
	if len(in.Items) == 0 {
		return nil, ErrEmptySale
	}
	limit, err := s.maxDiscount(ctx, actor)
	if err != nil {
		return nil, err
	}
	salePct, err := parseSalePct(in.SaleDiscountPct)
	if err != nil {
		return nil, err
	}
	if limit != nil && salePct.GreaterThan(*limit) && !actor.Can(PermDiscount) {
		return nil, ErrDiscountLimit
	}
	// The customer's group percent is resolved once — a price-list row still
	// wins per line; the pct applies to lines without one (ADR 0006).
	var groupID uint64
	var gpct decimal.Decimal
	if cust != nil && cust.GroupID != nil {
		groupID = *cust.GroupID
		gpct, err = s.customers.GroupDiscountPct(ctx, s.conn, actor.TenantID, groupID)
		if err != nil {
			return nil, err
		}
	}
	out := make([]line, 0, len(in.Items))
	for i, it := range in.Items {
		l, err := s.resolveLine(ctx, actor, i, it, salePct, limit, groupID, gpct, taxInclusive)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, nil
}

// resolveLine resolves one input item: product, variant price, group tier,
// overrides, discounts, tax and serial rules.
func (s *Service) resolveLine(ctx context.Context, actor identity.Actor, i int, it ItemInput,
	salePct decimal.Decimal, limit *decimal.Decimal, groupID uint64, gpct decimal.Decimal,
	taxInclusive bool) (line, error) {
	p, err := s.products.Get(ctx, actor.TenantID, it.ProductID)
	if err != nil || p.Status != catalog.StatusActive || p.Kind == catalog.KindComposite {
		return line{}, fieldErr(i, "product_id")
	}
	l := line{product: p}
	price := p.Price
	if it.VariantID != "" {
		v, ok := pickVariant(p, it.VariantID)
		if !ok {
			return line{}, fieldErr(i, "variant_id")
		}
		l.variant, l.hasVar = v, true
		if v.Price != nil {
			price = *v.Price
		}
	}
	// Customer-group tier: a price-list row wins outright; otherwise the
	// group's percent trims the catalog price.
	if groupID != 0 {
		gp, ok, err := s.customers.GroupPriceFor(ctx, s.conn, actor.TenantID,
			groupID, p.ID, l.variant.ID)
		if err != nil {
			return line{}, err
		}
		if ok {
			price = gp
		} else if gpct.IsPositive() {
			price = price.Mul(decimal.NewFromInt(100).Sub(gpct)).DivRound(decimal.NewFromInt(100), 2)
		}
	}
	qty, err := decField(i, "qty", it.Qty, true)
	if err != nil {
		return line{}, err
	}
	overridden, err := linePrice(actor, i, it.UnitPrice, &price)
	if err != nil {
		return line{}, err
	}
	pct, err := lineDiscountPct(actor, i, it.DiscountPct, limit)
	if err != nil {
		return line{}, err
	}
	if l.serialCodes, err = lineSerials(p, i, qty, it.Serials); err != nil {
		return line{}, err
	}
	net, discount := netLine(qty, price, pct, salePct)
	taxRate := lineTaxRate(p)
	tax := lineTax(net, taxRate, taxInclusive)
	l.item = Item{
		ProductID: p.ID, Description: p.Name, SKU: p.SKU,
		Qty: qty, UnitPrice: price, PriceOverridden: overridden,
		DiscountPct: pct, DiscountAmount: discount,
		TaxRate: taxRate, TaxAmount: tax, UnitCost: p.Cost,
	}
	if l.hasVar {
		l.item.VariantID = l.variant.ID
		if l.variant.SKU != nil && *l.variant.SKU != "" {
			l.item.SKU = *l.variant.SKU
		}
		l.item.Description = p.Name + " — " + l.variant.Name
	}
	l.item.LineTotal = net
	if !taxInclusive {
		l.item.LineTotal = net.Add(tax)
	}
	return l, nil
}

func pickVariant(p catalog.Product, pub string) (catalog.Variant, bool) {
	for _, v := range p.Variants {
		if v.PublicID == pub {
			return v, true
		}
	}
	return catalog.Variant{}, false
}

// linePrice applies a unit-price override when given; needs
// sales.price.override.
func linePrice(actor identity.Actor, i int, raw string, price *decimal.Decimal) (bool, error) {
	if raw == "" {
		return false, nil
	}
	over, err := decField(i, "unit_price", raw, false)
	if err != nil {
		return false, err
	}
	if over.Equal(*price) {
		return false, nil
	}
	if !actor.Can(PermPriceOverride) {
		return false, ErrOverrideDenied
	}
	*price = over
	return true, nil
}

func lineDiscountPct(actor identity.Actor, i int, raw string, limit *decimal.Decimal) (decimal.Decimal, error) {
	pct, err := decimal.NewFromString(orZero(raw))
	if err != nil || pct.IsNegative() || pct.GreaterThan(decimal.NewFromInt(100)) {
		return decimal.Zero, fieldErr(i, "discount_pct")
	}
	if limit != nil && pct.GreaterThan(*limit) && !actor.Can(PermDiscount) {
		return decimal.Zero, ErrDiscountLimit
	}
	return pct, nil
}

func lineTaxRate(p catalog.Product) decimal.Decimal {
	if p.TaxCategory == catalog.TaxExempt || p.TaxCategory == catalog.TaxZeroRated || p.VatRate == nil {
		return decimal.Zero
	}
	return *p.VatRate
}

// lineSerials enforces the serialised-tracking rule: exactly one scanned code
// per whole unit, and no codes on untracked lines.
func lineSerials(p catalog.Product, i int, qty decimal.Decimal, codes []string) ([]string, error) {
	if p.TrackingMode != catalog.TrackSerialized {
		if len(codes) > 0 {
			return nil, fieldErr(i, "serials")
		}
		return nil, nil
	}
	if !qty.Equal(qty.Truncate(0)) || int64(len(codes)) != qty.IntPart() {
		return nil, ErrSerialsRequired
	}
	return codes, nil
}

// netLine returns the line net (gross − line discount − sale discount) and the
// combined discount amount.
func netLine(qty, price, pct, salePct decimal.Decimal) (net, discount decimal.Decimal) {
	gross := qty.Mul(price)
	lineDiscount := gross.Mul(pct).DivRound(decimal.NewFromInt(100), 2)
	saleDiscount := gross.Sub(lineDiscount).Mul(salePct).DivRound(decimal.NewFromInt(100), 2)
	return gross.Sub(lineDiscount).Sub(saleDiscount), lineDiscount.Add(saleDiscount)
}

// lineTax extracts VAT from a net amount: inclusive prices carry the tax
// inside (rate/(100+rate)); exclusive prices add it on top.
func lineTax(net, rate decimal.Decimal, inclusive bool) decimal.Decimal {
	if !rate.IsPositive() {
		return decimal.Zero
	}
	if inclusive {
		return net.Mul(rate).DivRound(rate.Add(decimal.NewFromInt(100)), 2)
	}
	return net.Mul(rate).DivRound(decimal.NewFromInt(100), 2)
}

// totals rolls resolved lines into head amounts.
func totals(ls []line) (sub, disc, tax, total decimal.Decimal) {
	for _, l := range ls {
		sub = sub.Add(l.item.Qty.Mul(l.item.UnitPrice))
		disc = disc.Add(l.item.DiscountAmount)
		tax = tax.Add(l.item.TaxAmount)
		total = total.Add(l.item.LineTotal)
	}
	return
}

// CreateDraft opens or edits a working sale (draft or held). Completing is a
// separate call so the UI can park carts freely.
func (s *Service) CreateDraft(ctx context.Context, actor identity.Actor, in SaleInput) (Sale, error) {
	branchID, err := s.branch(ctx, actor, in.BranchID)
	if err != nil {
		return Sale{}, err
	}
	cust, err := s.customer(ctx, actor.TenantID, in.CustomerID)
	if err != nil {
		return Sale{}, err
	}
	lines, err := s.buildLines(ctx, actor, in, cust, s.taxMode(ctx, actor.TenantID))
	if err != nil {
		return Sale{}, err
	}
	sub, disc, tax, total := totals(lines)
	var sale Sale
	err = db.WithTxRetry(ctx, s.conn, 3, func(tx *sqlx.Tx) error {
		no, err := s.repo.NextNo(ctx, tx, actor.TenantID, "sale")
		if err != nil {
			return err
		}
		sale = Sale{
			TenantID: actor.TenantID, BranchID: branchID,
			PublicID: security.NewPublicID(), SaleNo: docNo("S", no), Status: StatusDraft,
			UserID: actor.ID, Currency: "KES",
			Subtotal: sub, DiscountTotal: disc, TaxTotal: tax, Total: total,
			SaleDiscountPct: mustDec(orZero(in.SaleDiscountPct)),
			Note:            strPtr(in.Note), CreatedBy: actor.ID,
		}
		if cust != nil {
			sale.CustomerID = &cust.ID
		}
		if err := s.attachTerminal(ctx, actor, &sale, in); err != nil {
			return err
		}
		for _, l := range lines {
			sale.Items = append(sale.Items, l.item)
		}
		if err := s.repo.InsertSale(ctx, tx, &sale); err != nil {
			return err
		}
		return s.repo.InsertItems(ctx, tx, &sale)
	})
	if err != nil {
		return Sale{}, err
	}
	return s.Get(ctx, actor, sale.PublicID)
}

// UpdateDraft rewrites a draft/held sale's lines and head.
func (s *Service) UpdateDraft(ctx context.Context, actor identity.Actor, pub string, in SaleInput) (Sale, error) {
	existing, err := s.repo.ByPublicIDForUpdate(ctx, s.conn, actor.TenantID, pub)
	if err != nil {
		return Sale{}, mapNotFound(err)
	}
	if existing.Status != StatusDraft && existing.Status != StatusHeld {
		return Sale{}, ErrBadState
	}
	if !actor.CanAccessBranch(existing.BranchID) {
		return Sale{}, ErrBranchAccess
	}
	cust, err := s.customer(ctx, actor.TenantID, in.CustomerID)
	if err != nil {
		return Sale{}, err
	}
	lines, err := s.buildLines(ctx, actor, in, cust, s.taxMode(ctx, actor.TenantID))
	if err != nil {
		return Sale{}, err
	}
	sub, disc, tax, total := totals(lines)
	err = db.WithTxRetry(ctx, s.conn, 3, func(tx *sqlx.Tx) error {
		existing.CustomerID = nil
		if cust != nil {
			existing.CustomerID = &cust.ID
		}
		existing.Subtotal, existing.DiscountTotal = sub, disc
		existing.TaxTotal, existing.Total = tax, total
		existing.SaleDiscountPct = mustDec(orZero(in.SaleDiscountPct))
		existing.Note = strPtr(in.Note)
		existing.Items = nil
		for _, l := range lines {
			existing.Items = append(existing.Items, l.item)
		}
		return s.repo.UpdateDraft(ctx, tx, &existing)
	})
	if err != nil {
		return Sale{}, err
	}
	return s.Get(ctx, actor, pub)
}

// SetHeld parks or resumes a cart.
func (s *Service) SetHeld(ctx context.Context, actor identity.Actor, pub string, held bool) (Sale, error) {
	err := db.WithTxRetry(ctx, s.conn, 3, func(tx *sqlx.Tx) error {
		sale, err := s.repo.ByPublicIDForUpdate(ctx, tx, actor.TenantID, pub)
		if err != nil {
			return mapNotFound(err)
		}
		if !actor.CanAccessBranch(sale.BranchID) {
			return ErrBranchAccess
		}
		to := StatusHeld
		from := StatusDraft
		if !held {
			to, from = StatusDraft, StatusHeld
		}
		res, err := tx.ExecContext(ctx,
			`UPDATE sales SET status=? WHERE id=? AND status=?`, to, sale.ID, from)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrBadState
		}
		return nil
	})
	if err != nil {
		return Sale{}, err
	}
	return s.Get(ctx, actor, pub)
}

// Cancel drops a draft/held sale.
func (s *Service) Cancel(ctx context.Context, actor identity.Actor, pub string) error {
	sale, err := s.repo.ByPublicID(ctx, s.conn, actor.TenantID, pub)
	if err != nil {
		return mapNotFound(err)
	}
	if !actor.CanAccessBranch(sale.BranchID) {
		return ErrBranchAccess
	}
	return s.repo.Cancel(ctx, s.conn, actor.TenantID, pub)
}

// Get loads a sale with items.
func (s *Service) Get(ctx context.Context, actor identity.Actor, pub string) (Sale, error) {
	sale, err := s.repo.ByPublicID(ctx, s.conn, actor.TenantID, pub)
	if err != nil {
		return Sale{}, mapNotFound(err)
	}
	if !actor.CanAccessBranch(sale.BranchID) {
		return Sale{}, ErrBranchAccess
	}
	sale.Items, err = s.repo.Items(ctx, s.conn, sale.ID)
	return sale, err
}

// List returns filtered sales.
func (s *Service) List(ctx context.Context, actor identity.Actor, f Filter, pg httpx.Page) ([]Sale, int, error) {
	if f.BranchID != 0 && !actor.CanAccessBranch(f.BranchID) {
		return nil, 0, ErrBranchAccess
	}
	if f.BranchID == 0 && !actor.Access.AllBranches {
		// Restrict to the actor's branches: when scoped, list per-branch unless
		// the UI passes one. A scoped user with no branch filter sees their
		// first branch — keeps the query single-branch like inventory lists.
		if len(actor.Access.Branches) == 0 {
			return []Sale{}, 0, nil
		}
		f.BranchID = actor.Access.Branches[0]
	}
	return s.repo.List(ctx, actor.TenantID, f, pg)
}

// ---- seams for payments ------------------------------------------------------------

// SaleIDForPayment resolves a sale for allocation: returns its id, branch and
// remaining balance; ok=false when the sale cannot take payments.
func (s *Service) SaleIDForPayment(ctx context.Context, q db.Querier, tenantID uint64, pub string) (id, branchID uint64, balance decimal.Decimal, ok bool, err error) {
	sale, err := s.repo.ByPublicID(ctx, q, tenantID, pub)
	if db.IsNotFound(err) {
		return 0, 0, decimal.Zero, false, ErrNotFound
	}
	if err != nil {
		return 0, 0, decimal.Zero, false, err
	}
	if !sale.Open() {
		return 0, 0, decimal.Zero, false, nil
	}
	return sale.ID, sale.BranchID, sale.Balance(), true, nil
}

// RecomputePaidInTx refreshes a sale's cached paid total inside tx.
func (s *Service) RecomputePaidInTx(ctx context.Context, q db.Querier, saleID uint64) error {
	return s.repo.RecomputePaid(ctx, q, saleID)
}

// CustomerHistory reports the per-product purchase rollup for a customer.
func (s *Service) CustomerHistory(ctx context.Context, tenantID, customerID uint64) ([]HistoryRow, error) {
	return s.repo.CustomerHistory(ctx, s.conn, tenantID, customerID)
}

// CustomerOutstanding reports a customer's open credit balance.
func (s *Service) CustomerOutstanding(ctx context.Context, tenantID, customerID uint64) (decimal.Decimal, error) {
	return s.repo.CustomerOutstanding(ctx, s.conn, tenantID, customerID)
}

// attachTerminal resolves the optional terminal/session pair onto the sale.
// A session implies its terminal and must sit at the sale's branch.
func (s *Service) attachTerminal(ctx context.Context, actor identity.Actor, sale *Sale, in SaleInput) error {
	if in.SessionID != "" && s.sessions != nil {
		sessID, termID, sessBranch, err := s.sessions.OpenSessionByPublicID(ctx, actor.TenantID, in.SessionID)
		if err != nil {
			return err
		}
		if sessBranch != sale.BranchID {
			return ErrBranchAccess
		}
		sale.SessionID, sale.TerminalID = &sessID, &termID
		return nil
	}
	if in.TerminalID == "" {
		return nil
	}
	id, err := s.terminals.TerminalByPublicID(ctx, actor.TenantID, in.TerminalID)
	if err != nil {
		return ErrNotFound
	}
	sale.TerminalID = &id
	return nil
}

func mapNotFound(err error) error {
	if db.IsNotFound(err) {
		return ErrNotFound
	}
	return err
}

func orZero(s string) string {
	if s == "" {
		return "0"
	}
	return s
}

// docNo formats a sequential document number (S-000042).
func docNo(prefix string, n uint64) string {
	return fmt.Sprintf("%s-%06d", prefix, n)
}

func mustDec(s string) decimal.Decimal {
	d, _ := decimal.NewFromString(s)
	return d
}
