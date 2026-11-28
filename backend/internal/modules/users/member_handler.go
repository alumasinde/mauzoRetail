package users

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"mauzoretail/internal/core/audit"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
)

// MemberHandler exposes staff (membership + invitation) endpoints in the
// tenant context, plus the public invite preview/accept.
type MemberHandler struct {
	svc        *MemberService
	audit      *audit.Writer
	tenantName func(ctx context.Context, id uint64) (string, error)
}

// NewMemberHandler builds a MemberHandler. tenantName resolves a tenant's
// display name for the invite preview (implemented by modules/tenants).
func NewMemberHandler(svc *MemberService, audit *audit.Writer, tenantName func(ctx context.Context, id uint64) (string, error)) *MemberHandler {
	return &MemberHandler{svc: svc, audit: audit, tenantName: tenantName}
}

// List handles GET /t/users.
func (h *MemberHandler) List(w http.ResponseWriter, r *http.Request) {
	actor, _ := identity.ActorFrom(r.Context())
	p := httpx.ParsePage(r)
	ms, total, err := h.svc.ListMembers(r.Context(), actor.TenantID, p.Query, p)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]MemberResponse, len(ms))
	for i, m := range ms {
		out[i] = toMemberResponse(m)
	}
	httpx.List(w, out, p.Meta(total))
}

// ListInvitations handles GET /t/users/invitations.
func (h *MemberHandler) ListInvitations(w http.ResponseWriter, r *http.Request) {
	actor, _ := identity.ActorFrom(r.Context())
	p := httpx.ParsePage(r)
	invs, total, err := h.svc.ListInvitations(r.Context(), actor.TenantID, p)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]InvitationResponse, len(invs))
	for i, inv := range invs {
		out[i] = toInvitationResponse(inv)
	}
	httpx.List(w, out, p.Meta(total))
}

// Invite handles POST /t/users/invitations.
func (h *MemberHandler) Invite(w http.ResponseWriter, r *http.Request) {
	var req InviteRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	actor, _ := identity.ActorFrom(r.Context())
	tenantName, _ := h.tenantName(r.Context(), actor.TenantID)
	inv, err := h.svc.Invite(r.Context(), actor.TenantID,
		InvitationActor{UserID: actor.ID, TenantName: tenantName}, req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	h.audit.Log(r.Context(), audit.FromRequest(r, audit.Entry{
		Action:     "users.user.manage",
		EntityType: "invitation",
		EntityID:   inv.PublicID,
		Data:       map[string]any{"email": inv.Email, "role": inv.Role},
	}))
	httpx.Created(w, toInvitationResponse(*inv))
}

// RevokeInvitation handles DELETE /t/users/invitations/{id}.
func (h *MemberHandler) RevokeInvitation(w http.ResponseWriter, r *http.Request) {
	actor, _ := identity.ActorFrom(r.Context())
	pid := chi.URLParam(r, "id")
	if err := h.svc.RevokeInvitation(r.Context(), actor.TenantID, pid); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	h.audit.Log(r.Context(), audit.FromRequest(r, audit.Entry{
		Action: "users.user.manage", EntityType: "invitation", EntityID: pid,
	}))
	httpx.NoContent(w)
}

// SetRole handles PATCH /t/users/{id}/role.
func (h *MemberHandler) SetRole(w http.ResponseWriter, r *http.Request) {
	var req SetMemberRoleRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	actor, _ := identity.ActorFrom(r.Context())
	pid := chi.URLParam(r, "id")
	m, err := h.svc.SetMemberRole(r.Context(), actor.TenantID, pid, actor.ID, req.Role)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	h.audit.Log(r.Context(), audit.FromRequest(r, audit.Entry{
		Action:     "users.user.manage",
		EntityType: "membership",
		EntityID:   pid,
		Data:       map[string]any{"role": req.Role},
	}))
	httpx.OK(w, memberOnlyResponse(m))
}

// SetStatus handles POST /t/users/{id}/disable and /enable.
func (h *MemberHandler) SetStatus(status string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, _ := identity.ActorFrom(r.Context())
		pid := chi.URLParam(r, "id")
		m, err := h.svc.SetMemberStatus(r.Context(), actor.TenantID, pid, actor.ID, status)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		h.audit.Log(r.Context(), audit.FromRequest(r, audit.Entry{
			Action:     "users.user.manage",
			EntityType: "membership",
			EntityID:   pid,
			Data:       map[string]any{"status": status},
		}))
		httpx.OK(w, memberOnlyResponse(m))
	}
}

// SetAccess handles PATCH /t/users/{id}/access — a member's branch scope.
func (h *MemberHandler) SetAccess(w http.ResponseWriter, r *http.Request) {
	var req MemberAccessRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	actor, _ := identity.ActorFrom(r.Context())
	pid := chi.URLParam(r, "id")
	m, err := h.svc.SetMemberAccess(r.Context(), actor.TenantID, pid, actor.ID, req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	h.audit.Log(r.Context(), audit.FromRequest(r, audit.Entry{
		Action:     "users.user.manage",
		EntityType: "membership",
		EntityID:   pid,
		Data:       map[string]any{"all_branches": req.AllBranches, "branch_ids": req.BranchIDs},
	}))
	httpx.OK(w, memberOnlyResponse(m))
}

// memberOnlyResponse renders a bare membership (after role/status/access change).
func memberOnlyResponse(m Membership) map[string]any {
	return map[string]any{"role": m.Role, "status": m.Status, "all_branches": m.AllBranches}
}

// PreviewInvite handles GET /t/auth/invitations/{token} (public).
func (h *MemberHandler) PreviewInvite(w http.ResponseWriter, r *http.Request) {
	pv, err := h.svc.PreviewInvitation(r.Context(), chi.URLParam(r, "token"), h.tenantName)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, InvitePreviewResponse{
		Email:  pv.Email,
		Name:   pv.FirstName + " " + pv.LastName,
		Role:   pv.Role,
		Tenant: pv.TenantName,
	})
}

// AcceptInvite handles POST /t/auth/invitations/accept (public).
func (h *MemberHandler) AcceptInvite(w http.ResponseWriter, r *http.Request) {
	var req AcceptInviteRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if _, err := h.svc.AcceptInvitation(r.Context(), req.Token, req.Password); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	h.audit.Log(r.Context(), audit.Entry{Action: "users.invitation.accept"})
	httpx.NoContent(w)
}
