package auth

import (
	"context"
	"time"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
	"mauzoretail/internal/core/security"
	"mauzoretail/internal/modules/tenants"
)

// ErrSessionExpired rejects expired tokens with a distinct code so clients can
// send the user back to sign-in rather than a generic 401.
var ErrSessionExpired = httpx.NewError(401, "session_expired", "Your session expired. Sign in again.")

// Authenticate resolves a bearer token to an actor. It implements the
// middleware.SessionAuthenticator interface.
func (s *Service) Authenticate(ctx context.Context, token string) (identity.Actor, error) {
	sess, err := s.sessions.ByTokenHash(ctx, security.HashToken(token))
	if db.IsNotFound(err) {
		return identity.Actor{}, httpx.ErrUnauthorized
	}
	if err != nil {
		return identity.Actor{}, err
	}
	if sess.RevokedAt != nil {
		return identity.Actor{}, httpx.ErrUnauthorized
	}
	if time.Now().After(sess.ExpiresAt) {
		return identity.Actor{}, ErrSessionExpired
	}
	if !sess.MFAVerified {
		return identity.Actor{}, httpx.ErrUnauthorized
	}
	if sess.LastUsedAt == nil || time.Since(*sess.LastUsedAt) > time.Minute {
		_ = s.sessions.Touch(ctx, sess.ID)
	}

	// Support sessions: the grant must still be live; access is read-only.
	if identity.ActorType(sess.ActorType) == identity.ActorSupport {
		if sess.GrantID == nil || sess.TenantID == nil || s.grants == nil {
			return identity.Actor{}, ErrGrantInvalid
		}
		tenantID, err := s.grants.ActiveGrantTenant(ctx, *sess.GrantID)
		if err != nil {
			return identity.Actor{}, ErrGrantInvalid
		}
		t, err := s.tenants.ByID(ctx, tenantID)
		if err != nil {
			return identity.Actor{}, err
		}
		if t.Status == tenants.StatusSuspended {
			return identity.Actor{}, tenants.ErrTenantSuspended
		}
		return identity.Actor{
			Type:      identity.ActorSupport,
			ID:        sess.ActorID,
			SessionID: sess.ID,
			TenantID:  tenantID,
			Role:      "support",
			Access:    SupportAccess(),
		}, nil
	}

	acct, t, err := s.loadAccount(ctx, sess)
	if err != nil {
		return identity.Actor{}, err
	}
	if acct.Status != "active" || (acct.MemberStatus != "" && acct.MemberStatus != "active") {
		return identity.Actor{}, ErrAccountDisabled
	}
	if t != nil && t.Status == tenants.StatusSuspended {
		return identity.Actor{}, tenants.ErrTenantSuspended
	}
	actor := identity.Actor{
		Type:      identity.ActorType(sess.ActorType),
		ID:        acct.ID,
		SessionID: sess.ID,
		TenantID:  acct.TenantID,
		Role:      acct.Role,
		RoleID:    acct.RoleID,
	}
	if actor.Type == identity.ActorUser {
		if actor.Access, err = s.AccessFor(ctx, acct); err != nil {
			return identity.Actor{}, err
		}
	}
	return actor, nil
}

// AccessFor resolves a tenant account's access (empty for platform accounts).
func (s *Service) AccessFor(ctx context.Context, acct Account) (identity.Access, error) {
	if acct.TenantID == 0 || s.access == nil {
		return identity.Access{}, nil
	}
	return s.access.LoadAccess(ctx, acct.TenantID, acct.ID, acct.Role, acct.AllBranches)
}

// RevokeUserSessions signs a tenant user out everywhere (account disabled,
// password changed by an administrator).
func (s *Service) RevokeUserSessions(ctx context.Context, userID uint64) error {
	return s.sessions.RevokeAllForActor(ctx, string(identity.ActorUser), userID, 0)
}

// RevokeForTenantUser signs a member out of one tenant only. Implements
// users.SessionRevoker.
func (s *Service) RevokeForTenantUser(ctx context.Context, tenantID, userID uint64) error {
	return s.sessions.RevokeForTenantUser(ctx, tenantID, userID)
}

// Logout revokes the actor's current session.
func (s *Service) Logout(ctx context.Context, actor identity.Actor) error {
	return s.sessions.Revoke(ctx, actor.SessionID)
}

