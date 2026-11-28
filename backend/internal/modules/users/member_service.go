// Package users holds platform operators and tenant staff. Platform users get
// full CRUD here; tenant staff are memberships (user ↔ tenant link) managed
// through invitations, role and status changes.
package users

import (
	"context"
	"fmt"
	netmail "net/mail"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"mauzoretail/internal/core/authz"
	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/mail"
	"mauzoretail/internal/core/security"
	"mauzoretail/pkg/names"
)

// inviteTTL is how long an invitation link stays redeemable.
const inviteTTL = 72 * time.Hour

// SessionRevoker drops a user's sessions inside one tenant. Implemented by
// modules/auth so disabling a member signs them out of that business only.
type SessionRevoker interface {
	RevokeForTenantUser(ctx context.Context, tenantID, userID uint64) error
}

// RoleChecker resolves a tenant role code (modules/roles).
type RoleChecker interface {
	RoleIDByCode(ctx context.Context, tenantID uint64, code string) (uint64, error)
}

// AccessInvalidator drops a member's cached branch access (modules/roles).
type AccessInvalidator interface {
	InvalidateUser(userID uint64)
}

// BranchSource resolves branch and group public ids within a tenant
// (modules/branches).
type BranchSource interface {
	BranchByPublicID(ctx context.Context, tenantID uint64, publicID string) (uint64, error)
	GroupIDByPublicID(ctx context.Context, tenantID uint64, publicID string) (uint64, error)
}

// MemberService owns tenant staff business rules: memberships and invitations.
type MemberService struct {
	conn     *sqlx.DB
	users    *UserRepo
	members  *MembershipRepo
	invites  *InvitationRepo
	revoker  SessionRevoker
	mailer   mail.Mailer
	params   security.Argon2Params
	appName  string
	webURL   string
	roles    RoleChecker
	access   AccessInvalidator
	branches BranchSource
}

// MemberDeps bundles what MemberService needs.
type MemberDeps struct {
	Users   *UserRepo
	Members *MembershipRepo
	Invites *InvitationRepo
	Revoker SessionRevoker
	Mailer  mail.Mailer
	Params  security.Argon2Params
	AppName string
	WebURL  string
}

// NewMemberService builds a MemberService.
func NewMemberService(conn *sqlx.DB, deps MemberDeps) *MemberService {
	return &MemberService{
		conn: conn, users: deps.Users, members: deps.Members, invites: deps.Invites,
		revoker: deps.Revoker, mailer: deps.Mailer, params: deps.Params,
		appName: deps.AppName, webURL: deps.WebURL,
	}
}

// SetRBAC wires the roles/branch collaborators — the container builds members
// before the RBAC services, so they arrive via this setter.
func (s *MemberService) SetRBAC(roles RoleChecker, access AccessInvalidator, br BranchSource) {
	s.roles, s.access, s.branches = roles, access, br
}

// ListMembers returns the tenant's staff page with each member's branch ids
// filled for scoped members.
func (s *MemberService) ListMembers(ctx context.Context, tenantID uint64, query string, p httpx.Page) ([]MemberView, int, error) {
	list, total, err := s.members.ListMembers(ctx, tenantID, query, p)
	if err != nil {
		return nil, 0, err
	}
	scoped, err := s.members.BranchAccess(ctx, tenantID)
	if err != nil {
		return nil, 0, err
	}
	groups, err := s.members.GroupAccess(ctx, tenantID)
	if err != nil {
		return nil, 0, err
	}
	for i := range list {
		list[i].BranchIDs = scoped[list[i].UserID]
		list[i].GroupIDs = groups[list[i].UserID]
	}
	return list, total, nil
}

// ListInvitations returns the tenant's invitations page.
func (s *MemberService) ListInvitations(ctx context.Context, tenantID uint64, p httpx.Page) ([]Invitation, int, error) {
	return s.invites.ListForTenant(ctx, tenantID, p)
}

