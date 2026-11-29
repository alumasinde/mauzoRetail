package authz

import "github.com/shopspring/decimal"

// RoleTemplate is a default tenant role. Every tenant gets one role per
// template. A system role follows its template (re-expanded at boot, so
// permissions added by later phases flow in) until the tenant edits it; after
// that the tenant's choice wins (docs/permissions.md §2).
type RoleTemplate struct {
	Code        string
	Name        string
	Description string
	// Locked roles (owner) cannot be edited, deleted or emptied and implicitly
	// hold every tenant permission.
	Locked bool
	// AllBranches is the default branch access for users created in this role.
	AllBranches bool
	// Grants are Expand patterns resolved against the registered permissions;
	// codes registered by later phases flow in automatically.
	Grants []string
	// Limits (nil = unlimited) enforced by sales/POS.
	MaxDiscountPercent *decimal.Decimal
	MaxRefundAmount    *decimal.Decimal
	MaxCashOutAmount   *decimal.Decimal
}

// Role template codes (docs/permissions.md §2).
const (
	RoleOwner             = "owner"
	RoleAdmin             = "admin"
	RoleBranchManager     = "branch_manager"
	RoleSupervisor        = "supervisor"
	RoleCashier           = "cashier"
	RoleStorekeeper       = "storekeeper"
	RolePurchasingOfficer = "purchasing_officer"
	RoleAccountant        = "accountant"
	RoleAuditor           = "auditor"
)

func dec(s string) *decimal.Decimal {
	d := decimal.RequireFromString(s)
	return &d
}

// posBasics are what every till operator needs, on either POS surface.
var posBasics = []string{
	"pos.use", "pos.session.open", "pos.session.close",
	"catalog.product.view", "inventory.stock.view",
	"customers.customer.view", "customers.customer.manage",
	"payments.payment.view", "payments.payment.collect",
}

// RoleTemplates is the default role set (docs/permissions.md §2).
var RoleTemplates = []RoleTemplate{
	{
		Code: RoleOwner, Name: "Owner", Locked: true, AllBranches: true,
		Description: "Full control of the business, including billing, roles and the SSO break-glass account.",
		Grants:      []string{"*"},
	},
	{
		Code: RoleAdmin, Name: "Administrator", AllBranches: true,
		Description: "Manages settings, staff, roles and every module — except owner-only credit and finance approvals.",
		Grants: []string{
			"dashboard.*", "settings.*", "registry.*", "branches.*", "locations.*",
			"users.*", "roles.*", "terminals.*", "catalog.*", "pricing.*", "inventory.*",
			"suppliers.*", "purchasing.*", "pos.*", "sales.*", "returns.*", "payments.*",
			"customers.customer.*", "customers.group.*",
			"finance.account.view", "finance.expense.create",
			"reports.*", "mpesa.*", "etims.*", "sync.*", "audit.log.view",
			"approvals.*", "sso.*", "integrations.*", "accountingexport.*",
			"privacy.*", "electronics.*",
		},
	},
	{
		Code: RoleBranchManager, Name: "Branch manager", AllBranches: false,
		Description:        "Runs day-to-day operations for their assigned branches.",
		MaxDiscountPercent: dec("50"),
		Grants: append([]string{
			"dashboard.branch.view", "users.user.view",
			"terminals.terminal.view", "terminals.terminal.manage",
			"pricing.branch_override.manage",
			"inventory.*", "purchasing.po.create", "purchasing.grn.create",
			"suppliers.supplier.view",
			"sales.sale.view", "sales.discount.apply", "sales.price.override",
			"sales.void.create", "sales.credit.create", "sales.quote.manage",
			"returns.return.create", "returns.refund.approve",
			"pos.session.review",
			"payments.payment.void",
			"finance.expense.create",
			"reports.*", "mpesa.reconcile.manage", "etims.queue.manage",
			"sync.conflict.resolve",
		}, posBasics...),
	},
	{
		Code: RoleSupervisor, Name: "Supervisor", AllBranches: false,
		Description:        "Oversees tills and authorises sensitive actions.",
		MaxDiscountPercent: dec("20"),
		MaxRefundAmount:    dec("5000"),
		MaxCashOutAmount:   dec("5000"),
		Grants: append([]string{
			"dashboard.branch.view",
			"pos.session.review", "pos.drawer.open_no_sale",
			"sales.sale.view", "sales.discount.apply", "sales.price.override",
			"sales.void.create", "sales.credit.create",
			"payments.payment.void",
			"returns.return.create",
			"reports.sales.view",
		}, posBasics...),
	},
	{
		Code: RoleCashier, Name: "Cashier", AllBranches: false,
		Description:        "Rings up sales at the till; lands on /pos and never sees the back-office.",
		MaxDiscountPercent: dec("5"),
		Grants:             posBasics,
	},
	{
		Code: RoleStorekeeper, Name: "Storekeeper", AllBranches: false,
		Description: "Receives and moves stock at their branch.",
		Grants: []string{
			"dashboard.branch.view", "catalog.product.view",
			"inventory.stock.view", "inventory.adjust.create",
			"inventory.transfer.create", "inventory.transfer.dispatch", "inventory.transfer.receive",
			"inventory.count.manage",
			"purchasing.grn.create", "suppliers.supplier.view",
			"reports.inventory.view",
		},
	},
	{
		Code: RolePurchasingOfficer, Name: "Purchasing officer", AllBranches: false,
		Description: "Suppliers, purchase orders and goods receipts.",
		Grants: []string{
			"dashboard.branch.view", "catalog.product.view", "inventory.stock.view",
			"suppliers.*",
			"purchasing.po.create", "purchasing.grn.create", "purchasing.invoice.manage",
			"reports.purchasing.view",
		},
	},
	{
		Code: RoleAccountant, Name: "Accountant", AllBranches: true,
		Description: "Finance: accounts, expenses, receivables/payables, credit limits and reconciliation.",
		Grants: []string{
			"dashboard.owner.view", "finance.*", "customers.*", "payments.*",
			"customers.credit.approve",
			"sales.sale.view", "purchasing.payment.create", "pos.session.review",
			"mpesa.reconcile.manage", "etims.queue.manage",
			"reports.*", "reports.export.run",
		},
	},
	{
		Code: RoleAuditor, Name: "Auditor", AllBranches: true,
		Description: "Read-only oversight across the tenant, including audit export.",
		Grants:      []string{"*.view", "reports.*", "audit.log.view", "audit.log.export"},
	},
}

// Template returns the template for code.
func Template(code string) (RoleTemplate, bool) {
	for _, t := range RoleTemplates {
		if t.Code == code {
			return t, true
		}
	}
	return RoleTemplate{}, false
}
