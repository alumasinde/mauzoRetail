package sales_test

import (
	"context"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"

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
	svc       *sales.Service
	pay       *payments.Service
	cust      *customers.Service
	inv       *inventory.Service
	cat       *catalog.Service
	conn      *sqlx.DB
	tenant    uint64
	branch    uint64
	branchPub string
	cashier   identity.Actor // pos.use only — no credit/void/override perms
	seller    identity.Actor // can sell on credit but can't override the limit
	owner     identity.Actor // all perms
}

func setup(t *testing.T) fixture {
	t.Helper()
	conn := testutil.DB(t)
	testutil.Truncate(t, conn,
		"sale_item_serials", "sale_items", "payment_allocations", "payments",
		"sales_quote_items", "sales_quotes", "sales",
		"cash_session_movements", "cash_sessions", "outbox_events", "audit_logs",
		"payment_methods", "tenant_counters", "customer_adjustments",
		"customer_group_prices", "customers", "customer_groups",
		"inventory_serials", "inventory_balances", "inventory_movements",
		"locations", "pos_terminals",
		"product_variants", "products", "branches", "tenants")
	ctx := context.Background()
	if _, err := conn.ExecContext(ctx,
		`INSERT INTO tenants (public_id, name, slug, status) VALUES (?, 'Sale Shop', 'sal', 'active')`,
		security.NewPublicID()); err != nil {
		t.Fatal(err)
	}
	var tenantID uint64
	if err := conn.GetContext(ctx, &tenantID, `SELECT id FROM tenants WHERE slug='sal'`); err != nil {
		t.Fatal(err)
	}

	images, err := catalog.NewDiskImageStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	supRepo := catalog.NewSupplierRepo(conn)
	catSvc := catalog.NewService(conn, catalog.NewProductRepo(conn), catalog.NewTaxonomyRepo(conn), supRepo, images)
	branchSvc := branches.NewService(conn, branches.NewRepo(conn))
	settings := coresettings.NewStore(conn)
	invSvc := inventory.NewService(conn, inventory.NewRepo(conn),
		inventory.NewDocsRepo(conn), catSvc, branchSvc, settings)
	termSvc := terminals.NewService(terminals.NewRepo(conn), branchSvc)
	custSvc := customers.NewService(customers.NewRepo(conn))
	paySvc := payments.NewService(conn, payments.NewRepo(conn), custSvc)
	tenantSvc := tenants.NewService(tenants.NewRepo(conn), nil)
	salesSvc := sales.NewService(conn, sales.NewRepo(conn),
		catSvc, custSvc, branchSvc, termSvc, invSvc, paySvc, nil, tenantSvc)
	paySvc.SetSales(salesSvc)

	mods := map[string]bool{"sales": true, "pos": true, "payments": true, "customers": true,
		"inventory": true, "catalog": true}
	owner := identity.Actor{Type: identity.ActorUser, ID: 1, TenantID: tenantID, Role: "owner",
		Access: identity.Access{Perms: authz.AllOf(), AllBranches: true, Modules: mods}}
	cashier := identity.Actor{Type: identity.ActorUser, ID: 2, TenantID: tenantID, Role: "cashier",
		Access: identity.Access{
			Perms:       authz.NewSet("pos.use", "pos.session.open", "pos.session.close"),
			AllBranches: true, Modules: mods}}
	seller := identity.Actor{Type: identity.ActorUser, ID: 3, TenantID: tenantID, Role: "sales_rep",
		Access: identity.Access{
			Perms:       authz.NewSet("pos.use", "sales.sale.view", "sales.credit.create"),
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
	return fixture{svc: salesSvc, pay: paySvc, cust: custSvc, inv: invSvc, cat: catSvc,
		conn: conn, tenant: tenantID, branch: bid, branchPub: b.PublicID,
		cashier: cashier, seller: seller, owner: owner}
}

func product(t *testing.T, f fixture, name, price string) catalog.Product {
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

func balance(t *testing.T, f fixture, p catalog.Product) decimal.Decimal {
	t.Helper()
	q, err := f.inv.AvailableQty(context.Background(), f.tenant, f.branch, p.PublicID, "")
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func checkout(t *testing.T, f fixture, actor identity.Actor, in sales.SaleInput, key string) sales.CheckoutResult {
	t.Helper()
	res, err := f.svc.Checkout(context.Background(), actor, in, key)
	if err != nil {
		t.Fatalf("checkout: %v", err)
	}
	return res
}

func boolP(b bool) *bool    { return &b }
func strP(s string) *string { return &s }

// ---- tests ---------------------------------------------------------------------

// A full cash sale: sale+items+stock+payment+allocation+audit+outbox commit
// together; balance drops; the receipt exists.
func TestCheckoutCash(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	p := product(t, f, "Bread", "50")
	receive(t, f, p, "10")

	res := checkout(t, f, f.cashier, sales.SaleInput{
		BranchID: f.branchPub,
		Items:    []sales.ItemInput{{ProductID: p.PublicID, Qty: "2"}},
		Tenders:  []sales.TenderInput{{MethodCode: "cash", Amount: "100"}},
	}, "key-cash-1")

	sale := res.Sale
	if sale.Status != sales.StatusCompleted || sale.Total.String() != "100" {
		t.Fatalf("sale: %+v", sale)
	}
	if sale.SaleNo == "" || len(sale.Items) != 1 {
		t.Fatalf("missing sale_no/items: %+v", sale)
	}
	if got := balance(t, f, p); got.String() != "8" {
		t.Fatalf("balance=%s want 8", got)
	}
	if len(res.Tenders) != 1 || res.Tenders[0].Kind != "cash" {
		t.Fatalf("tenders: %+v", res.Tenders)
	}
	// Payment + allocation exist.
	pays, err := f.pay.TendersForSale(ctx, f.conn, saleID(t, f, sale.PublicID))
	if err != nil || len(pays) != 1 || pays[0].Amount.String() != "100" {
		t.Fatalf("tenders for sale: %v %+v", err, pays)
	}
	// Outbox + audit rows committed.
	var n int
	if err := f.conn.GetContext(ctx, &n,
		`SELECT COUNT(*) FROM outbox_events WHERE kind='sale.completed'`); err != nil || n != 1 {
		t.Fatalf("outbox rows=%d err=%v", n, err)
	}
	if err := f.conn.GetContext(ctx, &n,
		`SELECT COUNT(*) FROM audit_logs WHERE action='sale.completed'`); err != nil || n != 1 {
		t.Fatalf("audit rows=%d err=%v", n, err)
	}
	// Receipt renders.
	rcpt, width, err := f.svc.Receipt(ctx, f.cashier, sale.PublicID)
	if err != nil || width < 24 || len(rcpt.Items) != 1 {
		t.Fatalf("receipt: %v w=%d %+v", err, width, rcpt)
	}
}

// The idempotency key makes a retried checkout return the same sale — no
// double stock decrement, no second payment.
func TestCheckoutIdempotent(t *testing.T) {
	f := setup(t)
	p := product(t, f, "Milk", "60")
	receive(t, f, p, "5")
	in := sales.SaleInput{
		BranchID: f.branchPub,
		Items:    []sales.ItemInput{{ProductID: p.PublicID, Qty: "1"}},
		Tenders:  []sales.TenderInput{{MethodCode: "cash", Amount: "60"}},
	}
	first := checkout(t, f, f.cashier, in, "retry-key")
	second := checkout(t, f, f.cashier, in, "retry-key")
	if first.Sale.PublicID != second.Sale.PublicID || !second.Repeated {
		t.Fatalf("idempotent replay: %s vs %s repeated=%v",
			first.Sale.PublicID, second.Sale.PublicID, second.Repeated)
	}
	if got := balance(t, f, p); got.String() != "4" {
		t.Fatalf("balance=%s want 4 (no double decrement)", got)
	}
}

// Split tender + cash overpay gives change; non-cash overpay is refused.
func TestCheckoutTenderMath(t *testing.T) {
	f := setup(t)
	p := product(t, f, "Sugar", "150")
	receive(t, f, p, "10")

	// 150 = 100 mpesa + 60 cash → 10 change.
	res := checkout(t, f, f.cashier, sales.SaleInput{
		BranchID: f.branchPub,
		Items:    []sales.ItemInput{{ProductID: p.PublicID, Qty: "1"}},
		Tenders: []sales.TenderInput{
			{MethodCode: "mpesa", Amount: "100", Reference: "QHX7"},
			{MethodCode: "cash", Amount: "60"},
		},
	}, "tender-1")
	if res.Change.String() != "10" || res.Sale.AmountPaid.String() != "150" {
		t.Fatalf("change=%s paid=%s", res.Change, res.Sale.AmountPaid)
	}
	// Underpaid fails.
	if _, err := f.svc.Checkout(context.Background(), f.cashier, sales.SaleInput{
		BranchID: f.branchPub,
		Items:    []sales.ItemInput{{ProductID: p.PublicID, Qty: "1"}},
		Tenders:  []sales.TenderInput{{MethodCode: "cash", Amount: "10"}},
	}, "tender-2"); err == nil {
		t.Fatal("underpaid checkout accepted")
	}
	// Non-cash overpay fails.
	if _, err := f.svc.Checkout(context.Background(), f.cashier, sales.SaleInput{
		BranchID: f.branchPub,
		Items:    []sales.ItemInput{{ProductID: p.PublicID, Qty: "1"}},
		Tenders:  []sales.TenderInput{{MethodCode: "mpesa", Amount: "200", Reference: "X"}},
	}, "tender-3"); err == nil {
		t.Fatal("non-cash overpay accepted")
	}
	// M-Pesa without a reference fails (requires_reference seeded method).
	if _, err := f.svc.Checkout(context.Background(), f.cashier, sales.SaleInput{
		BranchID: f.branchPub,
		Items:    []sales.ItemInput{{ProductID: p.PublicID, Qty: "1"}},
		Tenders:  []sales.TenderInput{{MethodCode: "mpesa", Amount: "150"}},
	}, "tender-4"); err == nil {
		t.Fatal("mpesa without reference accepted")
	}
}

// Credit sales need a customer, the credit perm and the limit; outstanding
// accumulates and a collection payment settles it.
func TestCreditSaleAndCollect(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	p := product(t, f, "Flour 2kg", "220")
	receive(t, f, p, "10")

	cust, err := f.cust.Create(ctx, f.owner, customers.Upsert{
		FirstName: "Mama", LastName: "Mboga", Phone: "0722000111",
	})
	if err != nil {
		t.Fatalf("customer: %v", err)
	}
	// No credit limit → denied for a seller without credit.override (ADR 0004).
	if _, err := f.svc.Checkout(ctx, f.seller, sales.SaleInput{
		BranchID: f.branchPub, CustomerID: cust.PublicID, Credit: "100",
		Items:   []sales.ItemInput{{ProductID: p.PublicID, Qty: "1"}},
		Tenders: []sales.TenderInput{{MethodCode: "cash", Amount: "120"}},
	}, "cr-0"); err == nil {
		t.Fatal("credit sale with no limit accepted")
	}
	// Assign a limit via Update (perm-gated field on the customers service).
	if _, err := f.cust.Update(ctx, f.owner, cust.PublicID, customers.Upsert{
		FirstName: "Mama", LastName: "Mboga", Phone: "0722000111",
		CreditLimit: strP("1000"),
	}); err != nil {
		t.Fatalf("set credit limit: %v", err)
	}
	// Cashier lacks sales.credit.create → denied.
	if _, err := f.svc.Checkout(ctx, f.cashier, sales.SaleInput{
		BranchID: f.branchPub, CustomerID: cust.PublicID, Credit: "100",
		Items:   []sales.ItemInput{{ProductID: p.PublicID, Qty: "1"}},
		Tenders: []sales.TenderInput{{MethodCode: "cash", Amount: "120"}},
	}, "cr-1"); err == nil {
		t.Fatal("cashier credit sale accepted")
	}
	// Seller sells 220 with 120 cash + 100 on credit → partially_paid.
	res := checkout(t, f, f.seller, sales.SaleInput{
		BranchID: f.branchPub, CustomerID: cust.PublicID, Credit: "100",
		Items:   []sales.ItemInput{{ProductID: p.PublicID, Qty: "1"}},
		Tenders: []sales.TenderInput{{MethodCode: "cash", Amount: "120"}},
	}, "cr-2")
	if res.Sale.Status != sales.StatusPartiallyPaid || res.Sale.OnCredit.String() != "100" {
		t.Fatalf("credit sale: %+v", res.Sale)
	}
	// Outstanding is 100; a collection pays it off.
	bal, err := f.pay.CustomerOutstanding(ctx, f.conn, f.tenant, custID(t, f, cust.PublicID))
	if err != nil || bal.String() != "100" {
		t.Fatalf("outstanding=%s err=%v", bal, err)
	}
	pay, err := f.pay.Collect(ctx, f.owner, payments.CollectRequest{
		CustomerID: cust.PublicID, MethodCode: "cash", Amount: "100",
		Allocations: []struct {
			SaleID string `json:"sale_id"`
			Amount string `json:"amount"`
		}{{SaleID: res.Sale.PublicID, Amount: "100"}},
	})
	if err != nil {
		t.Fatalf("collect: %v", err)
	}
	if pay.PublicID == "" {
		t.Fatal("collection returned no payment")
	}
	// Sale now completed; outstanding back to zero.
	got, err := f.svc.Get(ctx, f.owner, res.Sale.PublicID)
	if err != nil || got.Status != sales.StatusCompleted {
		t.Fatalf("after collect: %v %+v", err, got)
	}
	bal, _ = f.pay.CustomerOutstanding(ctx, f.conn, f.tenant, custID(t, f, cust.PublicID))
	if !bal.IsZero() {
		t.Fatalf("outstanding=%s want 0", bal)
	}
}

// A serialized unit sells once: the scanned code locks to the sale, can't
// sell twice, and a void returns it to stock.
func TestSerializedSaleAndVoid(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	phone, err := f.cat.Create(ctx, f.tenant, catalog.ProductRequest{
		Name: "Phone Y", SKU: "PHONE-Y", Price: "25000",
		Kind: "standard", TrackingMode: "serialized",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.inv.Receive(ctx, f.owner, f.branchPub, []inventory.LineRequest{
		{ProductID: phone.PublicID, Qty: "2", Serials: []inventory.SerialInput{
			{SerialNo: "S7-SN-1"}, {SerialNo: "S7-SN-2"}}},
	}, ""); err != nil {
		t.Fatalf("receive: %v", err)
	}
	// Sale without serials fails.
	if _, err := f.svc.Checkout(ctx, f.cashier, sales.SaleInput{
		BranchID: f.branchPub,
		Items:    []sales.ItemInput{{ProductID: phone.PublicID, Qty: "1"}},
		Tenders:  []sales.TenderInput{{MethodCode: "cash", Amount: "25000"}},
	}, "sn-0"); err == nil {
		t.Fatal("serialized sale without codes accepted")
	}
	res := checkout(t, f, f.cashier, sales.SaleInput{
		BranchID: f.branchPub,
		Items: []sales.ItemInput{{ProductID: phone.PublicID, Qty: "1",
			Serials: []string{"S7-SN-1"}}},
		Tenders: []sales.TenderInput{{MethodCode: "cash", Amount: "25000"}},
	}, "sn-1")
	if len(res.Sale.Items) != 1 || len(res.Sale.Items[0].SerialCodes) != 1 ||
		res.Sale.Items[0].SerialCodes[0] != "S7-SN-1" {
		t.Fatalf("serial link: %+v", res.Sale.Items)
	}
	// Same unit can't sell twice.
	if _, err := f.svc.Checkout(ctx, f.cashier, sales.SaleInput{
		BranchID: f.branchPub,
		Items: []sales.ItemInput{{ProductID: phone.PublicID, Qty: "1",
			Serials: []string{"S7-SN-1"}}},
		Tenders: []sales.TenderInput{{MethodCode: "cash", Amount: "25000"}},
	}, "sn-2"); err == nil {
		t.Fatal("same unit sold twice")
	}
	// Cashier can't void (no sales.void.create).
	if _, err := f.svc.Void(ctx, f.cashier, res.Sale.PublicID, "mistake"); err == nil {
		t.Fatal("cashier void accepted")
	}
	// Owner voids: sale voids, stock + serial return, payment allocation voids.
	voided, err := f.svc.Void(ctx, f.owner, res.Sale.PublicID, "rang twice")
	if err != nil || voided.Status != sales.StatusVoided {
		t.Fatalf("void: %v %+v", err, voided)
	}
	if got := balance(t, f, phone); got.String() != "2" {
		t.Fatalf("balance=%s want 2 after restock", got)
	}
	sr, err := f.inv.LookupSerial(ctx, f.owner, "S7-SN-1")
	if err != nil || sr.Status != inventory.SerialInStock {
		t.Fatalf("serial after void: %v %+v", err, sr)
	}
	var allocs int
	if err := f.conn.GetContext(ctx, &allocs,
		`SELECT COUNT(*) FROM payment_allocations a JOIN sales s ON s.id=a.sale_id
		 WHERE s.public_id=? AND a.voided_at IS NULL`, res.Sale.PublicID); err != nil || allocs != 0 {
		t.Fatalf("live allocations=%d err=%v", allocs, err)
	}
	// The unit can be sold again after the void.
	res2 := checkout(t, f, f.cashier, sales.SaleInput{
		BranchID: f.branchPub,
		Items: []sales.ItemInput{{ProductID: phone.PublicID, Qty: "1",
			Serials: []string{"S7-SN-1"}}},
		Tenders: []sales.TenderInput{{MethodCode: "cash", Amount: "25000"}},
	}, "sn-3")
	if res2.Sale.Status != sales.StatusCompleted {
		t.Fatalf("resale after void: %+v", res2.Sale)
	}
}

// Draft → hold → resume → complete flows the mutable cart into an
// append-only sale; cancel drops it.
func TestDraftLifecycle(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	p := product(t, f, "Soap", "80")
	receive(t, f, p, "5")

	draft, err := f.svc.CreateDraft(ctx, f.cashier, sales.SaleInput{
		BranchID: f.branchPub,
		Items:    []sales.ItemInput{{ProductID: p.PublicID, Qty: "1"}},
	})
	if err != nil || draft.Status != sales.StatusDraft {
		t.Fatalf("draft: %v %+v", err, draft)
	}
	held, err := f.svc.SetHeld(ctx, f.cashier, draft.PublicID, true)
	if err != nil || held.Status != sales.StatusHeld {
		t.Fatalf("hold: %v %+v", err, held)
	}
	if _, err := f.svc.SetHeld(ctx, f.cashier, draft.PublicID, false); err != nil {
		t.Fatalf("resume: %v", err)
	}
	res := completeDraft(t, f, f.cashier, draft.PublicID, sales.SaleInput{
		BranchID: f.branchPub,
		Items:    []sales.ItemInput{{ProductID: p.PublicID, Qty: "1"}},
		Tenders:  []sales.TenderInput{{MethodCode: "cash", Amount: "80"}},
	}, "draft-1")
	if res.Sale.Status != sales.StatusCompleted {
		t.Fatalf("completed: %+v", res.Sale)
	}
	if got := balance(t, f, p); got.String() != "4" {
		t.Fatalf("balance=%s want 4", got)
	}
	// A cancelled draft can't complete.
	d2, _ := f.svc.CreateDraft(ctx, f.cashier, sales.SaleInput{
		BranchID: f.branchPub, Items: []sales.ItemInput{{ProductID: p.PublicID, Qty: "1"}},
	})
	if err := f.svc.Cancel(ctx, f.cashier, d2.PublicID); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if _, err := f.svc.CompleteDraft(ctx, f.cashier, d2.PublicID, sales.SaleInput{
		BranchID: f.branchPub, Items: []sales.ItemInput{{ProductID: p.PublicID, Qty: "1"}},
		Tenders: []sales.TenderInput{{MethodCode: "cash", Amount: "80"}},
	}, "draft-2"); err == nil {
		t.Fatal("cancelled draft completed")
	}
}

// Discounts above the role cap need sales.discount.apply; price overrides
// need sales.price.override.
func TestDiscountAndOverrideGates(t *testing.T) {
	f := setup(t)
	p := product(t, f, "Oil 1L", "300")
	receive(t, f, p, "5")

	// Cashier has no discount perm — but also no role limit stub (nil = unlimited
	// in tests), so gate on the override perm which the cashier lacks.
	if _, err := f.svc.Checkout(context.Background(), f.cashier, sales.SaleInput{
		BranchID: f.branchPub,
		Items:    []sales.ItemInput{{ProductID: p.PublicID, Qty: "1", UnitPrice: "250"}},
		Tenders:  []sales.TenderInput{{MethodCode: "cash", Amount: "250"}},
	}, "ovr-1"); err == nil {
		t.Fatal("cashier price override accepted")
	}
	res := checkout(t, f, f.owner, sales.SaleInput{
		BranchID: f.branchPub,
		Items:    []sales.ItemInput{{ProductID: p.PublicID, Qty: "1", UnitPrice: "250"}},
		Tenders:  []sales.TenderInput{{MethodCode: "cash", Amount: "250"}},
	}, "ovr-2")
	if res.Sale.Total.String() != "250" || !res.Sale.Items[0].PriceOverridden {
		t.Fatalf("override: %+v", res.Sale)
	}
	// Line discount applies to totals.
	res = checkout(t, f, f.owner, sales.SaleInput{
		BranchID: f.branchPub,
		Items:    []sales.ItemInput{{ProductID: p.PublicID, Qty: "2", DiscountPct: "10"}},
		Tenders:  []sales.TenderInput{{MethodCode: "cash", Amount: "540"}},
	}, "dsc-1")
	if res.Sale.Total.String() != "540" || res.Sale.DiscountTotal.String() != "60" {
		t.Fatalf("discount: %+v", res.Sale)
	}
}

// Quotes create, send, accept and convert into a draft sale once.
func TestQuoteFlow(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	p := product(t, f, "Rice 5kg", "700")
	receive(t, f, p, "5")

	qt, err := f.svc.CreateQuote(ctx, f.owner, sales.QuoteInput{
		BranchID: f.branchPub,
		Items:    []sales.ItemInput{{ProductID: p.PublicID, Qty: "2"}},
	})
	if err != nil || qt.Status != sales.QuoteDraft || qt.QuoteNo == "" {
		t.Fatalf("quote: %v %+v", err, qt)
	}
	for _, st := range []string{sales.QuoteSent, sales.QuoteAccepted} {
		qt, err = f.svc.SetQuoteStatus(ctx, f.owner, qt.PublicID, st)
		if err != nil || qt.Status != st {
			t.Fatalf("status %s: %v %+v", st, err, qt)
		}
	}
	sale, err := f.svc.ConvertQuote(ctx, f.owner, qt.PublicID)
	if err != nil || sale.Status != sales.StatusDraft || len(sale.Items) != 1 {
		t.Fatalf("convert: %v %+v", err, sale)
	}
	if _, err := f.svc.ConvertQuote(ctx, f.owner, qt.PublicID); err == nil {
		t.Fatal("double conversion accepted")
	}
}

// ---- helpers --------------------------------------------------------------

func saleID(t *testing.T, f fixture, pub string) uint64 {
	t.Helper()
	var id uint64
	if err := f.conn.GetContext(context.Background(), &id,
		`SELECT id FROM sales WHERE public_id=?`, pub); err != nil {
		t.Fatal(err)
	}
	return id
}

func custID(t *testing.T, f fixture, pub string) uint64 {
	t.Helper()
	var id uint64
	if err := f.conn.GetContext(context.Background(), &id,
		`SELECT id FROM customers WHERE public_id=?`, pub); err != nil {
		t.Fatal(err)
	}
	return id
}

func completeDraft(t *testing.T, f fixture, actor identity.Actor, pub string,
	in sales.SaleInput, key string) sales.CheckoutResult {
	t.Helper()
	res, err := f.svc.CompleteDraft(context.Background(), actor, pub, in, key)
	if err != nil {
		t.Fatalf("complete draft: %v", err)
	}
	return res
}