// validAssignableRole guards role codes on invitations and role changes. Owner
// is never assignable — the founding owner membership is created at
// onboarding (Phase 2), not invited.
// validAssignableRole reports whether code is a real tenant role and may be
// handed out — the locked owner role is created once at onboarding.
func (s *MemberService) validAssignableRole(ctx context.Context, tenantID uint64, code string) bool {
	if code == authz.RoleOwner {
		return false
	}
	if s.roles == nil {
		_, ok := authz.Template(code)
		return ok
	}
	_, err := s.roles.RoleIDByCode(ctx, tenantID, code)
	return err == nil
}

// Invite creates a pending invitation and emails the link. The target must not
// already be a member or hold a live invite.
func (s *MemberService) Invite(ctx context.Context, tenantID uint64, inviter InvitationActor, req InviteRequest) (*Invitation, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if _, err := netmail.ParseAddress(email); err != nil {
		return nil, ErrInvalidEmail
	}
	if !s.validAssignableRole(ctx, tenantID, req.Role) {
		return nil, ErrInvalidRole
	}
	pn, err := names.Normalise(req.FirstName, req.MiddleName, req.LastName)
	if err != nil {
		return nil, ErrNameRequired
	}
	// Existing user → must not already be a member of this tenant.
	if u, err := s.users.ByEmail(ctx, email); err == nil {
		if _, mErr := s.members.Get(ctx, tenantID, u.ID); mErr == nil {
			return nil, ErrAlreadyMember
		} else if !db.IsNotFound(mErr) {
			return nil, mErr
		}
	} else if !db.IsNotFound(err) {
		return nil, err
	}
	if pending, err := s.invites.HasPendingForEmail(ctx, tenantID, email); err != nil {
		return nil, err
	} else if pending {
		return nil, ErrInvitePending
	}
	token, err := security.NewToken()
	if err != nil {
		return nil, err
	}
	var middle *string
	if pn.Middle != "" {
		middle = &pn.Middle
	}
	inv := &Invitation{
		TenantID:   tenantID,
		PublicID:   security.NewPublicID(),
		Email:      email,
		FirstName:  pn.First,
		MiddleName: middle,
		LastName:   pn.Last,
		Role:       req.Role,
		TokenHash:  security.HashToken(token),
		InvitedBy:  inviter.UserID,
		ExpiresAt:  time.Now().Add(inviteTTL),
	}
	if err := s.invites.Create(ctx, inv); err != nil {
		return nil, err
	}
	link := fmt.Sprintf("%s/accept-invite?token=%s", s.webURL, token)
	body := fmt.Sprintf("You were invited to join %s as %s on %s.\n\n%s\n\nThe link expires in 72 hours.",
		inviter.TenantName, req.Role, s.appName, link)
	if err := s.mailer.Send(ctx, email, s.appName+" invitation", body); err != nil {
		return nil, fmt.Errorf("send invite mail: %w", err)
	}
	return inv, nil
}

// RevokeInvitation cancels a pending invite.
func (s *MemberService) RevokeInvitation(ctx context.Context, tenantID uint64, publicID string) error {
	inv, err := s.invites.ByPublicID(ctx, tenantID, publicID)
	if db.IsNotFound(err) {
		return ErrInvitationNotFound
	}
	if err != nil {
		return err
	}
	if inv.AcceptedAt != nil || inv.RevokedAt != nil {
		return ErrInvitationNotFound
	}
	return s.invites.Revoke(ctx, inv.ID, time.Now())
}

// InvitePreview is the public view of an invitation (accept page).
type InvitePreview struct {
	Email      string
	FirstName  string
	LastName   string
	Role       string
	TenantName string
}

// PreviewInvitation shows who the invite is for without revealing the tenant id.
func (s *MemberService) PreviewInvitation(ctx context.Context, token string, tenantName func(ctx context.Context, tenantID uint64) (string, error)) (InvitePreview, error) {
	inv, err := s.liveInvitation(ctx, token)
	if err != nil {
		return InvitePreview{}, err
	}
	name, err := tenantName(ctx, inv.TenantID)
	if err != nil {
		return InvitePreview{}, err
	}
	return InvitePreview{Email: inv.Email, FirstName: inv.FirstName, LastName: inv.LastName,
		Role: inv.Role, TenantName: name}, nil
}

