package users

import "mauzoretail/internal/core/authz"

// User permissions: platform operators and tenant staff (docs/permissions.md).
const (
	PermStaffManage = "platform.staff.manage"

	PermUserView   = "users.user.view"
	PermUserManage = "users.user.manage"
)

func init() {
	authz.Define(
		authz.Permission{Code: PermStaffManage, Description: "Manage platform operators", Sensitive: true},
		authz.Permission{Code: PermUserView, Module: "users", Description: "View staff accounts"},
		authz.Permission{Code: PermUserManage, Module: "users", Description: "Manage staff accounts, roles and invitations", Sensitive: true},
	)
}
