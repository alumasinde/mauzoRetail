package supportaccess

import "mauzoretail/internal/core/authz"

// PermSupportAccess gates every support-access endpoint. Sensitive: granting
// read access into a tenant is a privileged operation (permissions.md §3).
const PermSupportAccess = "platform.support_access.request"

func init() {
	authz.Define(
		authz.Permission{Code: PermSupportAccess, Description: "Request and open tenant support sessions", Sensitive: true},
	)
}
