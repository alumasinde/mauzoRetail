package app

import "context"

// SyncReferenceData mirrors code-defined reference data into the database.
// Phase 3 syncs the permission registry, the module registry and per-tenant
// system roles here; the seeders in the seeds package cover static reference
// data (profiles, units, counties, tax categories).
func (c *Container) SyncReferenceData(_ context.Context) error {
	c.Log.Debug("reference data: nothing to sync yet")
	return nil
}
