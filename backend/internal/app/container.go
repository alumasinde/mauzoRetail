// Package app wires configuration, infrastructure and module services into a
// dependency container. Construction order is explicit: core plumbing first,
// then modules in dependency order (guide.md §8). Module handlers/services are
// added here as phases land — keep fields grouped by module.
package app

import (
	"context"
	"log/slog"

	"github.com/jmoiron/sqlx"

	"mauzoretail/internal/config"
	"mauzoretail/internal/core/audit"
	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/logger"
	"mauzoretail/internal/core/mail"
	mw "mauzoretail/internal/core/middleware"
	coresettings "mauzoretail/internal/core/settings"
	"mauzoretail/internal/modules/approvals"
	auditmod "mauzoretail/internal/modules/audit"
	"mauzoretail/internal/modules/auth"
	"mauzoretail/internal/modules/branches"
	"mauzoretail/internal/modules/businesstypes"
	"mauzoretail/internal/modules/catalog"
	"mauzoretail/internal/modules/customers"
	"mauzoretail/internal/modules/inventory"
	"mauzoretail/internal/modules/locations"
	"mauzoretail/internal/modules/onboarding"
	"mauzoretail/internal/modules/payments"
	"mauzoretail/internal/modules/pos"
	"mauzoretail/internal/modules/purchasing"
	"mauzoretail/internal/modules/registry"
	"mauzoretail/internal/modules/roles"
	"mauzoretail/internal/modules/sales"
	"mauzoretail/internal/modules/settings"
	"mauzoretail/internal/modules/subscriptions"
	"mauzoretail/internal/modules/supportaccess"
	"mauzoretail/internal/modules/system"
	"mauzoretail/internal/modules/tenants"
	"mauzoretail/internal/modules/terminals"
	"mauzoretail/internal/modules/users"

	_ "mauzoretail/internal/modules/registerall" // complete permission registry
)

// Container holds every shared dependency and module handle.
type Container struct {
	Config      config.Config
	Log         *slog.Logger
	DB          *sqlx.DB
	RateLimiter *mw.RateLimiter
	Audit       *audit.Writer
	Mailer      mail.Mailer

	// Probes (core, always on).
	System *system.Handler

	// identity, tenancy, audit.
	Auth          *auth.Service
	AuthH         *auth.Handler
	Tenants       *tenants.Service
	TenantsH      *tenants.Handler
	Members       *users.MemberService
	MembersH      *users.MemberHandler
	PlatformUsers *users.PlatformUserService
	PlatformUserH *users.PlatformUserHandler
	Support       *supportaccess.Service
	SupportH      *supportaccess.Handler
	AuditH        *auditmod.Handler

	// profiles, plans, org & onboarding.
	Settings       *coresettings.Store
	SettingsH      *settings.Handler
	BusinessTypes  *businesstypes.Service
	BusinessTypesH *businesstypes.Handler
	Subscriptions  *subscriptions.Service
	SubscriptionsH *subscriptions.Handler
	Registry       *registry.Service
	Roles          *roles.Service
	RolesAccess    *roles.AccessService
	RolesH         *roles.Handler
	RegistryH      *registry.Handler
	Approvals      *approvals.Service
	ApprovalsH     *approvals.Handler
	Branches       *branches.Service
	BranchesH      *branches.Handler
	Locations      *locations.Service
	LocationsH     *locations.Handler
	Terminals      *terminals.Service
	TerminalsH     *terminals.Handler
	Onboarding     *onboarding.Service
	OnboardingH    *onboarding.Handler

	// catalogue.
	Catalog    *catalog.Service
	CatalogH   *catalog.Handler
	CatalogTax *catalog.TaxonomyHandler

	// inventory engine.
	Inventory     *inventory.Service
	InventoryH    *inventory.Handler
	InventoryDocs *inventory.DocsHandler

	// purchasing & suppliers.
	Purchasing    *purchasing.Service
	PurchasingH   *purchasing.Handler
	PurchasingFin *purchasing.FinHandler

	// sales, payments & POS.
	Customers  *customers.Service
	CustomersH *customers.Handler
	Payments   *payments.Service
	PaymentsH  *payments.Handler
	Sales      *sales.Service
	SalesH     *sales.Handler
	POS        *pos.Service
	POSH       *pos.Handler
}

