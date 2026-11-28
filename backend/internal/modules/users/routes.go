package users

import (
	"github.com/go-chi/chi/v5"

	mw "mauzoretail/internal/core/middleware"
)

// PlatformRoutes wires platform-operator management endpoints.
func PlatformRoutes(r chi.Router, h *PlatformUserHandler) {
	r.Route("/users", func(r chi.Router) {
		r.With(mw.Can(PermStaffManage)).Get("/", h.List)
		r.With(mw.Can(PermStaffManage)).Post("/", h.Create)
		r.With(mw.Can(PermStaffManage)).Get("/{id}", h.Get)
		r.With(mw.Can(PermStaffManage)).Patch("/{id}", h.Update)
		r.With(mw.Can(PermStaffManage)).Post("/{id}/disable", h.Disable)
		r.With(mw.Can(PermStaffManage)).Post("/{id}/enable", h.Enable)
		r.With(mw.Can(PermStaffManage)).Post("/{id}/password", h.SetPassword)
	})
}

// TenantRoutes wires staff (membership + invitation) endpoints.
func TenantRoutes(r chi.Router, h *MemberHandler) {
	r.Route("/users", func(r chi.Router) {
		r.With(mw.Can(PermUserView)).Get("/", h.List)
		r.With(mw.Can(PermUserView)).Get("/invitations", h.ListInvitations)
		r.With(mw.Can(PermUserManage)).Post("/invitations", h.Invite)
		r.With(mw.Can(PermUserManage)).Delete("/invitations/{id}", h.RevokeInvitation)
		r.With(mw.Can(PermUserManage)).Patch("/{id}/role", h.SetRole)
		r.With(mw.Can(PermUserManage)).Patch("/{id}/access", h.SetAccess)
		r.With(mw.Can(PermUserManage)).Post("/{id}/disable", h.SetStatus(StatusDisabled))
		r.With(mw.Can(PermUserManage)).Post("/{id}/enable", h.SetStatus(StatusActive))
	})
}

// PublicTenantRoutes wires the public invite preview/accept (no session).
func PublicTenantRoutes(r chi.Router, h *MemberHandler) {
	r.Get("/auth/invitations/{token}", h.PreviewInvite)
	r.Post("/auth/invitations/accept", h.AcceptInvite)
}
