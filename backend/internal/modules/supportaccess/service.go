package supportaccess

import (
	"context"
	"time"

	"mauzoretail/internal/core/audit"
	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
	"mauzoretail/internal/core/security"
	"mauzoretail/internal/modules/auth"
	"mauzoretail/internal/modules/tenants"
)

// MaxGrantTTL caps how long a grant stays openable (guide.md §12: support
// access is short-lived, never standing).
const MaxGrantTTL = 8 * time.Hour

// SessionOpener issues and ends support sessions. Implemented by
// modules/auth.Service.
type SessionOpener interface {
	OpenSupportSession(ctx context.Context, grantID, platformUserID, tenantID uint64, expiresAt time.Time, meta auth.RequestMeta) (string, error)
	CloseSupportSession(ctx context.Context, grantID uint64) error
}

// GrantView pairs a grant with its tenant's public id and name for responses.
type GrantView struct {
	Grant
	TenantPublicID string
	TenantName     string
}

// Service owns grant business rules.
type Service struct {
	repo    *Repo
	tenants *tenants.Repo
	opener  SessionOpener
	audit   *audit.Writer
}

// NewService builds a Service.
func NewService(repo *Repo, tenantsRepo *tenants.Repo, opener SessionOpener, auditLog *audit.Writer) *Service {
	return &Service{repo: repo, tenants: tenantsRepo, opener: opener, audit: auditLog}
}

// Create issues a time-boxed grant for a tenant (resolved by public id).
func (s *Service) Create(ctx context.Context, actor identity.Actor, tenantPublicID, reason string, minutes int) (GrantView, error) {
	t, err := s.tenants.ByPublicID(ctx, tenantPublicID)
	if db.IsNotFound(err) {
		return GrantView{}, tenants.ErrTenantNotFound
	}
	if err != nil {
		return GrantView{}, err
	}
	tenantID := t.ID
	if reason == "" {
		return GrantView{}, httpx.NewError(422, "reason_required", "A support-access reason is required.")
	}
	ttl := time.Duration(minutes) * time.Minute
	if ttl <= 0 || ttl > MaxGrantTTL {
		ttl = MaxGrantTTL
	}
	now := time.Now()
	g := Grant{
		PublicID:       security.NewPublicID(),
		TenantID:       tenantID,
		PlatformUserID: actor.ID,
		Reason:         reason,
		GrantedAt:      now,
		ExpiresAt:      now.Add(ttl),
	}
	if err := s.repo.Create(ctx, &g); err != nil {
		return GrantView{}, err
	}
	s.audit.Log(ctx, audit.Entry{
		ActorType:  string(actor.Type),
		ActorID:    &actor.ID,
		Action:     "support.grant.created",
		EntityType: "support_access_grant",
		EntityID:   g.PublicID,
		Data:       map[string]any{"tenant_id": tenantID, "reason": reason, "expires_at": g.ExpiresAt},
	})
	return GrantView{Grant: g, TenantPublicID: t.PublicID, TenantName: t.Name}, nil
}

// List returns grants (with tenant public ids), optionally filtered to one tenant.
func (s *Service) List(ctx context.Context, tenantID uint64) ([]GrantView, error) {
	grants, err := s.repo.List(ctx, tenantID, 200)
	if err != nil {
		return nil, err
	}
	out := make([]GrantView, 0, len(grants))
	for _, g := range grants {
		gv := GrantView{Grant: g}
		if t, err := s.tenants.ByID(ctx, g.TenantID); err == nil {
			gv.TenantPublicID = t.PublicID
			gv.TenantName = t.Name
		}
		out = append(out, gv)
	}
	return out, nil
}

// TenantIDByPublicID resolves the ?tenant= filter for List.
func (s *Service) TenantIDByPublicID(ctx context.Context, publicID string) (uint64, error) {
	t, err := s.tenants.ByPublicID(ctx, publicID)
	if db.IsNotFound(err) {
		return 0, tenants.ErrTenantNotFound
	}
	return t.ID, err
}

// Open turns a live grant into a read-only support session. Only the grantee
// may open their own grant.
func (s *Service) Open(ctx context.Context, actor identity.Actor, grantPublicID string, meta auth.RequestMeta) (string, GrantView, error) {
	g, err := s.repo.ByPublicID(ctx, grantPublicID)
	if db.IsNotFound(err) {
		return "", GrantView{}, ErrGrantNotFound
	}
	if err != nil {
		return "", GrantView{}, err
	}
	if g.PlatformUserID != actor.ID {
		return "", GrantView{}, httpx.ErrForbidden
	}
	if g.RevokedAt != nil || time.Now().After(g.ExpiresAt) {
		return "", GrantView{}, ErrGrantNotOpenable
	}
	token, err := s.opener.OpenSupportSession(ctx, g.ID, actor.ID, g.TenantID, g.ExpiresAt, meta)
	if err != nil {
		return "", GrantView{}, err
	}
	gv := GrantView{Grant: g}
	if t, err := s.tenants.ByID(ctx, g.TenantID); err == nil {
		gv.TenantPublicID = t.PublicID
		gv.TenantName = t.Name
	}
	s.audit.Log(ctx, audit.Entry{
		TenantID:   &g.TenantID,
		ActorType:  string(actor.Type),
		ActorID:    &actor.ID,
		Action:     "support.session.opened",
		EntityType: "support_access_grant",
		EntityID:   g.PublicID,
		Data:       map[string]any{"tenant_id": g.TenantID},
		IPAddress:  meta.IP,
		UserAgent:  meta.UserAgent,
	})
	return token, gv, nil
}

// Revoke ends a grant and any session bound to it. The grantee or a
// super-admin may revoke.
func (s *Service) Revoke(ctx context.Context, actor identity.Actor, grantPublicID string) error {
	g, err := s.repo.ByPublicID(ctx, grantPublicID)
	if db.IsNotFound(err) {
		return ErrGrantNotFound
	}
	if err != nil {
		return err
	}
	if g.RevokedAt != nil {
		return nil
	}
	if err := s.repo.Revoke(ctx, g.ID); err != nil {
		return err
	}
	_ = s.opener.CloseSupportSession(ctx, g.ID)
	s.audit.Log(ctx, audit.Entry{
		TenantID:   &g.TenantID,
		ActorType:  string(actor.Type),
		ActorID:    &actor.ID,
		Action:     "support.grant.revoked",
		EntityType: "support_access_grant",
		EntityID:   g.PublicID,
		Data:       map[string]any{"tenant_id": g.TenantID},
	})
	return nil
}

// ActiveGrantTenant implements auth.supportGrantStore: rejects dead grants so
// support sessions stop working the moment a grant expires or is revoked.
func (s *Service) ActiveGrantTenant(ctx context.Context, grantID uint64) (uint64, error) {
	return s.repo.ActiveGrantTenant(ctx, grantID)
}

// SetOpener wires the session opener after construction — auth.Service needs
// the grant store and this service needs auth's sessions, so the container
// injects the opener once both exist.
func (s *Service) SetOpener(o SessionOpener) { s.opener = o }
