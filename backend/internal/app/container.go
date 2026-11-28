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
	auditmod "mauzoretail/internal/modules/audit"
	"mauzoretail/internal/modules/auth"
	"mauzoretail/internal/modules/supportaccess"
	"mauzoretail/internal/modules/system"
	"mauzoretail/internal/modules/tenants"
	"mauzoretail/internal/modules/users"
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

	// Phase 1 — identity, tenancy, audit.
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

	// ── handlers ────────────────────────────────────────────────────
	return &Container{
		Config:        cfg,
		Log:           log,
		DB:            conn,
		RateLimiter:   mw.NewRateLimiter(cfg.HTTP.RateLimitRPS, cfg.HTTP.RateLimitBurst),
		Audit:         auditW,
		Mailer:        mailer,
		System:        system.NewHandler(Version, map[string]system.Pinger{"database": conn}),
		Auth:          authSvc,
		AuthH:         auth.NewHandler(authSvc, auditW),
		Tenants:       tenantSvc,
		TenantsH:      tenants.NewHandler(tenantSvc, auditW),
		Members:       memberSvc,
		MembersH:      users.NewMemberHandler(memberSvc, auditW, tenantName(tenantRepo)),
		PlatformUsers: platformSvc,
		PlatformUserH: users.NewPlatformUserHandler(platformSvc, auditW),
		Support:       supportSvc,
		SupportH:      supportaccess.NewHandler(supportSvc),
		AuditH:        auditmod.NewHandler(auditmod.NewRepo(conn)),
	}, nil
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
