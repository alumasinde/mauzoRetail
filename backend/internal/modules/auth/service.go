// Package auth implements sign-in for all contexts: platform operators, tenant
// employees (via tenant_memberships) and time-boxed platform support sessions.
// It owns sessions, login history, password resets, MFA (TOTP + recovery
// codes) and login lockout.
package auth

import (
	"context"
	"net/http"
	"time"

	"mauzoretail/internal/config"
	"mauzoretail/internal/core/audit"
	"mauzoretail/internal/core/authz"
	"mauzoretail/internal/core/identity"
	"mauzoretail/internal/core/mail"
	"mauzoretail/internal/core/modules"
	"mauzoretail/internal/core/security"
)

// Account is the credential view shared by platform_users and users. For
// tenant users the tenant-scoped fields (MembershipID, Role, AllBranches,
// MemberStatus) come from their membership in the ACTIVE tenant.
type Account struct {
	ID            uint64
	TenantID      uint64 // active tenant context (0 for platform accounts)
	MembershipID  uint64
	PublicID      string
	Name          string // display name (first/middle/last, normalised)
	Identity      string // email
	Email         string
	PasswordHash  *string
	Role          string // platform role | membership role code | "support"
	RoleName      string // display name (role template / platform role)
	RoleID        uint64 // tenant roles.id — 0 until Phase 3 roles tables
	AllBranches   bool
	Status        string // account status (users.status / platform_users.status)
	MemberStatus  string // membership status (tenant users only)
	TOTPSecret    *string
	TOTPEnabled   bool
	RecoveryCodes []byte // JSON array of sha256 hex digests
}

// TenantInfo is the sign-in context for a tenant account.
type TenantInfo struct {
	ID       uint64
	PublicID string
	Name     string
	Slug     string
	Status   string
}

// MembershipInfo is one of a user's tenant links (switch-tenant list).
type MembershipInfo struct {
	TenantID       uint64
	TenantPublicID string
	TenantName     string
	TenantSlug     string
	TenantStatus   string
	Role           string
	IsOwner        bool
	Status         string
}

// platformAccountStore is the users module's platform user persistence, as
// consumed by auth.
type platformAccountStore interface {
	ByEmail(ctx context.Context, email string) (Account, error)
	ByID(ctx context.Context, id uint64) (Account, error)
	UpdatePassword(ctx context.Context, id uint64, hash string) error
	SetTOTP(ctx context.Context, id uint64, secret *string, enabled bool, codes []byte) error
	UpdateRecoveryCodes(ctx context.Context, id uint64, codes []byte) error
	TouchLastLogin(ctx context.Context, id uint64) error
}

// tenantAccountStore is the users module's user + membership persistence.
// Lookups are (tenant, user) scoped — a user only exists inside a tenant
// through a membership.
type tenantAccountStore interface {
	ByEmail(ctx context.Context, tenantID uint64, email string) (Account, error)
	ByID(ctx context.Context, tenantID, userID uint64) (Account, error)
	MembershipsForUser(ctx context.Context, userID uint64) ([]MembershipInfo, error)
	UpdatePassword(ctx context.Context, userID uint64, hash string) error
	SetTOTP(ctx context.Context, userID uint64, secret *string, enabled bool, codes []byte) error
	UpdateRecoveryCodes(ctx context.Context, userID uint64, codes []byte) error
	TouchLastLogin(ctx context.Context, userID uint64) error
}

// tenantStore resolves tenants for sign-in and session checks.
type tenantStore interface {
	BySlug(ctx context.Context, slug string) (TenantInfo, error)
	ByID(ctx context.Context, id uint64) (TenantInfo, error)
}

// supportGrantStore checks a support-access grant is still live. Implemented
// by modules/supportaccess.
type supportGrantStore interface {
	ActiveGrantTenant(ctx context.Context, grantID uint64) (tenantID uint64, err error)
}

// AccessLoader resolves a tenant user's permissions, enabled modules and
// branch access. Phase 1 uses templateAccess (role template + every module);
// Phase 3 swaps in the roles/registry loader.
type AccessLoader interface {
	LoadAccess(ctx context.Context, tenantID, userID uint64, role string, allBranches bool) (identity.Access, error)
}

