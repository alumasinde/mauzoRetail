package purchasing_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jmoiron/sqlx"

	"mauzoretail/internal/core/authz"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
	"mauzoretail/internal/core/security"
	coresettings "mauzoretail/internal/core/settings"
	"mauzoretail/internal/modules/branches"
	"mauzoretail/internal/modules/catalog"
	"mauzoretail/internal/modules/inventory"
	"mauzoretail/internal/modules/locations"
	"mauzoretail/internal/modules/purchasing"
	"mauzoretail/internal/testutil"
)

type fixture struct {
	svc       *purchasing.Service
	inv       *inventory.Service
	sups      *catalog.SupplierService
	cat       *catalog.Service
	conn      *sqlx.DB
	tenant    uint64
	branch    uint64
	branchPub string
	creator   identity.Actor
	approver  identity.Actor
}

func setup(t *testing.T) fixture {
	t.Helper()
	conn := testutil.DB(t)
	testutil.Truncate(t, conn,
		"supplier_return_items", "supplier_returns",
		"supplier_credit_allocations", "supplier_credit_notes",
		"supplier_payment_allocations", "supplier_payments",
		"supplier_invoice_items", "supplier_invoices",
		"goods_receipt_items", "goods_receipts",
		"purchase_order_items", "purchase_orders",
		"purchase_requisition_items", "purchase_requisitions",
		"supplier_contacts", "product_suppliers", "suppliers",
		"inventory_balances", "inventory_movements", "locations",
		"product_variants", "products", "branches", "tenants")
	ctx := context.Background()
	if _, err := conn.ExecContext(ctx,
		`INSERT INTO tenants (public_id, name, slug, status) VALUES (?, 'Pur Shop', 'pur', 'active')`,
		security.NewPublicID()); err != nil {
		t.Fatal(err)
	}
	var tenantID uint64
	if err := conn.GetContext(ctx, &tenantID, `SELECT id FROM tenants WHERE slug='pur'`); err != nil {
		t.Fatal(err)
	}

	images, err := catalog.NewDiskImageStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	supRepo := catalog.NewSupplierRepo(conn)
	catSvc := catalog.NewService(conn, catalog.NewProductRepo(conn), catalog.NewTaxonomyRepo(conn), supRepo, images)
	supSvc := catalog.NewSupplierService(supRepo)
	branchSvc := branches.NewService(conn, branches.NewRepo(conn))
	settings := coresettings.NewStore(conn)
	invSvc := inventory.NewService(conn, inventory.NewRepo(conn),
		inventory.NewDocsRepo(conn), catSvc, branchSvc, settings)
	svc := purchasing.NewService(conn, purchasing.NewRepo(conn),
		purchasing.NewFinRepo(conn), catSvc, supSvc, branchSvc, invSvc)

	access := identity.Access{Perms: authz.AllOf(), AllBranches: true}
	creator := identity.Actor{Type: identity.ActorUser, ID: 1, TenantID: tenantID, Role: "owner", Access: access}
	approver := identity.Actor{Type: identity.ActorUser, ID: 2, TenantID: tenantID, Role: "owner", Access: access}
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
	return fixture{svc: svc, inv: invSvc, sups: supSvc, cat: catSvc, conn: conn,
		tenant: tenantID, branch: bid, branchPub: b.PublicID, creator: creator, approver: approver}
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

func supplier(t *testing.T, f fixture, name string) catalog.Supplier {
	t.Helper()
	s, err := f.sups.CreateSupplier(context.Background(), f.tenant, catalog.SupplierUpsert{Name: name})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func approvedPO(t *testing.T, f fixture, sup catalog.Supplier, p catalog.Product, qty, cost string) purchasing.PurchaseOrder {
	t.Helper()
	ctx := context.Background()
	po, err := f.svc.CreatePO(ctx, f.creator, purchasing.PORequest{
		BranchID: f.branchPub, SupplierID: sup.PublicID,
		Items: []purchasing.POItemRequest{{ProductID: p.PublicID, Qty: qty, UnitCost: cost}},
	})
	if err != nil {
		t.Fatalf("CreatePO: %v", err)
	}
	po, err = f.svc.ApprovePO(ctx, f.approver, po.PublicID)
	if err != nil {
		t.Fatalf("ApprovePO: %v", err)
	}
	return po
}

func TestSupplierTermsAndContacts(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	sup, err := f.sups.CreateSupplier(ctx, f.tenant, catalog.SupplierUpsert{
		Name: "Unga Ltd", Phone: "0712345678", Email: "sales@unga.co.ke",
		TaxPIN: "p051234567a", PaymentTerms: "Net 30", CreditLimit: strP("50000"),
	})
	if err != nil {
		t.Fatalf("CreateSupplier: %v", err)
	}
	if sup.TaxPIN == nil || *sup.TaxPIN != "P051234567A" {
		t.Fatalf("tax pin not normalised: %+v", sup.TaxPIN)
	}
	if _, err := f.sups.CreateSupplier(ctx, f.tenant, catalog.SupplierUpsert{
		Name: "Bad PIN", TaxPIN: "123",
	}); err == nil {
		t.Fatal("expected validation error for bad KRA PIN")
	}
	c, err := f.sups.AddContact(ctx, f.tenant, sup.PublicID, catalog.ContactUpsert{
		FirstName: "jane", LastName: "wanjiku", Phone: "0722000111", Role: "sales rep", IsPrimary: true,
	})
	if err != nil {
		t.Fatalf("AddContact: %v", err)
	}
	if c.FirstName != "Jane" || c.LastName != "Wanjiku" || c.Phone == nil || *c.Phone != "+254722000111" {
		t.Fatalf("contact not normalised: %+v", c)
	}
	got, err := f.sups.GetSupplier(ctx, f.tenant, sup.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Contacts) != 1 || !got.Contacts[0].IsPrimary {
		t.Fatalf("contacts: %+v", got.Contacts)
	}
}

func TestProcureToPay(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	sup := supplier(t, f, "Bidco")
	p := product(t, f, "Oil 5L", "900")

	po := approvedPO(t, f, sup, p, "10", "700")
	if po.Status != purchasing.POApproved || len(po.Items) != 1 {
		t.Fatalf("po: %+v", po)
	}

	// Receiving more than ordered must be rejected.
	if _, err := f.svc.CreateReceipt(ctx, f.creator, purchasing.ReceiptRequest{
		POID:  po.PublicID,
		Items: []purchasing.ReceiptItemRequest{{POItemID: po.Items[0].PublicID, Qty: "12"}},
	}); !errors.Is(err, purchasing.ErrOverReceive) {
		t.Fatalf("expected ErrOverReceive, got %v", err)
	}

	// Partial receipt: 6 accepted, 1 rejected — stock gains only the 6.
	grn, err := f.svc.CreateReceipt(ctx, f.creator, purchasing.ReceiptRequest{
		POID: po.PublicID, DeliveryNote: "DN-1",
		Items: []purchasing.ReceiptItemRequest{{
			POItemID: po.Items[0].PublicID, Qty: "6",
			QtyRejected: "1", RejectionReason: "damaged",
		}},
	})
	if err != nil {
		t.Fatalf("CreateReceipt: %v", err)
	}
	if grn.Items[0].Qty.String() != "6" || grn.Items[0].QtyRejected.String() != "1" {
		t.Fatalf("grn items: %+v", grn.Items)
	}
	bal, _, err := f.inv.Balances(ctx, f.creator, inventory.BalanceFilter{BranchID: f.branch}, page())
	if err != nil {
		t.Fatal(err)
	}
	if len(bal) != 1 || bal[0].Qty.String() != "6" || bal[0].AvgCost.String() != "700" {
		t.Fatalf("balances: %+v", bal)
	}
	movs, _, err := f.inv.Movements(ctx, f.creator, inventory.MovementFilter{BranchID: f.branch}, page())
	if err != nil {
		t.Fatal(err)
	}
	if len(movs) != 1 || movs[0].Kind != inventory.MoveReceive {
		t.Fatalf("movements: %+v", movs)
	}

	// Order shows partial; second receipt of the remaining 4 completes it.
	poAfter, err := f.svc.GetPO(ctx, f.creator, po.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if poAfter.Status != purchasing.POPartial || poAfter.Items[0].QtyReceived.String() != "6" {
		t.Fatalf("po after grn: %+v", poAfter.Items)
	}
	if _, err := f.svc.CreateReceipt(ctx, f.creator, purchasing.ReceiptRequest{
		POID:  po.PublicID,
		Items: []purchasing.ReceiptItemRequest{{POItemID: po.Items[0].PublicID, Qty: "4"}},
	}); err != nil {
		t.Fatalf("second receipt: %v", err)
	}
	poAfter, _ = f.svc.GetPO(ctx, f.creator, po.PublicID)
	if poAfter.Status != purchasing.POReceived {
		t.Fatalf("po status: %v", poAfter.Status)
	}

	// Invoice → partial payment → fully paid.
	inv, err := f.svc.CreateInvoice(ctx, f.creator, purchasing.InvoiceRequest{
		SupplierID: sup.PublicID, InvoiceNo: "INV-77", POID: po.PublicID,
		InvoiceDate: "2026-11-29", Total: "7000",
	})
	if err != nil {
		t.Fatalf("CreateInvoice: %v", err)
	}
	if inv.Status != purchasing.StatusOpen || inv.Balance().String() != "7000" {
		t.Fatalf("invoice: %+v", inv)
	}
	// Same supplier invoice number must dedupe.
	if _, err := f.svc.CreateInvoice(ctx, f.creator, purchasing.InvoiceRequest{
		SupplierID: sup.PublicID, InvoiceNo: "INV-77", InvoiceDate: "2026-11-29", Total: "7000",
	}); err == nil {
		t.Fatal("expected duplicate_invoice error")
	}
	pay, err := f.svc.CreatePayment(ctx, f.creator, purchasing.PaymentRequest{
		SupplierID: sup.PublicID, Method: "mpesa", Amount: "4000", Reference: "QA123",
		Allocations: []purchasing.AllocationRequest{{InvoiceID: inv.PublicID, Amount: "4000"}},
	})
	if err != nil {
		t.Fatalf("CreatePayment: %v", err)
	}
	if len(pay.Allocations) != 1 {
		t.Fatalf("allocations: %+v", pay.Allocations)
	}
	inv, _ = f.svc.GetInvoice(ctx, f.creator, inv.PublicID)
	if inv.Status != "part_paid" || inv.AmountPaid.String() != "4000" {
		t.Fatalf("invoice after pay: %+v", inv)
	}
	// Over-allocation must fail.
	if _, err := f.svc.CreatePayment(ctx, f.creator, purchasing.PaymentRequest{
		SupplierID: sup.PublicID, Method: "cash", Amount: "5000",
		Allocations: []purchasing.AllocationRequest{{InvoiceID: inv.PublicID, Amount: "5000"}},
	}); !errors.Is(err, purchasing.ErrBadAmount) {
		t.Fatalf("expected ErrBadAmount, got %v", err)
	}
	if _, err := f.svc.CreatePayment(ctx, f.creator, purchasing.PaymentRequest{
		SupplierID: sup.PublicID, Method: "bank", Amount: "3000",
		Allocations: []purchasing.AllocationRequest{{InvoiceID: inv.PublicID, Amount: "3000"}},
	}); err != nil {
		t.Fatalf("second payment: %v", err)
	}
	inv, _ = f.svc.GetInvoice(ctx, f.creator, inv.PublicID)
	if inv.Status != "paid" || inv.Balance().String() != "0" {
		t.Fatalf("paid invoice: %+v", inv)
	}
	// Payables: nothing left owing.
	payables, err := f.svc.Payables(ctx, f.creator)
	if err != nil {
		t.Fatal(err)
	}
	if len(payables) != 1 || payables[0].Balance.String() != "0" {
		t.Fatalf("payables: %+v", payables)
	}
}

func TestSelfApproveBlocked(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	sup := supplier(t, f, "Sameer")
	p := product(t, f, "Sugar 1kg", "180")
	po, err := f.svc.CreatePO(ctx, f.creator, purchasing.PORequest{
		BranchID: f.branchPub, SupplierID: sup.PublicID,
		Items: []purchasing.POItemRequest{{ProductID: p.PublicID, Qty: "5", UnitCost: "150"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.ApprovePO(ctx, f.creator, po.PublicID); !errors.Is(err, purchasing.ErrSelfApprove) {
		t.Fatalf("expected ErrSelfApprove, got %v", err)
	}
}

func TestSupplierReturnMintsCredit(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	sup := supplier(t, f, "Brookside")
	p := product(t, f, "Milk 500ml", "60")
	po := approvedPO(t, f, sup, p, "10", "50")
	if _, err := f.svc.CreateReceipt(ctx, f.creator, purchasing.ReceiptRequest{
		POID:  po.PublicID,
		Items: []purchasing.ReceiptItemRequest{{POItemID: po.Items[0].PublicID, Qty: "10"}},
	}); err != nil {
		t.Fatalf("receipt: %v", err)
	}
	ret, err := f.svc.CreateReturn(ctx, f.creator, purchasing.ReturnRequest{
		BranchID: f.branchPub, SupplierID: sup.PublicID, Reason: "expired",
		Items: []purchasing.ReturnItemRequest{{ProductID: p.PublicID, Qty: "3", UnitCost: "50"}},
	})
	if err != nil {
		t.Fatalf("CreateReturn: %v", err)
	}
	if ret.CreditNoteID == nil || ret.Total.String() != "150" {
		t.Fatalf("return: %+v", ret)
	}
	bal, _, err := f.inv.Balances(ctx, f.creator, inventory.BalanceFilter{BranchID: f.branch}, page())
	if err != nil {
		t.Fatal(err)
	}
	if len(bal) != 1 || bal[0].Qty.String() != "7" {
		t.Fatalf("balance after return: %+v", bal)
	}
	// The minted credit note applies to a new invoice.
	inv, err := f.svc.CreateInvoice(ctx, f.creator, purchasing.InvoiceRequest{
		SupplierID: sup.PublicID, InvoiceNo: "CR-1", InvoiceDate: "2026-11-29", Total: "500",
	})
	if err != nil {
		t.Fatal(err)
	}
	cn, _, err := f.svc.GetCreditNote(ctx, f.creator, ret.CreditNotePublicID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.ApplyCredit(ctx, f.creator, cn.PublicID, purchasing.ApplyCreditRequest{
		Allocations: []purchasing.AllocationRequest{{InvoiceID: inv.PublicID, Amount: "150"}},
	}); err != nil {
		t.Fatalf("ApplyCredit: %v", err)
	}
	inv, _ = f.svc.GetInvoice(ctx, f.creator, inv.PublicID)
	if inv.AmountPaid.String() != "150" || inv.Status != "part_paid" {
		t.Fatalf("invoice after credit: %+v", inv)
	}
}

func TestVoidPaymentResettlesInvoice(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	sup := supplier(t, f, "Kapa")
	inv, err := f.svc.CreateInvoice(ctx, f.creator, purchasing.InvoiceRequest{
		SupplierID: sup.PublicID, InvoiceNo: "V-1", InvoiceDate: "2026-11-29", Total: "1000",
	})
	if err != nil {
		t.Fatal(err)
	}
	pay, err := f.svc.CreatePayment(ctx, f.creator, purchasing.PaymentRequest{
		SupplierID: sup.PublicID, Method: "cash", Amount: "1000",
		Allocations: []purchasing.AllocationRequest{{InvoiceID: inv.PublicID, Amount: "1000"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	pay, err = f.svc.VoidPayment(ctx, f.creator, pay.PublicID)
	if err != nil {
		t.Fatalf("VoidPayment: %v", err)
	}
	if pay.Status != purchasing.StatusVoided {
		t.Fatalf("payment status: %v", pay.Status)
	}
	inv, _ = f.svc.GetInvoice(ctx, f.creator, inv.PublicID)
	if inv.AmountPaid.String() != "0" || inv.Status != purchasing.StatusOpen {
		t.Fatalf("invoice after void: %+v", inv)
	}
}

func boolP(b bool) *bool    { return &b }
func strP(s string) *string { return &s }
func page() httpx.Page      { return httpx.Page{Page: 1, PerPage: 50} }