// NewContainer builds the dependency graph: config → logger → pool → shared
// services → module services → module handlers.
func NewContainer(ctx context.Context, cfg config.Config) (*Container, error) {
	log := logger.New(cfg.Log.Level, cfg.IsDevelopment())

	conn, err := db.Open(ctx, cfg.DB, cfg.DB.Name)
	if err != nil {
		return nil, err
	}

	auditW := audit.NewWriter(conn, log)
	mailer := mail.New(cfg.Mail, log)

	// ── repositories ────────────────────────────────────────────────
	tenantRepo := tenants.NewRepo(conn)
	userRepo := users.NewUserRepo(conn)
	memberRepo := users.NewMembershipRepo(conn)
	inviteRepo := users.NewInvitationRepo(conn)
	platformRepo := users.NewPlatformUserRepo(conn)
	supportRepo := supportaccess.NewRepo(conn)
	btRepo := businesstypes.NewRepo(conn)
	subsRepo := subscriptions.NewRepo(conn)
	branchRepo := branches.NewRepo(conn)
	locationRepo := locations.NewRepo(conn)
	terminalRepo := terminals.NewRepo(conn)

	// ── services ────────────────────────────────────────────────────
	supportSvc := supportaccess.NewService(supportRepo, tenantRepo, nil, auditW)

	authSvc := auth.NewService(cfg, auth.ServiceDeps{
		Sessions: auth.NewSessionRepo(conn),
		History:  auth.NewHistoryRepo(conn),
		Resets:   auth.NewResetRepo(conn),
		Platform: auth.NewPlatformAccountStore(platformRepo),
		Tenant:   auth.NewTenantAccountStore(conn, userRepo, memberRepo),
		Tenants:  auth.NewTenantStore(tenantRepo),
		Grants:   supportSvc,
		Mailer:   mailer,
		Audit:    auditW,
	})
	supportSvc.SetOpener(authSvc)
	// Suspending a tenant drops every live session — the revoker is auth.
	tenantSvc := tenants.NewService(tenantRepo, authSvc)

	memberSvc := users.NewMemberService(conn, users.MemberDeps{
		Users:   userRepo,
		Members: memberRepo,
		Invites: inviteRepo,
		Revoker: authSvc,
		Mailer:  mailer,
		Params:  cfg.Auth.Argon2Params(),
		AppName: cfg.AppName,
		WebURL:  cfg.WebAppURL,
	})
	platformSvc := users.NewPlatformUserService(platformRepo, cfg.Auth.Argon2Params())

	svcs, err := wireModules(conn, cfg, tenantSvc, authSvc, memberSvc, memberRepo,
		btRepo, subsRepo, branchRepo, locationRepo, terminalRepo)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}

	return buildContainer(cfg, log, conn, auditW, mailer,
		supportSvc, authSvc, tenantSvc, memberSvc, platformSvc, tenantRepo, svcs), nil
}

