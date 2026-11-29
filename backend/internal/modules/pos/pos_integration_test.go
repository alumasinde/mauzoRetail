package pos_test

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
	"mauzoretail/internal/modules/pos"
	"mauzoretail/internal/modules/sales"
	"mauzoretail/internal/modules/tenants"
	"mauzoretail/internal/modules/terminals"
	"mauzoretail/internal/testutil"
)

type fixture struct {
	pos       *pos.Service
	sales     *sales.Service
	inv       *inventory.Service
	cat       *catalog.Service
	conn      *sqlx.DB
	tenant    uint64
	branch    uint64
	branchPub string
	cashier   identity.Actor
	manager   identity.Actor
}

func setup(t *testing.T) fixture {
	t.Helper()
	conn := testutil.DB(t)
	testutil.Truncate(t, conn,
		"sale_item_serials", "sale_items", "payment_allocations", "payments",
		"sales", "cash_session_movements", "cash_sessions", "outbox_events", "audit_logs",
		"payment_methods", "tenant_counters", "inventory_serials",
		"inventory_balances", "inventory_movements", "locations", "pos_terminals",
		"product_variants", "products", "branches", "tenants")
	ctx := context.Background()
	if _, err := conn.ExecContext(ctx,
		`INSERT INTO tenants (public_id, name, slug, status) VALUES (?, 'Pos Shop', 'pos', 'active')`,
		security.NewPublicID()); err != nil {
		t.Fatal(err)
	}
	var tenantID uint64
	if err := conn.GetContext(ctx, &tenantID, `SELECT id FROM tenants WHERE slug='pos'`); err != nil {
		t.Fatal(err)
	}

	images, err := catalog.NewDiskImageStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	catSvc := catalog.NewService(conn, catalog.NewProductRepo(conn),
		catalog.NewTaxonomyRepo(conn), catalog.NewSupplierRepo(conn), images)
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
	posSvc := pos.NewService(conn, pos.NewRepo(conn), termSvc, branchSvc,
		catSvc, salesSvc, paySvc, nil)
	salesSvc.SetSessions(posSvc)

	mods := map[string]bool{"pos": true, "sales": true, "payments": true, "inventory": true}
	cashier := identity.Actor{Type: identity.ActorUser, ID: 2, TenantID: tenantID, Role: "cashier",
		Access: identity.Access{
			Perms:       authz.NewSet("pos.use", "pos.session.open", "pos.session.close"),
			AllBranches: true, Modules: mods}}
	manager := identity.Actor{Type: identity.ActorUser, ID: 9, TenantID: tenantID, Role: "manager",
		Access: identity.Access{
			Perms:       authz.NewSet("pos.use", "pos.session.review", "sales.void.create"),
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
	return fixture{pos: posSvc, sales: salesSvc, inv: invSvc, cat: catSvc,
		conn: conn, tenant: tenantID, branch: bid, branchPub: b.PublicID,
		cashier: cashier, manager: manager}
}

// Terminal → open session → sale bound to the session → movements → blind
// count close → review. Expected cash is float + cash tenders + ins − outs.
func TestSessionLifecycle(t *testing.T) {
	f := setup(t)
	ctx := context.Background()

	term, err := f.pos.RegisterTerminal(ctx, f.cashier, f.branchPub,
		"web-till-aaaaaaaa", "Front till")
	if err != nil || term.PublicID == "" {
		t.Fatalf("register: %v %+v", err, term)
	}
	// Same device key registers idempotently.
	again, err := f.pos.RegisterTerminal(ctx, f.cashier, f.branchPub,
		"web-till-aaaaaaaa", "Front till")
	if err != nil || again.PublicID != term.PublicID {
		t.Fatalf("re-register: %v %+v", err, again)
	}

	sess, err := f.pos.Open(ctx, f.cashier, term.PublicID, "5000")
	if err != nil || sess.Status != pos.SessionOpen {
		t.Fatalf("open: %v %+v", err, sess)
	}
	// One open session per terminal.
	if _, err := f.pos.Open(ctx, f.cashier, term.PublicID, "100"); err == nil {
		t.Fatal("second session on the same terminal accepted")
	}
	// Current resolves the open session.
	cur, err := f.pos.Current(ctx, f.cashier, term.PublicID)
	if err != nil || cur.PublicID != sess.PublicID {
		t.Fatalf("current: %v %+v", err, cur)
	}

	// A 300 sale: 200 cash + 100 mpesa, bound to the session.
	p, err := f.cat.Create(ctx, f.tenant, catalog.ProductRequest{
		Name: "Mandazi", SKU: "MDZ", Price: "150"})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.inv.Receive(ctx, f.cashier, f.branchPub,
		[]inventory.LineRequest{{ProductID: p.PublicID, Qty: "10"}}, ""); err != nil {
		t.Fatalf("receive: %v", err)
	}
	res, err := f.pos.Checkout(ctx, f.cashier, sales.SaleInput{
		BranchID:  f.branchPub,
		SessionID: sess.PublicID,
		Items:     []sales.ItemInput{{ProductID: p.PublicID, Qty: "2"}},
		Tenders: []sales.TenderInput{
			{MethodCode: "cash", Amount: "200"},
			{MethodCode: "mpesa", Amount: "100", Reference: "QK99"},
		},
	}, "pos-1")
	if err != nil || res.Sale.Status != sales.StatusCompleted {
		t.Fatalf("checkout: %v %+v", err, res.Sale)
	}

	// Cash movements: +500 pay-in, −200 drop to safe.
	if _, err := f.pos.AddMovement(ctx, f.cashier, sess.PublicID,
		pos.MovePayIn, "500", "banking start"); err != nil {
		t.Fatalf("pay_in: %v", err)
	}
	if _, err := f.pos.AddMovement(ctx, f.cashier, sess.PublicID,
		pos.MovePayOut, "200", "safe drop"); err != nil {
		t.Fatalf("pay_out: %v", err)
	}
	// Bad kinds rejected.
	if _, err := f.pos.AddMovement(ctx, f.cashier, sess.PublicID,
		"magic", "10", "nope"); err == nil {
		t.Fatal("bad movement kind accepted")
	}

	// Expected cash = 5000 float + 200 cash + 500 in − 200 out = 5500.
	totals, ins, outs, err := f.pos.Totals(ctx, f.cashier, sess.PublicID)
	if err != nil {
		t.Fatalf("totals: %v", err)
	}
	if !totals.Cash.Equal(decimal.RequireFromString("200")) ||
		!totals.Mpesa.Equal(decimal.RequireFromString("100")) ||
		!ins.Equal(decimal.RequireFromString("500")) ||
		!outs.Equal(decimal.RequireFromString("200")) {
		t.Fatalf("totals=%+v ins=%s outs=%s", totals, ins, outs)
	}

	// Blind count: cashier reports 5400 → variance −100.
	closed, err := f.pos.Close(ctx, f.cashier, sess.PublicID, "5400")
	if err != nil || closed.Status != pos.SessionClosed {
		t.Fatalf("close: %v %+v", err, closed)
	}
	if closed.ExpectedCash == nil || closed.ExpectedCash.String() != "5500" ||
		closed.Variance == nil || closed.Variance.String() != "-100" {
		t.Fatalf("expected=%v variance=%v", closed.ExpectedCash, closed.Variance)
	}
	// Closed sessions reject moves and re-close.
	if _, err := f.pos.AddMovement(ctx, f.cashier, sess.PublicID,
		pos.MovePayIn, "10", "late"); err == nil {
		t.Fatal("movement on closed session accepted")
	}
	if _, err := f.pos.Close(ctx, f.cashier, sess.PublicID, "5400"); err == nil {
		t.Fatal("double close accepted")
	}
	// Manager reviews; cashier lacks pos.session.review.
	if _, err := f.pos.Review(ctx, f.cashier, sess.PublicID, "noted"); err == nil {
		t.Fatal("cashier reviewed a session")
	}
	rev, err := f.pos.Review(ctx, f.manager, sess.PublicID, "short by 100, coaching")
	if err != nil || rev.Status != pos.SessionReviewed {
		t.Fatalf("review: %v %+v", err, rev)
	}
	// Terminal free for the next shift.
	if _, err := f.pos.Open(ctx, f.cashier, term.PublicID, "5000"); err != nil {
		t.Fatalf("reopen after close: %v", err)
	}
}
