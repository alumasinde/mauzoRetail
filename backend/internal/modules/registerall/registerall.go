// Package registerall links every feature module so its init() registers
// permissions, seeders and module descriptors. It exists for side effects
// only: the boot-time permission sync is refused unless this package is
// linked, which guarantees a partial binary can never delete real grants.
//
// Add each new module's import here when its phase lands (guide.md §4).
package registerall

import (
	// Phase 1+: _ "mauzoretail/internal/modules/tenants" etc.
	// Until a module registers permissions there is nothing to complete, so
	// authz.MarkComplete is intentionally not called yet.
	_ "mauzoretail/internal/core/authz"
)
