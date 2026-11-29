// Package routes is the master router. It applies global middleware and mounts
// every module's routes under the correct authentication context. Modules own
// their route definitions in modules/<name>/routes.go (guide.md §3).
package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"mauzoretail/internal/app"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
	mw "mauzoretail/internal/core/middleware"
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
	"mauzoretail/internal/webui"
)

// New builds the HTTP router: global middleware and module routes.
func New(c *app.Container) http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(mw.RequestLogger(c.Log))
	r.Use(mw.Recoverer)
	r.Use(mw.CORS(c.Config.HTTP.AllowedOrigins))

	r.NotFound(func(w http.ResponseWriter, r *http.Request) { httpx.WriteError(w, r, httpx.ErrNotFound) })
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteError(w, r, httpx.NewError(http.StatusMethodNotAllowed, "method_not_found", "Method not allowed."))
	})

	system.Routes(r, c.System)

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(c.RateLimiter.Handler)
		r.Route("/platform", func(r chi.Router) { platformRoutes(r, c) })
		r.Route("/t", func(r chi.Router) { tenantRoutes(r, c) })
		r.Route("/pos", func(r chi.Router) { posRoutes(r, c) })
		r.Route("/hooks", func(r chi.Router) { webhookRoutes(r, c) })
	})

	// Embedded back-office SPA — last, so concrete /api segments win and
	// unmatched paths fall through to index.html (or a JSON 404 under /api).
	webui.Mount(r)
	return r
}

// platformRoutes is the platform-operator auth context: sign-in plus tenant,
// staff, support-access and audit administration.
func platformRoutes(r chi.Router, c *app.Container) {
	auth.PublicRoutes(r, c.AuthH, "platform")

	r.Group(func(r chi.Router) {
		r.Use(mw.Authenticate(c.Auth))
		r.Use(mw.RequireActor(identity.ActorPlatformUser))
		auth.PrivateRoutes(r, c.AuthH)
		tenants.Routes(r, c.TenantsH)
		users.PlatformRoutes(r, c.PlatformUserH)
		supportaccess.Routes(r, c.SupportH)
		auditmod.PlatformRoutes(r, c.AuditH)
		subscriptions.PlatformRoutes(r, c.SubscriptionsH)
		businesstypes.PlatformRoutes(r, c.BusinessTypesH)
		registry.PlatformRoutes(r, c.RegistryH)
	})
}

// tenantRoutes is the tenant-user auth context: sign-in, invitations, staff
// and tenant audit. Modules mount here behind mw.Authenticate + RequireActor +
// BranchScope as phases land.
func tenantRoutes(r chi.Router, c *app.Container) {
	auth.PublicRoutes(r, c.AuthH, "tenant")
	users.PublicTenantRoutes(r, c.MembersH)

	r.Group(func(r chi.Router) {
		r.Use(mw.Authenticate(c.Auth))
		// Both tenant members and support actors reach private auth endpoints.
		auth.PrivateRoutes(r, c.AuthH)

		r.Group(func(r chi.Router) {
			// Members get their role's access; support sessions get the
			// read-only SupportAccess set — writes 403 on mw.Can either way.
			r.Use(mw.RequireActorAny(identity.ActorUser, identity.ActorSupport))
			users.TenantRoutes(r, c.MembersH)
			auditmod.TenantRoutes(r, c.AuditH)
			settings.TenantRoutes(r, c.SettingsH)
			branches.TenantRoutes(r, c.BranchesH)
			locations.TenantRoutes(r, c.LocationsH)
			terminals.TenantRoutes(r, c.TerminalsH)
			onboarding.TenantRoutes(r, c.OnboardingH)
			registry.TenantRoutes(r, c.RegistryH)
			roles.TenantRoutes(r, c.RolesH)
			approvals.TenantRoutes(r, c.ApprovalsH)
			catalog.TenantRoutes(r, c.CatalogH, c.CatalogTax)
			inventory.TenantRoutes(r, c.InventoryH, c.InventoryDocs)
			purchasing.TenantRoutes(r, c.PurchasingH, c.PurchasingFin)
			customers.TenantRoutes(r, c.CustomersH)
			payments.TenantRoutes(r, c.PaymentsH)
			sales.TenantRoutes(r, c.SalesH)
		})
	})
}

// posRoutes is the terminal + cashier device context: nav /pos and
// MauzoRetailPOS.exe share these endpoints (ADR 0002). Phase 7 mounts the
// tenant-user cashier surface (browser till); the exe's terminal-actor auth
// joins with offline sync.
func posRoutes(r chi.Router, c *app.Container) {
	r.Group(func(r chi.Router) {
		r.Use(mw.Authenticate(c.Auth))
		r.Use(mw.RequireActorAny(identity.ActorUser))
		pos.Routes(r, c.POSH)
	})
}

// webhookRoutes handles provider callbacks (M-Pesa Daraja, eTIMS): verified by
// provider credentials, never by session.
func webhookRoutes(_ chi.Router, c *app.Container) {
	_ = c // mounted in Phase 14/15 (integrations)
}
