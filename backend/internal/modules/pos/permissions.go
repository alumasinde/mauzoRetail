package pos

import "mauzoretail/internal/core/authz"

// POS permissions (docs/permissions.md §1).
const (
	PermUse           = "pos.use"
	PermSessionOpen   = "pos.session.open"
	PermSessionClose  = "pos.session.close"
	PermSessionReview = "pos.session.review"
	PermDrawerNoSale  = "pos.drawer.open_no_sale"
)

func init() {
	authz.Define(
		authz.Permission{Code: PermUse, Module: "pos", Description: "Open POS (web till and exe)"},
		authz.Permission{Code: PermSessionOpen, Module: "pos", Description: "Open a cash session"},
		authz.Permission{Code: PermSessionClose, Module: "pos", Description: "Close a cash session"},
		authz.Permission{Code: PermSessionReview, Module: "pos", Description: "Review variances, force-close", Sensitive: true},
		authz.Permission{Code: PermDrawerNoSale, Module: "pos", Description: "Open the drawer without a sale", Sensitive: true},
	)
}
