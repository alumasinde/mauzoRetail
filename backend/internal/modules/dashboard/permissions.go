// Package dashboard registers the dashboard permissions (docs/permissions.md
// §1). The KPI endpoints land in Phase 12; the perms exist already because
// templates grant them and the web shell gates the owner/branch dashboards on
// them.
package dashboard

import "mauzoretail/internal/core/authz"

// Dashboard permissions (docs/permissions.md §1).
const (
	PermOwnerView  = "dashboard.owner.view"
	PermBranchView = "dashboard.branch.view"
)

func init() {
	authz.Define(
		authz.Permission{Code: PermOwnerView, Module: "dashboard", Description: "Owner/finance KPIs"},
		authz.Permission{Code: PermBranchView, Module: "dashboard", Description: "Branch KPIs"},
	)
}
