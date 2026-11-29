package customers_test

import (
	"context"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"

	"mauzoretail/internal/core/authz"
	"mauzoretail/internal/core/identity"
	"mauzoretail/internal/core/security"
	coresettings "mauzoretail/internal/core/settings"
	"mauzoretail/internal/modules/branches"
	"mauzoretail/internal/modules/catalog"
	"mauzoretail/internal/modules/customers"
	"mauzoretail/internal/modules/inventory"
	"mauzoretail/internal/modules/locations"
	"mauzoretail/internal/modules/payments"
	"mauzoretail/internal/modules/sales"
	"mauzoretail/internal/modules/tenants"
	"mauzoretail/internal/modules/terminals"
	"mauzoretail/internal/testutil"
)

type fixture struct {
	svc       *customers.Service
	pay       *payments.Service
	sales     *sales.Service
	cat       *catalog.Service
	inv       *inventory.Service
	conn      *sqlx.DB
	tenant    uint64
	branch    uint64
	branchPub string
	seller    identity.Actor // sales + collect, no credit approvals/adjustments
	owner     identity.Actor
}

func setup(t *testing.T) fixture {
	t.Helper()
	conn := testutil.DB(t)
	testutil.Truncate(t, conn,
		"customer_adjustments", "customer_group_prices",
		"sale_item_serials", "sale_items", "payment_allocations", "payments",
		"sales_quote_items", "sales_quotes", "sales",
		"cash_session_movements", "cash_sessions", "outbox_events", "audit_logs",
		"payment_methods", "tenant_counters", "customers", "customer_groups",
		"inventory_serials", "inventory_balances", "inventory_movements",
		"locations", "pos_terminals",
		"product_variants", "products", "branches", "tenants")
	ctx := context.Background()
	if _, err := conn.ExecContext(ctx,
		`INSERT INTO tenants (public_id, name, slug, status) VALUES (?, 'Cust Co', 'cust', 'active')`,
		security.NewPublicID()); err != nil {
		t.Fatal(err)
	}
	var tenantID uint64
	if err := conn.GetContext(ctx, &tenantID, `SELECT id FROM tenants WHERE slug='cust'`); err != nil {
		t.Fatal(err)
	}

	images, err := catalog.NewDiskImageStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	catSvc := catalog.NewService(conn, catalog.NewProductRepo(conn), catalog.NewTaxonomyRepo(conn),
		catalog.NewSupplierRepo(conn), images)
	branchSvc := branches.NewService(conn, branches.NewRepo(conn))
	settings := coresettings.NewStore(conn)
	invSvc := inventory.NewService(conn, inventory.NewRepo(conn),
		inventory.NewDocsRepo(conn), catSvc, branchSvc, settings)
	termSvc := terminals.NewService(terminals.NewRepo(conn), branchSvc)
	custSvc := customers.NewService(customers.NewRepo(conn))
	custSvc.SetProducts(catSvc)
	paySvc := payments.NewService(conn, payments.NewRepo(conn), custSvc)
	tenantSvc := tenants.NewService(tenants.NewRepo(conn), nil)
	salesSvc := sales.NewService(conn, sales.NewRepo(conn),
		catSvc, custSvc, branchSvc, termSvc, invSvc, paySvc, nil, tenantSvc)
	paySvc.SetSales(salesSvc)

	mods := map[string]bool{"sales": true, "payments": true, "customers": true,
		"inventory": true, "catalog": true, "pos": true}
	owner := identity.Actor{Type: identity.ActorUser, ID: 1, TenantID: tenantID, Role: "owner",
		Access: identity.Access{Perms: authz.AllOf(), AllBranches: true, Modules: mods}}
	seller := identity.Actor{Type: identity.ActorUser, ID: 2, TenantID: tenantID, Role: "sales_rep",
		Access: identity.Access{
			Perms: authz.NewSet("pos.use", "sales.sale.view", "sales.credit.create",
				"customers.customer.manage", "customers.customer.view", "payments.payment.collect"),
			AllBranches: true, Modules: mods}}

	b, err := branchSvc.Create(ctx, tenantID, branches.CreateRequest{Code: "MAIN", Name: "Main"})
	if err != nil {
		t.Fatal(err)
	}
	bid, err := branchSvc.BranchByPublicID(ctx, tenantID, b.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	locSvc := locations.NewService(locations.NewRepo(conn), branchSvc)
	if _, err := locSvc.CreateDefault(ctx, tenantID, bid, "Main store"); err != nil {
		t.Fatal(err)
	}
	return fixture{svc: custSvc, pay: paySvc, sales: salesSvc, cat: catSvc, inv: invSvc,
		conn: conn, tenant: tenantID, branch: bid, branchPub: b.PublicID,
		seller: seller, owner: owner}
}

func mkProduct(t *testing.T, f fixture, name, price string) catalog.Product {
	t.Helper()
	p, err := f.cat.Create(context.Background(), f.tenant, catalog.ProductRequest{
		Name: name, SKU: name, Price: price, TrackStock: boolP(true),
	})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func receive(t *testing.T, f fixture, p catalog.Product, qty string) {
	t.Helper()
	if err := f.inv.Receive(context.Background(), f.owner, f.branchPub,
		[]inventory.LineRequest{{ProductID: p.PublicID, Qty: qty}}, ""); err != nil {
		t.Fatalf("receive: %v", err)
	}
}

// mkCustomer creates a customer with a large credit limit — created by the
// owner since assigning limits needs customers.credit.approve.
func mkCustomer(t *testing.T, f fixture, groupID *string) customers.Customer {
	t.Helper()
	limit := "999999"
	c, err := f.svc.Create(context.Background(), f.owner, customers.Upsert{
		FirstName: "Jane", LastName: "Buyer", Phone: "0712345678",
		GroupID: groupID, CreditLimit: &limit,
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func creditSale(t *testing.T, f fixture, cust customers.Customer, p catalog.Product, qty, credit string) sales.Sale {
	t.Helper()
	res, err := f.sales.Checkout(context.Background(), f.seller, sales.SaleInput{
		BranchID:   f.branchPub,
		CustomerID: cust.PublicID,
		Credit:     credit,
		Items:      []sales.ItemInput{{ProductID: p.PublicID, Qty: qty}},
	}, "")
	if err != nil {
		t.Fatalf("credit sale: %v", err)
	}
	return res.Sale
}

func boolP(b bool) *bool { return &b }

// Group pricing tiers resolve at checkout: a price-list row wins outright,
// the group percent trims catalog prices, non-members pay list.
func TestGroupPricing(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	tiered := mkProduct(t, f, "Nails", "100")
	plain := mkProduct(t, f, "Hammer", "200")
	receive(t, f, tiered, "10")
	receive(t, f, plain, "10")

	g, err := f.svc.CreateGroup(ctx, f.owner, customers.GroupUpsert{
		Name: "Wholesale", DiscountPct: "10"})
	if err != nil {
		t.Fatalf("group: %v", err)
	}
	rows, err := f.svc.ReplacePrices(ctx, f.owner, g.PublicID, []customers.GroupPriceRow{
		{ProductID: tiered.PublicID, Price: "80"},
	})
	if err != nil || len(rows) != 1 || rows[0].Price != "80" {
		t.Fatalf("prices: %v %+v", err, rows)
	}
	member := mkCustomer(t, f, &g.PublicID)
	walkin := mkCustomer(t, f, nil)

	// Tier row wins for Nails; pct applies for Hammer.
	s := creditSale(t, f, member, tiered, "1", "80")
	if s.Items[0].UnitPrice.String() != "80" || s.Total.String() != "80" {
		t.Fatalf("tier price: %+v", s.Items[0])
	}
	s = creditSale(t, f, member, plain, "1", "180")
	if s.Items[0].UnitPrice.String() != "180" {
		t.Fatalf("pct price: %+v", s.Items[0])
	}
	// Non-member pays full price.
	s = creditSale(t, f, walkin, plain, "1", "200")
	if s.Items[0].UnitPrice.String() != "200" {
		t.Fatalf("list price: %+v", s.Items[0])
	}
	// Archived group stops resolving — member pays list again.
	if err := f.svc.ArchiveGroup(ctx, f.owner, g.PublicID); err != nil {
		t.Fatalf("archive: %v", err)
	}
	s = creditSale(t, f, member, tiered, "1", "100")
	if s.Items[0].UnitPrice.String() != "100" {
		t.Fatalf("archived group price: %+v", s.Items[0])
	}
}

// Statement derives a running ledger from sales + allocations + adjustments;
// the closing balance equals derived outstanding.
func TestStatement(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	p := mkProduct(t, f, "Cement", "500")
	receive(t, f, p, "5")
	c := mkCustomer(t, f, nil)

	s1 := creditSale(t, f, c, p, "1", "500") // owes 500
	s2 := creditSale(t, f, c, p, "1", "500") // owes 500

	pay, err := f.pay.Collect(ctx, f.seller, payments.CollectRequest{
		CustomerID: c.PublicID, MethodCode: "cash", Amount: "300",
		Allocations: []struct {
			SaleID string `json:"sale_id"`
			Amount string `json:"amount"`
		}{{SaleID: s1.PublicID, Amount: "300"}},
	})
	if err != nil || pay.Status != payments.StatusPosted {
		t.Fatalf("collect: %v %+v", err, pay)
	}
	if _, err := f.svc.Adjust(ctx, f.owner, c.PublicID, "debit", "50", "late fee"); err != nil {
		t.Fatalf("adjust: %v", err)
	}
	_ = s2

	st, err := f.pay.CustomerStatement(ctx, f.tenant, c.ID, "", "")
	if err != nil {
		t.Fatalf("statement: %v", err)
	}
	// sale, sale, payment, adjustment → 4 entries.
	if len(st.Entries) != 4 {
		t.Fatalf("entries=%d want 4: %+v", len(st.Entries), st.Entries)
	}
	if st.Entries[0].Kind != "sale" || st.Entries[0].Balance != "500" {
		t.Fatalf("first entry: %+v", st.Entries[0])
	}
	if st.Entries[2].Kind != "payment" || st.Entries[2].Credit != "300" {
		t.Fatalf("payment entry: %+v", st.Entries[2])
	}
	if st.Entries[3].Kind != "adjustment" || st.Entries[3].Debit != "50" {
		t.Fatalf("adjustment entry: %+v", st.Entries[3])
	}
	// Closing = 500+500-300+50 = 750; matches derived outstanding.
	if st.Closing != "750" {
		t.Fatalf("closing=%s want 750", st.Closing)
	}
	out, err := f.pay.CustomerOutstanding(ctx, f.conn, f.tenant, c.ID)
	if err != nil || out.String() != "750" {
		t.Fatalf("outstanding=%s err=%v", out, err)
	}
	// Period filter: entries from tomorrow → empty, opening = everything.
	tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	st2, err := f.pay.CustomerStatement(ctx, f.tenant, c.ID, tomorrow, "")
	if err != nil || len(st2.Entries) != 0 || st2.Opening != "750" {
		t.Fatalf("filtered statement: %+v err=%v", st2, err)
	}
}

// Receivables ages open balances by sale date and reports adjustments
// unbucketed.
func TestReceivables(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	p := mkProduct(t, f, "Paint", "400")
	receive(t, f, p, "5")
	old := mkCustomer(t, f, nil)
	recent := mkCustomer(t, f, nil)

	creditSale(t, f, old, p, "1", "400")
	creditSale(t, f, recent, p, "2", "800")
	// Backdate the old customer's sale into the 31–60 bucket.
	if _, err := f.conn.ExecContext(ctx,
		`UPDATE sales s JOIN customers c ON c.id=s.customer_id
		 SET s.completed_at = DATE_SUB(NOW(3), INTERVAL 45 DAY)
		 WHERE c.public_id=?`, old.PublicID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Adjust(ctx, f.owner, recent.PublicID, "credit", "50", "goodwill"); err != nil {
		t.Fatalf("adjust: %v", err)
	}

	rows, err := f.pay.Receivables(ctx, f.tenant)
	if err != nil {
		t.Fatalf("receivables: %v", err)
	}
	byID := map[string]payments.ReceivableRow{}
	for _, r := range rows {
		byID[r.PublicID] = r
	}
	// recent balance 800-50=750 > old 400 — rows sorted desc.
	if len(rows) != 2 || rows[0].PublicID != recent.PublicID {
		t.Fatalf("rows: %+v", rows)
	}
	if byID[old.PublicID].D31To60.String() != "400" || byID[old.PublicID].D0To30.String() != "0" {
		t.Fatalf("aging old: %+v", byID[old.PublicID])
	}
	if byID[recent.PublicID].D0To30.String() != "800" || byID[recent.PublicID].Adjustments.String() != "-50" ||
		byID[recent.PublicID].Balance.String() != "750" {
		t.Fatalf("aging recent: %+v", byID[recent.PublicID])
	}
}

// Manual adjustments are permission-gated, audited, and fold into outstanding
// (which the checkout credit-limit check reads).
func TestAdjustments(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	c := mkCustomer(t, f, nil)

	// seller lacks customers.credit.adjust.
	if _, err := f.svc.Adjust(ctx, f.seller, c.PublicID, "debit", "10", "x"); err == nil {
		t.Fatal("seller adjusted without permission")
	}
	a, err := f.svc.Adjust(ctx, f.owner, c.PublicID, "debit", "120", "opening balance")
	if err != nil {
		t.Fatalf("adjust: %v", err)
	}
	if a.Kind != "debit" || a.Amount.String() != "120" {
		t.Fatalf("adjustment: %+v", a)
	}
	out, err := f.pay.CustomerOutstanding(ctx, f.conn, f.tenant, c.ID)
	if err != nil || out.String() != "120" {
		t.Fatalf("outstanding=%s err=%v", out, err)
	}
	// Bad input rejected.
	if _, err := f.svc.Adjust(ctx, f.owner, c.PublicID, "weird", "1", "x"); err == nil {
		t.Fatal("bad kind accepted")
	}
	// Audit row exists.
	var n int
	if err := f.conn.GetContext(ctx, &n,
		`SELECT COUNT(*) FROM audit_logs WHERE action='customer.adjusted'`); err != nil || n != 1 {
		t.Fatalf("audit rows=%d err=%v", n, err)
	}
	// Listed for the account view.
	rows, err := f.svc.Adjustments(ctx, f.owner, c.PublicID)
	if err != nil || len(rows) != 1 || rows[0].Reason != "opening balance" {
		t.Fatalf("adjustments: %v %+v", err, rows)
	}
}

// Credit-limit decisions land in the audit trail on both create and update.
func TestCreditLimitAudit(t *testing.T) {
	f := setup(t)
	ctx := context.Background()

	limit := "1000"
	c, err := f.svc.Create(ctx, f.owner, customers.Upsert{
		FirstName: "Ted", LastName: "Lender", Phone: "0700000001", CreditLimit: &limit,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	raise := "2500"
	if _, err := f.svc.Update(ctx, f.owner, c.PublicID, customers.Upsert{
		FirstName: "Ted", LastName: "Lender", Phone: "0700000001", CreditLimit: &raise,
	}); err != nil {
		t.Fatalf("update: %v", err)
	}
	var n int
	if err := f.conn.GetContext(ctx, &n,
		`SELECT COUNT(*) FROM audit_logs WHERE action='customer.credit_limit'`); err != nil || n != 2 {
		t.Fatalf("limit audit rows=%d err=%v", n, err)
	}
	// seller cannot raise limits.
	deny := "5000"
	if _, err := f.svc.Update(ctx, f.seller, c.PublicID, customers.Upsert{
		FirstName: "Ted", LastName: "Lender", Phone: "0700000001", CreditLimit: &deny,
	}); err == nil {
		t.Fatal("seller raised a credit limit")
	}
}

// Purchase history rolls sale lines up per product for the account view.
func TestPurchaseHistory(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	p1 := mkProduct(t, f, "Sugar", "150")
	p2 := mkProduct(t, f, "Flour", "300")
	receive(t, f, p1, "5")
	receive(t, f, p2, "5")
	c := mkCustomer(t, f, nil)

	creditSale(t, f, c, p1, "2", "300")
	res, err := f.sales.Checkout(ctx, f.seller, sales.SaleInput{
		BranchID:   f.branchPub,
		CustomerID: c.PublicID,
		Items: []sales.ItemInput{
			{ProductID: p1.PublicID, Qty: "1"},
			{ProductID: p2.PublicID, Qty: "1"},
		},
		Tenders: []sales.TenderInput{{MethodCode: "cash", Amount: "450"}},
	}, "")
	if err != nil {
		t.Fatalf("checkout: %v", err)
	}
	if res.Sale.Total.String() != "450" {
		t.Fatalf("sale total=%s", res.Sale.Total)
	}
	hist, err := f.sales.CustomerHistory(ctx, f.tenant, c.ID)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(hist) != 2 {
		t.Fatalf("history rows=%d: %+v", len(hist), hist)
	}
	// Spend desc: Sugar 3×150=450 first, Flour 1×300=300.
	if hist[0].Description != "Sugar" || hist[0].QtyTotal.String() != "3" ||
		hist[0].SpendTotal.String() != "450" || hist[0].TimesBought != 2 {
		t.Fatalf("history[0]: %+v", hist[0])
	}
	if hist[1].Description != "Flour" || hist[1].TimesBought != 1 {
		t.Fatalf("history[1]: %+v", hist[1])
	}
}

// Group assignment on the customer record: set, read back, clear.
func TestGroupAssignment(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	g, err := f.svc.CreateGroup(ctx, f.owner, customers.GroupUpsert{Name: "Trade"})
	if err != nil {
		t.Fatalf("group: %v", err)
	}
	c := mkCustomer(t, f, &g.PublicID)
	got, err := f.svc.Get(ctx, f.owner, c.PublicID)
	if err != nil || got.GroupID == nil {
		t.Fatalf("group link: %+v err=%v", got, err)
	}
	// Clear with explicit empty group_id.
	empty := ""
	up, err := f.svc.Update(ctx, f.seller, c.PublicID, customers.Upsert{
		FirstName: "Jane", LastName: "Buyer", Phone: "0712345678", GroupID: &empty,
	})
	if err != nil || up.GroupID != nil {
		t.Fatalf("clear group: %+v err=%v", up, err)
	}
}
