package modules

// The catalogue. Deps mirror guide.md §8; nav mirrors the web sidebar; nav
// permissions match permissions.md. Entries may point at pages the frontend
// has not shipped — they render "Soon" until built (guide.md §4).
func init() {
	register(
		// ── Core (always on) ────────────────────────────────────────
		Module{Code: "system", Name: "System", Group: GroupCore, Core: true},
		Module{Code: "tenants", Name: "Tenancy", Group: GroupCore, Core: true},
		Module{Code: "auth", Name: "Authentication", Group: GroupCore, Core: true},
		Module{Code: "registry", Name: "Module registry", Group: GroupCore, Core: true},
		Module{Code: "subscriptions", Name: "Subscriptions", Group: GroupCore, Core: true},
		Module{Code: "businesstypes", Name: "Business profiles", Group: GroupCore, Core: true},
		Module{Code: "onboarding", Name: "Onboarding", Group: GroupCore, Core: true},
		Module{Code: "audit", Name: "Audit log", Group: GroupCore, Core: true,
			Nav: []NavItem{{Key: "audit", Label: "Audit log", Path: "/audit", Icon: "shield", Section: SectionTeam, Permission: "audit.log.view", Order: 30}}},
		Module{Code: "dashboard", Name: "Dashboard", Group: GroupCore, Core: true,
			Nav:         []NavItem{{Key: "dashboard", Label: "Dashboard", Path: "/", Icon: "home", Section: SectionTop, Order: 0}},
			Description: "Overview tiles and today summary"},
		Module{Code: "users", Name: "Staff", Group: GroupCore, Core: true,
			Nav: []NavItem{{Key: "employees", Label: "Staff", Path: "/employees", Icon: "users", Section: SectionTeam, Permission: "users.user.view", Order: 10}}},
		Module{Code: "roles", Name: "Roles & permissions", Group: GroupCore, Core: true,
			Nav: []NavItem{{Key: "roles", Label: "Roles & permissions", Path: "/roles", Icon: "key", Section: SectionTeam, Permission: "roles.role.view", Order: 20}}},
		Module{Code: "branches", Name: "Branches", Group: GroupCore, Core: true,
			Nav: []NavItem{{Key: "branches", Label: "Organisation", Path: "/branches", Icon: "building", Section: SectionTeam, Permission: "branches.branch.view", Order: 40}}},

		// ── Operations ──────────────────────────────────────────────
		Module{Code: "settings", Name: "Settings", Group: GroupCore, Core: true,
			Nav: []NavItem{{Key: "settings", Label: "Settings", Path: "/settings", Icon: "gear", Section: SectionConfig, Permission: "settings.business.view", Order: 10}}},
		Module{Code: "locations", Name: "Stock locations", Group: GroupOperations, Depends: []string{"branches"}},
		Module{Code: "terminals", Name: "POS terminals", Group: GroupOperations, Depends: []string{"branches"},
			Nav: []NavItem{{Key: "terminals", Label: "Terminals", Path: "/terminals", Icon: "monitor", Section: SectionTeam, Permission: "terminals.terminal.view", Order: 50}}},
		Module{Code: "catalog", Name: "Catalogue", Group: GroupOperations, Depends: []string{"branches"},
			Nav: []NavItem{{Key: "catalog", Label: "Catalogue", Path: "/catalog", Icon: "box", Section: SectionInventory, Permission: "catalog.product.view", Order: 10}}},
		Module{Code: "pricing", Name: "Pricing & price lists", Group: GroupOperations, Depends: []string{"catalog"}},
		Module{Code: "inventory", Name: "Inventory", Group: GroupOperations, Depends: []string{"catalog", "locations"},
			Nav: []NavItem{{Key: "inventory", Label: "Inventory", Path: "/inventory", Icon: "stack", Section: SectionInventory, Permission: "inventory.stock.view", Order: 20}}},
		Module{Code: "purchasing", Name: "Purchasing", Group: GroupOperations, Depends: []string{"inventory", "suppliers"},
			Nav: []NavItem{{Key: "purchasing", Label: "Purchasing", Path: "/purchasing", Icon: "cart-in", Section: SectionPurchasing, Permission: "purchasing.po.view", Order: 10}}},
		Module{Code: "suppliers", Name: "Suppliers", Group: GroupOperations, Depends: []string{"catalog"},
			Nav: []NavItem{{Key: "suppliers", Label: "Suppliers", Path: "/suppliers", Icon: "truck", Section: SectionPurchasing, Permission: "suppliers.supplier.view", Order: 20}}},
		Module{Code: "sales", Name: "Sales", Group: GroupOperations, Depends: []string{"catalog", "inventory"},
			Nav: []NavItem{{Key: "sales", Label: "Sales", Path: "/sales", Icon: "receipt", Section: SectionSales, Permission: "sales.sale.view", Order: 10}}},
		Module{Code: "pos", Name: "Point of sale", Group: GroupOperations, Depends: []string{"sales", "payments", "terminals"},
			Nav:     []NavItem{{Key: "pos", Label: "POS", Path: "/pos", Icon: "till", Section: SectionTop, Permission: "pos.use", Order: 10}},
			Widgets: []Widget{{Key: "pos_today", Title: "Today at the till", Size: WidgetKPI, Permission: "pos.use", Order: 10}}},
		Module{Code: "payments", Name: "Payments", Group: GroupOperations,
			Nav: []NavItem{{Key: "payments", Label: "Payments", Path: "/payments", Icon: "card", Section: SectionPayments, Permission: "payments.payment.view", Order: 10}}},
		Module{Code: "customers", Name: "Customers", Group: GroupGrowth,
			Nav: []NavItem{{Key: "customers", Label: "Customers", Path: "/customers", Icon: "people", Section: SectionSales, Permission: "customers.customer.view", Order: 20}}},
		Module{Code: "returns", Name: "Returns & refunds", Group: GroupOperations, Depends: []string{"sales"},
			Nav: []NavItem{{Key: "returns", Label: "Returns", Path: "/returns", Icon: "return", Section: SectionSales, Permission: "returns.return.view", Order: 30}}},
		Module{Code: "reports", Name: "Reports", Group: GroupGrowth,
			Nav: []NavItem{{Key: "reports", Label: "Reports", Path: "/reports", Icon: "chart", Section: SectionReports, Permission: "reports.report.view", Order: 10}}},
		Module{Code: "notifications", Name: "Notifications", Group: GroupGrowth},
		Module{Code: "mpesa", Name: "M-Pesa", Group: GroupFinance, Depends: []string{"payments"},
			Nav: []NavItem{{Key: "mpesa", Label: "M-Pesa", Path: "/mpesa", Icon: "phone", Section: SectionPayments, Permission: "mpesa.txn.view", Order: 20}}},
		Module{Code: "etims", Name: "eTIMS invoicing", Group: GroupFinance, Depends: []string{"sales"}},
		Module{Code: "sync", Name: "POS offline sync", Group: GroupOperations, Depends: []string{"pos", "terminals"}},
		Module{Code: "finance", Name: "Finance", Group: GroupFinance, Depends: []string{"payments", "sales", "purchasing"},
			Nav: []NavItem{{Key: "finance", Label: "Finance", Path: "/finance", Icon: "bank", Section: SectionPayments, Permission: "finance.account.view", Order: 30}}},

		// ── Industry packs ──────────────────────────────────────────
		Module{Code: "clothing", Name: "Clothing pack", Group: GroupIndustry, Depends: []string{"catalog", "inventory"}, RecommendedFor: []string{"clothing"}},
		Module{Code: "hardware", Name: "Hardware pack", Group: GroupIndustry, Depends: []string{"catalog", "inventory"}, RecommendedFor: []string{"hardware"}},
		Module{Code: "electronics", Name: "Electronics pack", Group: GroupIndustry, Depends: []string{"catalog", "inventory"}, RecommendedFor: []string{"electronics"}},

		// ── Enterprise ──────────────────────────────────────────────
		Module{Code: "approvals", Name: "Approval workflows", Group: GroupFinance, Depends: []string{"users"},
			Nav: []NavItem{{Key: "approvals", Label: "Approvals", Path: "/approvals", Icon: "check", Section: SectionTeam, Permission: "approvals.request.view", Order: 60}}},
		Module{Code: "sso", Name: "SSO (OIDC/SAML)", Group: GroupGrowth},
		Module{Code: "integrations", Name: "API & webhooks", Group: GroupGrowth,
			Nav: []NavItem{{Key: "integrations", Label: "API & webhooks", Path: "/integrations", Icon: "plug", Section: SectionConfig, Permission: "integrations.key.view", Order: 20}}},
		Module{Code: "accountingexport", Name: "Accounting export", Group: GroupFinance, Depends: []string{"finance"}},
		Module{Code: "privacy", Name: "Privacy & data", Group: GroupGrowth,
			Nav: []NavItem{{Key: "privacy", Label: "Privacy & data", Path: "/privacy", Icon: "lock", Section: SectionConfig, Permission: "privacy.request.view", Order: 30}}},
	)
	validateGraph()
}