// Sessions lists the actor's live sessions, marking the current one.
func (s *Service) Sessions(ctx context.Context, actor identity.Actor) ([]Session, error) {
	out, err := s.sessions.ListForActor(ctx, string(actor.Type), actor.ID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	live := out[:0]
	for _, ss := range out {
		if ss.RevokedAt == nil && now.Before(ss.ExpiresAt) {
			live = append(live, ss)
		}
	}
	return live, nil
}

// RevokeSession ends one of the actor's own sessions by public id.
func (s *Service) RevokeSession(ctx context.Context, actor identity.Actor, publicID string) error {
	sess, err := s.sessions.ByPublicID(ctx, publicID)
	if db.IsNotFound(err) {
		return ErrSessionNotFound
	}
	if err != nil {
		return err
	}
	if sess.ActorType != string(actor.Type) || sess.ActorID != actor.ID {
		return ErrSessionNotFound // no cross-account visibility
	}
	return s.sessions.Revoke(ctx, sess.ID)
}

// RevokeAllForTenant implements tenants.SessionRevoker.
func (s *Service) RevokeAllForTenant(ctx context.Context, tenantID uint64) error {
	return s.sessions.RevokeAllForTenant(ctx, tenantID)
}

// RevokeAllForActor signs an account out everywhere (used after password change).
func (s *Service) RevokeAllForActor(ctx context.Context, actor identity.Actor, keepSession bool) error {
	var keep uint64
	if keepSession {
		keep = actor.SessionID
	}
	return s.sessions.RevokeAllForActor(ctx, string(actor.Type), actor.ID, keep)
}

// LoginHistory returns the actor's recent sign-in attempts.
func (s *Service) LoginHistory(ctx context.Context, actor identity.Actor) ([]LoginAttempt, error) {
	return s.history.ListForActor(ctx, string(actor.Type), actor.ID, 50)
}

// MyTenants lists the memberships a user can switch into (active only shown,
// suspended tenants are marked but rejected on switch).
func (s *Service) MyTenants(ctx context.Context, actor identity.Actor) ([]MembershipInfo, error) {
	if actor.Type != identity.ActorUser {
		return nil, nil
	}
	return s.tenant.MembershipsForUser(ctx, actor.ID)
}

// SwitchTenant moves the actor's session into another tenant they belong to
// (guide.md §5: explicit switch, never a request parameter).
func (s *Service) SwitchTenant(ctx context.Context, actor identity.Actor, slug string) (Account, *TenantInfo, error) {
	if actor.Type != identity.ActorUser {
		return Account{}, nil, httpx.ErrForbidden
	}
	t, err := s.tenants.BySlug(ctx, slug)
	if db.IsNotFound(err) {
		return Account{}, nil, ErrNotMember
	}
	if err != nil {
		return Account{}, nil, err
	}
	acct, err := s.tenant.ByID(ctx, t.ID, actor.ID)
	if db.IsNotFound(err) {
		return Account{}, nil, ErrNotMember
	}
	if err != nil {
		return Account{}, nil, err
	}
	if acct.Status != "active" || acct.MemberStatus != "active" {
		return Account{}, nil, ErrAccountDisabled
	}
	if t.Status == tenants.StatusSuspended {
		return Account{}, nil, tenants.ErrTenantSuspended
	}
	if err := s.sessions.UpdateTenant(ctx, actor.SessionID, t.ID); err != nil {
		return Account{}, nil, err
	}
	return acct, &t, nil
}

// OpenSupportSession issues a read-only session bound to a support-access
// grant. Implemented on auth so sessions stay owned here; supportaccess calls
// it when a grant is started.
func (s *Service) OpenSupportSession(ctx context.Context, grantID, platformUserID, tenantID uint64, expiresAt time.Time, meta RequestMeta) (string, error) {
	token, err := security.NewToken()
	if err != nil {
		return "", err
	}
	sess := Session{
		PublicID:    security.NewPublicID(),
		ActorType:   string(identity.ActorSupport),
		ActorID:     platformUserID,
		TenantID:    &tenantID,
		GrantID:     &grantID,
		TokenHash:   security.HashToken(token),
		MFAVerified: true,
		ExpiresAt:   expiresAt,
		IPAddress:   meta.IP,
		UserAgent:   meta.UserAgent,
	}
	if err := s.sessions.Create(ctx, &sess); err != nil {
		return "", err
	}
	return token, nil
}

// CloseSupportSession revokes a support session when its grant is revoked.
func (s *Service) CloseSupportSession(ctx context.Context, grantID uint64) error {
	return s.sessions.RevokeByGrant(ctx, grantID)
}

// Profile resolves the actor's account for the /me endpoint.
func (s *Service) Profile(ctx context.Context, actor identity.Actor) (Account, *TenantInfo, error) {
	switch actor.Type {
	case identity.ActorSupport:
		acct, err := s.platform.ByID(ctx, actor.ID)
		if err != nil {
			return Account{}, nil, err
		}
		acct.Role = "support"
		acct.TenantID = actor.TenantID
		t, err := s.tenants.ByID(ctx, actor.TenantID)
		if err != nil {
			return Account{}, nil, err
		}
		return acct, &t, nil
	case identity.ActorUser:
		acct, err := s.tenant.ByID(ctx, actor.TenantID, actor.ID)
		if err != nil {
			return Account{}, nil, err
		}
		t, err := s.tenants.ByID(ctx, actor.TenantID)
		if err != nil {
			return Account{}, nil, err
		}
		return acct, &t, nil
	default:
		acct, err := s.platform.ByID(ctx, actor.ID)
		return acct, nil, err
	}
}
