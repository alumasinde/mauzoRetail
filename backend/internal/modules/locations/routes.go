package locations

import (
	"github.com/go-chi/chi/v5"

	mw "mauzoretail/internal/core/middleware"
)

// TenantRoutes wires /t/locations.
func TenantRoutes(r chi.Router, h *Handler) {
	r.Route("/locations", func(r chi.Router) {
		r.With(mw.Can(PermLocationView)).Get("/", h.List)
		r.With(mw.Can(PermLocationManage)).Post("/", h.Create)
		r.With(mw.Can(PermLocationManage)).Patch("/{id}", h.Update)
	})
}
