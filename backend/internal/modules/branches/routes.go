package branches

import (
	"github.com/go-chi/chi/v5"

	mw "mauzoretail/internal/core/middleware"
)

// TenantRoutes wires /t/branches.
// /accessible needs no permission: every employee may see the branches they
// work in (the back-office branch picker).
func TenantRoutes(r chi.Router, h *Handler) {
	// Reference data, not branch-scoped: GET /t/counties.
	r.Get("/counties", h.Counties)
	r.Route("/branches", func(r chi.Router) {
		r.With(mw.Can(PermBranchView)).Get("/", h.List)
		r.Get("/accessible", h.Accessible)
		r.With(mw.Can(PermBranchManage)).Post("/", h.Create)
		r.With(mw.Can(PermBranchManage)).Patch("/{id}", h.Update)
	})
	r.Route("/branch-groups", func(r chi.Router) {
		r.With(mw.Can(PermBranchView)).Get("/", h.ListGroups)
		r.With(mw.Can(PermBranchManage)).Post("/", h.CreateGroup)
		r.With(mw.Can(PermBranchManage)).Patch("/{id}", h.UpdateGroup)
		r.With(mw.Can(PermBranchManage)).Delete("/{id}", h.DeleteGroup)
	})
}
