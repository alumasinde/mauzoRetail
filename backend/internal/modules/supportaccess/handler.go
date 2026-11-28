package supportaccess

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
	"mauzoretail/internal/modules/auth"
)

// Handler exposes support-access endpoints.
type Handler struct {
	svc *Service
}

// NewHandler builds a Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// List handles GET /platform/support-access[?tenant=<id>].
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	var tenantID uint64
	if q := r.URL.Query().Get("tenant"); q != "" {
		var err error
		if tenantID, err = h.svc.TenantIDByPublicID(r.Context(), q); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
	}
	grants, err := h.svc.List(r.Context(), tenantID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]GrantResponse, 0, len(grants))
	for _, g := range grants {
		out = append(out, grantResponse(g))
	}
	httpx.OK(w, out)
}

// Create handles POST /platform/support-access.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	actor, _ := identity.ActorFrom(r.Context())
	var req CreateGrantRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	g, err := h.svc.Create(r.Context(), actor, req.TenantPublicID, req.Reason, req.Minutes)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, httpx.Envelope{Data: grantResponse(g)})
}

// Open handles POST /platform/support-access/{id}/open — issues the
// read-only tenant session token.
func (h *Handler) Open(w http.ResponseWriter, r *http.Request) {
	actor, _ := identity.ActorFrom(r.Context())
	token, g, err := h.svc.Open(r.Context(), actor, chi.URLParam(r, "id"), auth.RequestMeta{
		IP:        r.RemoteAddr,
		UserAgent: r.UserAgent(),
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, OpenResponse{Token: token, Grant: grantResponse(g)})
}

// Revoke handles DELETE /platform/support-access/{id}.
func (h *Handler) Revoke(w http.ResponseWriter, r *http.Request) {
	actor, _ := identity.ActorFrom(r.Context())
	if err := h.svc.Revoke(r.Context(), actor, chi.URLParam(r, "id")); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
