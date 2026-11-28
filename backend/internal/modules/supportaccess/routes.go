package supportaccess

import (
	"github.com/go-chi/chi/v5"

	mw "mauzoretail/internal/core/middleware"
)

// Routes wires platform support-access endpoints.
func Routes(r chi.Router, h *Handler) {
	r.Route("/support-access", func(r chi.Router) {
		r.With(mw.Can(PermSupportAccess)).Get("/", h.List)
		r.With(mw.Can(PermSupportAccess)).Post("/", h.Create)
		r.With(mw.Can(PermSupportAccess)).Post("/{id}/open", h.Open)
		r.With(mw.Can(PermSupportAccess)).Delete("/{id}", h.Revoke)
	})
}
