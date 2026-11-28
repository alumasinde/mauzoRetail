package approvals

import "mauzoretail/internal/core/authz"

// Approval permissions.
const (
	PermRequestView   = "approvals.request.view"
	PermRequestDecide = "approvals.request.decide"
	PermPolicyManage  = "approvals.policy.manage"
)

func init() {
	authz.Define(
		authz.Permission{Code: PermRequestView, Module: "approvals", Description: "View approval requests"},
		authz.Permission{Code: PermRequestDecide, Module: "approvals", Description: "Approve or reject requests", Sensitive: true},
		authz.Permission{Code: PermPolicyManage, Module: "approvals", Description: "Configure approval policies", Sensitive: true},
	)
}
