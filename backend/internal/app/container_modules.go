package app

import (
	"context"
	"encoding/json"
	"log/slog"
	"path/filepath"

	"github.com/jmoiron/sqlx"

	"mauzoretail/internal/config"
	coresettings "mauzoretail/internal/core/settings"
	"mauzoretail/internal/modules/approvals"
	"mauzoretail/internal/modules/auth"
	"mauzoretail/internal/modules/branches"
	"mauzoretail/internal/modules/businesstypes"
	"mauzoretail/internal/modules/catalog"
	"mauzoretail/internal/modules/inventory"
	"mauzoretail/internal/modules/locations"
	"mauzoretail/internal/modules/onboarding"
	"mauzoretail/internal/modules/purchasing"
	"mauzoretail/internal/modules/registry"
	"mauzoretail/internal/modules/roles"
	"mauzoretail/internal/modules/subscriptions"
	"mauzoretail/internal/modules/tenants"
	"mauzoretail/internal/modules/terminals"
	"mauzoretail/internal/modules/users"
	"mauzoretail/pkg/barcode"
)

// moduleServices are the feature services built on top of the identity core:
// Phase 2 (settings, profiles, plans, org, wizard) and Phase 3 (registry,
// RBAC, approvals).
type moduleServices struct {
	settings    *coresettings.Store
	branches    *branches.Service
	locations   *locations.Service
	terminals   *terminals.Service
	subs        *subscriptions.Service
	registry    *registry.Service
	bt          *businesstypes.Service
	roles       *roles.Service
	rolesAccess *roles.AccessService
	approvals   *approvals.Service
	onboarding  *onboarding.Service
	catalog     *catalog.Service
	taxonomy    *catalog.TaxonomyService
	suppliers   *catalog.SupplierService
	inventory   *inventory.Service
	purchasing  *purchasing.Service
}

// wireModules builds the feature-module services and links them back into the
// core (auth's access loader, the tenants provisioner, members' RBAC deps).
func wireModules(conn *sqlx.DB, cfg config.Config, tenantSvc *tenants.Service, authSvc *auth.Service,
	memberSvc *users.MemberService, memberRepo *users.MembershipRepo,
	btRepo *businesstypes.Repo, subsRepo *subscriptions.Repo, branchRepo *branches.Repo,
	locationRepo *locations.Repo, terminalRepo *terminals.Repo) (moduleServices, error) {

	settingsStore := coresettings.NewStore(conn)
	branchSvc := branches.NewService(conn, branchRepo)
	locationSvc := locations.NewService(locationRepo, branchSvc)
	// Every new branch gets a default store location; idempotent (onboarding
	// provisions the first one explicitly as well).
	branchSvc.OnCreated = func(ctx context.Context, tenantID, branchID uint64) {
		if _, err := locationSvc.CreateDefault(ctx, tenantID, branchID, "Main Store"); err != nil {
			slog.Default().Warn("default location for branch", "branch", branchID, "err", err)
		}
	}
	terminalSvc := terminals.NewService(terminalRepo, branchSvc)
	subsSvc := subscriptions.NewService(subsRepo, cfg.Onboarding.TrialDays)
	registrySvc := registry.NewService(registry.NewRepo(conn), subsSvc)
	btSvc := businesstypes.NewService(btRepo, settingsStore, tenantSvc, registrySvc)
	rolesRepo := roles.NewRepo(conn)
	rolesAccess := roles.NewAccessService(rolesRepo, registrySvc, memberRepo)
	rolesSvc := roles.NewService(rolesRepo, rolesAccess)
	apprSvc := approvals.NewService(approvals.NewRepo(conn))
	subsSvc.OnPlanChange(registrySvc.Invalidate)
	// Phase 3: real access resolution (role permissions + effective modules +
	// branch scope) replaces the Phase-1 template loader.
	authSvc.SetAccess(rolesAccess)
	tenantSvc.AddProvisioner(rolesSvc)
	memberSvc.SetRBAC(rolesSvc, rolesAccess, branchSvc)
	onboardingSvc := onboarding.NewService(onboarding.Deps{
		Tenants: tenantSvc,
		Types:   btSvc,
		Profile: btSvc,
		Plans:   subsSvc,
		Subs:    subsSvc,
		Mods:    registrySvc,
		Branch:  branchSvc,
		Locales: locationSvc,
		Admins:  memberSvc,
		Prefs:   settingsStore,
		Term:    terminalSvc,
	})
	catalogSvc, taxSvc, supSvc, err := catalogStack(conn, cfg, settingsStore)
	if err != nil {
		return moduleServices{}, err
	}
	// Phase 5: inventory engine — the ledger is the only stock write path;
	// its projection feeds the catalogue's stock badges and overview.
	invSvc := inventory.NewService(conn, inventory.NewRepo(conn),
		inventory.NewDocsRepo(conn), catalogSvc, branchSvc, settingsStore)
	catalogSvc.SetStockSource(catalog.NewStockSource(invSvc))
	// Phase 6: procure-to-pay — receipts and returns post stock through the
	// same ledger seam sales will use.
	purSvc := purchasing.NewService(conn, purchasing.NewRepo(conn),
		purchasing.NewFinRepo(conn), catalogSvc, supSvc, branchSvc, invSvc)
	return moduleServices{
		settings: settingsStore, branches: branchSvc, locations: locationSvc,
		terminals: terminalSvc, subs: subsSvc, registry: registrySvc, bt: btSvc,
		roles: rolesSvc, rolesAccess: rolesAccess, approvals: apprSvc,
		onboarding: onboardingSvc,
		catalog:    catalogSvc, taxonomy: taxSvc, suppliers: supSvc,
		inventory: invSvc, purchasing: purSvc,
	}, nil
}

// catalogStack builds the catalog module's services: taxonomy, products,
// suppliers, local-disk image storage, tenant-configured scale prefixes.
func catalogStack(conn *sqlx.DB, cfg config.Config, settingsStore *coresettings.Store) (
	*catalog.Service, *catalog.TaxonomyService, *catalog.SupplierService, error) {
	imageStore, err := catalog.NewDiskImageStore(filepath.Join(cfg.Storage.LocalPath, "catalog"))
	if err != nil {
		return nil, nil, nil, err
	}
	taxRepo := catalog.NewTaxonomyRepo(conn)
	supRepo := catalog.NewSupplierRepo(conn)
	catalogSvc := catalog.NewService(conn, catalog.NewProductRepo(conn), taxRepo, supRepo, imageStore)
	catalogSvc.SetScaleResolver(scaleResolver(settingsStore))
	return catalogSvc, catalog.NewTaxonomyService(taxRepo), catalog.NewSupplierService(supRepo), nil
}

// scaleResolver reads the tenant's pos.scale_barcode_prefix setting so stores
// can narrow the in-store scale range (e.g. only "21") and reuse the rest of
// 20–29 for normal barcodes. Falls back to the full default on missing/bad data.
func scaleResolver(settings *coresettings.Store) catalog.ScaleResolver {
	return func(ctx context.Context, tenantID uint64) barcode.ScaleConfig {
		cfg := barcode.DefaultScale()
		e, err := settings.Get(ctx, tenantID, "pos.scale_barcode_prefix")
		if err != nil {
			return cfg
		}
		var prefixes []string
		if json.Unmarshal(e.Value, &prefixes) == nil && len(prefixes) > 0 {
			cfg.Prefixes = prefixes
		}
		return cfg
	}
}
