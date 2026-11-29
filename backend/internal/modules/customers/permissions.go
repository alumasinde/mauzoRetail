package customers

import "mauzoretail/internal/core/authz"

// Customer permissions (docs/permissions.md §1).
const (
	PermView          = "customers.customer.view"
	PermManage        = "customers.customer.manage"
	PermCreditApprove = "customers.credit.approve"
	PermGroupManage   = "customers.group.manage"
	PermCreditAdjust  = "customers.credit.adjust"
)

func init() {
	authz.Define(
		authz.Permission{Code: PermView, Module: "customers", Description: "View customer records"},
		authz.Permission{Code: PermManage, Module: "customers", Description: "Create and edit customers"},
		authz.Permission{Code: PermCreditApprove, Module: "customers", Description: "Assign or change customer credit limits", Sensitive: true},
		authz.Permission{Code: PermGroupManage, Module: "customers", Description: "Manage customer groups and price lists"},
		authz.Permission{Code: PermCreditAdjust, Module: "customers", Description: "Post manual credit-account adjustments", Sensitive: true},
	)
}
