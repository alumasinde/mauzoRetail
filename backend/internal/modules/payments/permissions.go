package payments

import "mauzoretail/internal/core/authz"

// Payments permissions (docs/permissions.md §1).
const (
	PermView         = "payments.payment.view"
	PermCollect      = "payments.payment.collect"
	PermVoid         = "payments.payment.void"
	PermMethodManage = "payments.method.manage"
)

func init() {
	authz.Define(
		authz.Permission{Code: PermView, Module: "payments", Description: "View received payments"},
		authz.Permission{Code: PermCollect, Module: "payments", Description: "Record customer payments", Sensitive: true},
		authz.Permission{Code: PermVoid, Module: "payments", Description: "Void a payment", Sensitive: true},
		authz.Permission{Code: PermMethodManage, Module: "payments", Description: "Configure payment methods", Sensitive: true},
	)
}
