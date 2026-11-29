package sales

import "mauzoretail/internal/core/authz"

// Sales permissions (docs/permissions.md §1). Sensitive perms trigger the
// supervisor-PIN prompt on POS surfaces and are always audited.
const (
	PermView           = "sales.sale.view"
	PermDiscount       = "sales.discount.apply"
	PermPriceOverride  = "sales.price.override"
	PermVoid           = "sales.void.create"
	PermCredit         = "sales.credit.create"   //nolint:gosec // permission code, not a credential
	PermCreditOverride = "sales.credit.override" //nolint:gosec // permission code, not a credential
	PermQuoteManage    = "sales.quote.manage"
)

func init() {
	authz.Define(
		authz.Permission{Code: PermView, Module: "sales", Description: "View sales history"},
		authz.Permission{Code: PermDiscount, Module: "sales", Description: "Discounts above the role limit", Sensitive: true},
		authz.Permission{Code: PermPriceOverride, Module: "sales", Description: "Change price at the till", Sensitive: true},
		authz.Permission{Code: PermVoid, Module: "sales", Description: "Void a line or completed sale", Sensitive: true},
		authz.Permission{Code: PermCredit, Module: "sales", Description: "Sell on customer credit", Sensitive: true},
		authz.Permission{Code: PermCreditOverride, Module: "sales", Description: "Exceed a customer's credit limit", Sensitive: true},
		authz.Permission{Code: PermQuoteManage, Module: "sales", Description: "Quotations and sales orders"},
	)
}
