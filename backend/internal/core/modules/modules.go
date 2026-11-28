// Package modules holds the static module catalogue (guide.md §16). Every
// module code known to the system is listed here; the registry module
// (Phase 3) layers enablement state on top of it. Until then a tenant's
// effective modules are all of them.
package modules

import "slices"

// Code is a registered module code.
type Code = string

// Core modules are always enabled — tenants cannot switch them off.
var core = []string{
	"system", "tenants", "auth", "users", "roles", "registry",
	"branches", "audit", "dashboard",
}

// Feature modules, in catalogue order (guide.md §16).
var feature = []string{
	"subscriptions", "businesstypes", "onboarding", "locations", "terminals",
	"settings", "catalog", "pricing", "inventory", "purchasing", "suppliers",
	"sales", "pos", "payments", "customers", "returns", "finance", "reports",
	"notifications", "mpesa", "etims", "sync",
	"clothing", "hardware", "electronics",
	"approvals", "sso", "integrations", "accountingexport", "privacy",
}

// Codes returns every known module code (core first, then feature).
func Codes() []string {
	return slices.Concat(core, feature)
}

// Known reports whether code is a real module.
func Known(code string) bool {
	return slices.Contains(Codes(), code)
}

// All returns a set with every module enabled — a tenant's effective modules
// until the registry module (Phase 3) computes the real set.
func All() map[string]bool {
	out := make(map[string]bool, len(core)+len(feature))
	for _, c := range Codes() {
		out[c] = true
	}
	return out
}

// Core reports whether code is a core module (cannot be disabled).
func Core(code string) bool {
	return slices.Contains(core, code)
}