// templateAccess is the Phase-1 AccessLoader: the membership's role template
// expanded against the permission registry, with every module enabled (the
// registry module computes the real module set in Phase 3).
type templateAccess struct{}

// LoadAccess implements AccessLoader.
func (templateAccess) LoadAccess(_ context.Context, _, _ uint64, role string, allBranches bool) (identity.Access, error) {
	tmpl, ok := authz.Template(role)
	if !ok {
		return identity.Access{}, nil
	}
	perms := authz.NewSet(authz.Expand(authz.ScopeTenant, tmpl.Grants)...)
	if tmpl.Locked {
		perms = authz.AllOf()
	}
	return identity.Access{Perms: perms, Modules: allModules(), AllBranches: allBranches}, nil
}

// allModules returns every known module enabled — used by templateAccess until
// the roles/registry loader computes the real effective set.
func allModules() map[string]bool {
	out := map[string]bool{}
	for _, c := range modules.Codes() {
		out[c] = true
	}
	return out
}

// SupportAccess is the read-only access a support session gets inside a
// tenant: every registered *.view permission, all branches.
func SupportAccess() identity.Access {
	var views []string
	for _, code := range authz.InScope(authz.ScopeTenant) {
		if len(code) >= 5 && code[len(code)-5:] == ".view" {
			views = append(views, code)
		}
	}
	return identity.Access{
		Perms:       authz.NewSet(views...),
		Modules:     allModules(),
		AllBranches: true,
	}
}

const mfaTicketTTL = 5 * time.Minute

// RequestMeta carries client metadata for history/audit rows.
type RequestMeta struct {
	IP        string
	UserAgent string
}

// LoginResult is the outcome of a successful credential check.
type LoginResult struct {
	MFARequired bool
	Ticket      string // present only when MFARequired
	Token       string // full session token
	Account     Account
	Tenant      *TenantInfo
	SessionID   uint64
}

// Service owns sign-in, sessions, MFA and password recovery.
type Service struct {
	sessions    *SessionRepo
	history     *HistoryRepo
	resets      *ResetRepo
	platform    platformAccountStore
	tenant      tenantAccountStore
	tenants     tenantStore
	grants      supportGrantStore
	mailer      mail.Mailer
	audit       *audit.Writer
	cfg         config.AuthConfig
	params      security.Argon2Params
	appName     string
	platformURL string
	webURL      string
	limiter     *lockout
	timing      timingEqualiser
	access      AccessLoader
}

// ServiceDeps bundles the stores and helpers a Service needs.
type ServiceDeps struct {
	Sessions *SessionRepo
	History  *HistoryRepo
	Resets   *ResetRepo
	Platform platformAccountStore
	Tenant   tenantAccountStore
	Tenants  tenantStore
	Grants   supportGrantStore
	Mailer   mail.Mailer
	Audit    *audit.Writer
	Access   AccessLoader
}

// NewService builds a Service.
func NewService(cfg config.Config, deps ServiceDeps) *Service {
	access := deps.Access
	if access == nil {
		access = templateAccess{}
	}
	return &Service{
		sessions:    deps.Sessions,
		history:     deps.History,
		resets:      deps.Resets,
		platform:    deps.Platform,
		tenant:      deps.Tenant,
		tenants:     deps.Tenants,
		grants:      deps.Grants,
		mailer:      deps.Mailer,
		audit:       deps.Audit,
		cfg:         cfg.Auth,
		params:      cfg.Auth.Argon2Params(),
		appName:     cfg.AppName,
		platformURL: cfg.PlatformAppURL,
		webURL:      cfg.WebAppURL,
		limiter:     newLockout(cfg.Auth.LoginMaxAttempts, cfg.Auth.LoginLockout),
		access:      access,
	}
}

// SetAccess swaps the AccessLoader after construction — the container builds
// auth before the roles/registry services that implement the real loader.
func (s *Service) SetAccess(a AccessLoader) { s.access = a }

func metaFromRequest(r *http.Request) RequestMeta {
	return RequestMeta{IP: r.RemoteAddr, UserAgent: r.UserAgent()}
}
