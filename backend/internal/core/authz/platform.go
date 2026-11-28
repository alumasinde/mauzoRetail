package authz

import (
	"slices"
	"strings"
)

// Platform roles are a fixed set (docs/permissions.md §3), unlike tenant roles
// which are DB rows. Keep the role→permission mapping here so middleware can
// check it without a database round-trip.
const (
	RoleSuperAdmin = "super_admin"
	RoleSupport    = "support"
	RoleBilling    = "billing"
)

// PlatformRoles lists every valid platform role.
var PlatformRoles = []string{RoleSuperAdmin, RoleSupport, RoleBilling}

// platformGrants maps non-super-admin roles to their permission set
// (docs/permissions.md §3). Platform staff never get implicit tenant access.
var platformGrants = map[string][]string{
	RoleSupport: {
		"platform.tenant.view",
		"platform.support_access.request",
		"platform.terminal.view",
		"platform.audit.view",
	},
	RoleBilling: {
		"platform.tenant.view",
		"platform.plan.manage",
		"platform.subscription.manage",
	},
}

// PlatformRoleAllows reports whether role holds perm. Super admins hold every
// registered platform permission. Unknown roles hold nothing.
func PlatformRoleAllows(role, perm string) bool {
	if role == RoleSuperAdmin {
		return strings.HasPrefix(perm, "platform.")
	}
	return slices.Contains(platformGrants[role], perm)
}
