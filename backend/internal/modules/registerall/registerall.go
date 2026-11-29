// Package registerall links every feature module so its init() registers
// permissions, seeders and module descriptors. It exists for side effects
// only: the boot-time permission sync is refused unless this package is
// linked, which guarantees a partial binary can never delete real grants.
//
// Add each new module's import here when its phase lands (guide.md §4).
package registerall

import (
	"mauzoretail/internal/core/authz"

	// Phase 1 — identity, tenancy, audit.
	_ "mauzoretail/internal/modules/audit"
	_ "mauzoretail/internal/modules/auth"
	_ "mauzoretail/internal/modules/supportaccess"
	_ "mauzoretail/internal/modules/system"
	_ "mauzoretail/internal/modules/tenants"
	_ "mauzoretail/internal/modules/users"

	// Phase 2 — profiles, plans, org & onboarding.
	_ "mauzoretail/internal/modules/branches"
	_ "mauzoretail/internal/modules/businesstypes"
	_ "mauzoretail/internal/modules/locations"
	_ "mauzoretail/internal/modules/onboarding"
	_ "mauzoretail/internal/modules/registry"
	_ "mauzoretail/internal/modules/settings"
	_ "mauzoretail/internal/modules/subscriptions"
	_ "mauzoretail/internal/modules/terminals"

	// Phase 3 — RBAC.
	_ "mauzoretail/internal/modules/approvals"
	_ "mauzoretail/internal/modules/roles"

	// Phase 4 — catalogue.
	_ "mauzoretail/internal/modules/catalog"

	// Phase 5 — inventory engine.
	_ "mauzoretail/internal/modules/inventory"

	// Phase 6 — purchasing & suppliers.
	_ "mauzoretail/internal/modules/purchasing"

	// Phase 7 — sales, payments & POS.
	_ "mauzoretail/internal/modules/customers"
	_ "mauzoretail/internal/modules/payments"
	_ "mauzoretail/internal/modules/pos"
	_ "mauzoretail/internal/modules/sales"

	// Phase 12 — dashboard KPIs (perms registered now; endpoints land in Phase 12).
	_ "mauzoretail/internal/modules/dashboard"
)

// init marks the permission registry complete: every module above has run its
// own init() first, so boot-time syncs may safely write to the database.
func init() { authz.MarkComplete() }
