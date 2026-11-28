package tenants

import "mauzoretail/internal/core/authz"

// Tenant management permissions (platform). manage covers create, update,
// suspend and reactivate (docs/permissions.md section 3).
const (
	PermTenantView   = "platform.tenant.view"
	PermTenantManage = "platform.tenant.manage"
)

func init() {
	authz.Define(
		authz.Permission{Code: PermTenantView, Description: "View tenants"},
		authz.Permission{Code: PermTenantManage, Description: "Create, edit and suspend tenants", Sensitive: true},
	)
}
