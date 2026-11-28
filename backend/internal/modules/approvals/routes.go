package approvals

import (
	"github.com/go-chi/chi/v5"

	mw "mauzoretail/internal/core/middleware"
)

// TenantRoutes wires /t/approvals.
func TenantRoutes(r chi.Router, h *Handler) {
	r.Route("/approvals", func(r chi.Router) {
		r.With(mw.Can(PermRequestView)).Get("/", h.List)
		r.With(mw.Can(PermRequestDecide)).Post("/{id}/decide", h.Decide)
		r.With(mw.Can(PermPolicyManage)).Get("/policies", h.Policies)
		r.With(mw.Can(PermPolicyManage)).Put("/policies", h.SetPolicy)
		r.With(mw.Can(PermPolicyManage)).Delete("/policies/{action}", h.DeletePolicy)
	})
}