// AcceptInvitation redeems an invite token: creates or reuses the user, adds
// the membership, consumes the invite — all in one transaction.
func (s *MemberService) AcceptInvitation(ctx context.Context, token, password string) (Membership, error) {
	if len(password) < minPasswordLen {
		return Membership{}, ErrWeakPassword
	}
	inv, err := s.liveInvitation(ctx, token)
	if err != nil {
		return Membership{}, err
	}
	hash, err := s.params.HashPassword(password)
	if err != nil {
		return Membership{}, err
	}
	var out Membership
	err = db.WithTx(ctx, s.conn, func(tx *sqlx.Tx) error {
		users := &UserRepo{db: tx}
		members := &MembershipRepo{db: tx}
		invites := &InvitationRepo{db: tx}

		var u User
		u, err = users.ByEmail(ctx, inv.Email)
		switch {
		case db.IsNotFound(err):
			// New person: account created with the invite's name.
			u = User{
				PublicID:   security.NewPublicID(),
				FirstName:  inv.FirstName,
				MiddleName: inv.MiddleName,
				LastName:   inv.LastName,
				Email:      inv.Email,
				Status:     StatusActive,
			}
			if err = users.Create(ctx, &u); err != nil {
				return err
			}
		case err != nil:
			return err
		case u.Status != StatusActive:
			return ErrAccountDisabled
		}
		// Existing user keeps their own password; a new one sets it now.
		if u.PasswordHash == nil {
			if err = users.SetPassword(ctx, u.ID, &hash); err != nil {
				return err
			}
		}
		m := Membership{
			TenantID:    inv.TenantID,
			UserID:      u.ID,
			Role:        inv.Role,
			AllBranches: true,
			Status:      StatusActive,
			InvitedBy:   &inv.InvitedBy,
		}
		now := time.Now()
		m.JoinedAt = &now
		if err = members.Create(ctx, &m); err != nil {
			if db.IsDuplicate(err) {
				return ErrAlreadyMember
			}
			return err
		}
		ok, err := invites.MarkAccepted(ctx, inv.ID, u.ID, now)
		if err != nil {
			return err
		}
		if !ok {
			return ErrInvitationInvalid
		}
		out = m
		return nil
	})
	return out, err
}

// liveInvitation loads a pending, unexpired invite by raw token.
func (s *MemberService) liveInvitation(ctx context.Context, token string) (Invitation, error) {
	inv, err := s.invites.ByTokenHash(ctx, security.HashToken(token))
	if db.IsNotFound(err) {
		return Invitation{}, ErrInvitationInvalid
	}
	if err != nil {
		return Invitation{}, err
	}
	if inv.AcceptedAt != nil || inv.RevokedAt != nil || time.Now().After(inv.ExpiresAt) {
		return Invitation{}, ErrInvitationInvalid
	}
	return inv, nil
}

// SetMemberRole changes a membership's role template, keyed on the member's
// user public id. Owner memberships and the owner role are untouchable; the
// actor may not edit themselves.
func (s *MemberService) SetMemberRole(ctx context.Context, tenantID uint64, userPublicID string, actorUserID uint64, role string) (Membership, error) {
	if !s.validAssignableRole(ctx, tenantID, role) {
		return Membership{}, ErrInvalidRole
	}
	m, err := s.members.ByUserPublicID(ctx, tenantID, userPublicID)
	if db.IsNotFound(err) {
		return Membership{}, ErrMemberNotFound
	}
	if err != nil {
		return Membership{}, err
	}
	if m.UserID == actorUserID {
		return Membership{}, ErrSelfChange
	}
	if m.IsOwner {
		return Membership{}, ErrLastOwner // owner role is fixed at onboarding
	}
	if err := s.members.SetRole(ctx, m.ID, role); err != nil {
		return Membership{}, err
	}
	return s.members.ByID(ctx, m.ID)
}

