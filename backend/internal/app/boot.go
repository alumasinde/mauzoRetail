package app

import "context"

// SyncReferenceData mirrors code-defined reference data into the database.
// Phase 3 syncs the permission registry, the module registry and per-tenant
// system roles here; the seeders in the seeds package cover static reference
// data (profiles, units, counties, tax categories).
func (c *Container) SyncReferenceData(ctx context.Context) error {
	if err := c.Registry.SyncRegistry(ctx); err != nil {
		return err
	}
	if err := c.Roles.SyncPermissions(ctx, c.Log); err != nil {
		return err
	}
	if err := c.Roles.ProvisionAll(ctx); err != nil {
		return err
	}
	return c.Roles.SyncTemplates(ctx)
}