// buildContainer assembles handlers onto the services.
func buildContainer(cfg config.Config, log *slog.Logger, conn *sqlx.DB,
	auditW *audit.Writer, mailer mail.Mailer,
	supportSvc *supportaccess.Service, authSvc *auth.Service,
	tenantSvc *tenants.Service, memberSvc *users.MemberService,
	platformSvc *users.PlatformUserService, tenantRepo *tenants.Repo,
	svcs moduleServices) *Container {
	return &Container{
		Config:         cfg,
		Log:            log,
		DB:             conn,
		RateLimiter:    mw.NewRateLimiter(cfg.HTTP.RateLimitRPS, cfg.HTTP.RateLimitBurst),
		Audit:          auditW,
		Mailer:         mailer,
		System:         system.NewHandler(Version, map[string]system.Pinger{"database": conn}),
		Auth:           authSvc,
		AuthH:          auth.NewHandler(authSvc, auditW),
		Tenants:        tenantSvc,
		TenantsH:       tenants.NewHandler(tenantSvc, auditW),
		Members:        memberSvc,
		MembersH:       users.NewMemberHandler(memberSvc, auditW, tenantName(tenantRepo)),
		PlatformUsers:  platformSvc,
		PlatformUserH:  users.NewPlatformUserHandler(platformSvc, auditW),
		Support:        supportSvc,
		SupportH:       supportaccess.NewHandler(supportSvc),
		AuditH:         auditmod.NewHandler(auditmod.NewRepo(conn)),
		Settings:       svcs.settings,
		SettingsH:      settings.NewHandler(svcs.settings),
		BusinessTypes:  svcs.bt,
		BusinessTypesH: businesstypes.NewHandler(svcs.bt),
		Subscriptions:  svcs.subs,
		SubscriptionsH: subscriptions.NewHandler(svcs.subs),
		Registry:       svcs.registry,
		Roles:          svcs.roles,
		RolesAccess:    svcs.rolesAccess,
		RolesH:         roles.NewHandler(svcs.roles, auditW),
		RegistryH:      registry.NewHandler(svcs.registry, tenantSvc, auditW),
		Approvals:      svcs.approvals,
		ApprovalsH:     approvals.NewHandler(svcs.approvals, auditW),
		Branches:       svcs.branches,
		BranchesH:      branches.NewHandler(svcs.branches),
		Locations:      svcs.locations,
		LocationsH:     locations.NewHandler(svcs.locations, svcs.branches),
		Terminals:      svcs.terminals,
		TerminalsH:     terminals.NewHandler(svcs.terminals),
		Onboarding:     svcs.onboarding,
		OnboardingH:    onboarding.NewHandler(svcs.onboarding),
		Catalog:        svcs.catalog,
		CatalogH:       catalogHandler(svcs),
		CatalogTax:     catalog.NewTaxonomyHandler(svcs.taxonomy),
		Inventory:      svcs.inventory,
		InventoryH:     inventory.NewHandler(svcs.inventory),
		InventoryDocs:  inventory.NewDocsHandler(svcs.inventory),
		Purchasing:     svcs.purchasing,
		PurchasingH:    purchasing.NewHandler(svcs.purchasing),
		PurchasingFin:  purchasing.NewFinHandler(svcs.purchasing),
		Customers:      svcs.customers,
		CustomersH:     customersHandler(svcs),
		Payments:       svcs.payments,
		PaymentsH:      payments.NewHandler(svcs.payments),
		Sales:          svcs.sales,
		SalesH:         sales.NewHandler(svcs.sales),
		POS:            svcs.pos,
		POSH:           pos.NewHandler(svcs.pos),
	}
}

// customersHandler wires the customers handler with the payments/sales-derived
// reads: outstanding balance, account statement, receivables aging and
// purchase history.
func customersHandler(svcs moduleServices) *customers.Handler {
	h := customers.NewHandler(svcs.customers)
	h.SetOutstanding(func(ctx context.Context, tenantID, customerID uint64) (string, error) {
		bal, err := svcs.payments.CustomerOutstanding(ctx, svcs.conn, tenantID, customerID)
		if err != nil {
			return "", err
		}
		return bal.String(), nil
	})
	h.SetStatement(func(ctx context.Context, tenantID, customerID uint64, from, to string) (any, error) {
		return svcs.payments.CustomerStatement(ctx, tenantID, customerID, from, to)
	})
	h.SetReceivables(func(ctx context.Context, tenantID uint64) (any, error) {
		return svcs.payments.Receivables(ctx, tenantID)
	})
	h.SetHistory(func(ctx context.Context, tenantID, customerID uint64) (any, error) {
		return svcs.sales.CustomerHistory(ctx, tenantID, customerID)
	})
	return h
}

// catalogHandler wires the product handler with its branch resolver.
func catalogHandler(svcs moduleServices) *catalog.Handler {
	h := catalog.NewHandler(svcs.catalog, svcs.taxonomy, svcs.suppliers)
	h.SetBranchResolver(svcs.branches.BranchByPublicID)
	return h
}

// tenantName adapts tenants.Repo to the member handler's name resolver.
func tenantName(repo *tenants.Repo) func(ctx context.Context, id uint64) (string, error) {
	return func(ctx context.Context, id uint64) (string, error) {
		t, err := repo.ByID(ctx, id)
		if err != nil {
			return "", err
		}
		return t.Name, nil
	}
}

// Close releases container resources (the database pool).
func (c *Container) Close() error {
	return c.DB.Close()
}