// SetMemberStatus disables or re-enables a membership (keyed on user public
// id). Disabling revokes the member's sessions in this tenant. The last
// active owner is protected.
func (s *MemberService) SetMemberStatus(ctx context.Context, tenantID uint64, userPublicID string, actorUserID uint64, status string) (Membership, error) {
	m, err := s.members.ByUserPublicID(ctx, tenantID, userPublicID)
	if db.IsNotFound(err) {
		return Membership{}, ErrMemberNotFound
	}
	if err != nil {
		return Membership{}, err
	}
	if m.UserID == actorUserID {
		return Membership{}, ErrSelfChange
	}
	switch status {
	case StatusDisabled:
		if m.Status == StatusDisabled {
			return Membership{}, ErrAlreadyDisabled
		}
		if m.IsOwner {
			if n, err := s.members.CountActiveOwners(ctx, tenantID); err != nil {
				return Membership{}, err
			} else if n <= 1 {
				return Membership{}, ErrLastOwner
			}
		}
	case StatusActive:
		if m.Status == StatusActive {
			return Membership{}, ErrAlreadyEnabled
		}
	default:
		return Membership{}, httpx.ErrValidation.WithDetails(map[string]any{"status": "active|disabled"})
	}
	if err := s.members.SetStatus(ctx, m.ID, status); err != nil {
		return Membership{}, err
	}
	if status == StatusDisabled && s.revoker != nil {
		if err := s.revoker.RevokeForTenantUser(ctx, tenantID, m.UserID); err != nil {
			return Membership{}, err
		}
	}
	return s.members.ByID(ctx, m.ID)
}

// MemberAccessRequest is the branch-scope update for a member.
type MemberAccessRequest struct {
	AllBranches bool     `json:"all_branches"`
	BranchIDs   []string `json:"branch_ids"` // branch public ids when AllBranches is false
	GroupIDs    []string `json:"group_ids"`  // branch-group public ids
}

// SetMemberAccess updates a member's branch scope: all branches, or an
// explicit list resolved from public ids. The member's cached access is
// invalidated so the change applies on their next request.
func (s *MemberService) SetMemberAccess(ctx context.Context, tenantID uint64, userPublicID string, _ uint64, req MemberAccessRequest) (Membership, error) {
	m, err := s.members.ByUserPublicID(ctx, tenantID, userPublicID)
	if db.IsNotFound(err) {
		return Membership{}, ErrMemberNotFound
	}
	if err != nil {
		return Membership{}, err
	}
	ids := []uint64{}
	gids := []uint64{}
	if !req.AllBranches {
		if s.branches == nil {
			return Membership{}, httpx.ErrValidation.WithDetails(map[string]any{"all_branches": "required"})
		}
		if len(req.BranchIDs) == 0 && len(req.GroupIDs) == 0 {
			return Membership{}, httpx.ErrValidation.WithDetails(map[string]any{"branch_ids": "branch_ids or group_ids required when all_branches is false"})
		}
		seen := map[uint64]bool{}
		for _, pid := range req.BranchIDs {
			id, err := s.branches.BranchByPublicID(ctx, tenantID, pid)
			if err != nil {
				return Membership{}, httpx.ErrValidation.WithDetails(map[string]any{"branch_ids": "unknown branch " + pid})
			}
			if seen[id] {
				continue
			}
			seen[id] = true
			ids = append(ids, id)
		}
		for _, pid := range req.GroupIDs {
			id, err := s.branches.GroupIDByPublicID(ctx, tenantID, pid)
			if err != nil {
				return Membership{}, httpx.ErrValidation.WithDetails(map[string]any{"group_ids": "unknown group " + pid})
			}
			if seen[id] {
				continue
			}
			seen[id] = true
			gids = append(gids, id)
		}
	}
	if err := s.members.SetAllBranches(ctx, m.ID, req.AllBranches); err != nil {
		return Membership{}, err
	}
	if err := s.members.SetBranches(ctx, tenantID, m.UserID, ids); err != nil {
		return Membership{}, err
	}
	if err := s.members.SetGroups(ctx, tenantID, m.UserID, gids); err != nil {
		return Membership{}, err
	}
	if s.access != nil {
		s.access.InvalidateUser(m.UserID)
	}
	return s.members.ByID(ctx, m.ID)
}

// MembershipOf loads the actor's membership in the tenant (actor checks).
func (s *MemberService) MembershipOf(ctx context.Context, tenantID, userID uint64) (Membership, error) {
	return s.members.Get(ctx, tenantID, userID)
}

// InvitationActor is the inviting member (from the request actor).
type InvitationActor struct {
	UserID     uint64
	TenantName string
}
