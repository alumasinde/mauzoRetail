package locations

import "mauzoretail/internal/core/authz"

// Location permissions.
const (
	PermLocationView   = "locations.location.view"
	PermLocationManage = "locations.location.manage"
)

func init() {
	authz.Define(
		authz.Permission{Code: PermLocationView, Description: "View stock locations"},
		authz.Permission{Code: PermLocationManage, Description: "Create and edit stock locations"},
	)
}
