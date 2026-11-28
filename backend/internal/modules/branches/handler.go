package branches

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
)

// Handler serves /t/branches endpoints.
type Handler struct {
	svc *Service
}

// NewHandler builds a Handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// List handles GET /t/branches.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	actor, ok := identity.ActorFrom(r.Context())
	if !ok || actor.TenantID == 0 {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	rows, err := h.svc.List(r.Context(), actor.TenantID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]Response, 0, len(rows))
	for _, b := range rows {
		if actor.CanAccessBranch(b.ID) { // branch-restricted users see their branches only
			out = append(out, ToResponse(b))
		}
	}
	httpx.OK(w, out)
}

// Accessible handles GET /t/branches/accessible: the active branches the
// caller may work in, for the branch picker.
func (h *Handler) Accessible(w http.ResponseWriter, r *http.Request) {
	actor, ok := identity.ActorFrom(r.Context())
	if !ok || actor.TenantID == 0 {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	rows, err := h.svc.List(r.Context(), actor.TenantID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]Response, 0, len(rows))
	for _, b := range rows {
		if b.Status == StatusActive && actor.CanAccessBranch(b.ID) {
			out = append(out, ToResponse(b))
		}
	}
	httpx.OK(w, out)
}

// Create handles POST /t/branches.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	actor, ok := identity.ActorFrom(r.Context())
	if !ok || actor.TenantID == 0 {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var req CreateRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	b, err := h.svc.Create(r.Context(), actor.TenantID, req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.Created(w, ToResponse(b))
}

// Update handles PATCH /t/branches/{id}.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	actor, ok := identity.ActorFrom(r.Context())
	if !ok || actor.TenantID == 0 {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var req UpdateRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	b, err := h.svc.Update(r.Context(), actor.TenantID, chi.URLParam(r, "id"), req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, ToResponse(b))
}

// ListGroups handles GET /t/branch-groups.
func (h *Handler) ListGroups(w http.ResponseWriter, r *http.Request) {
	a, _ := identity.ActorFrom(r.Context())
	out, err := h.svc.ListGroups(r.Context(), a.TenantID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, out)
}

// CreateGroup handles POST /t/branch-groups.
func (h *Handler) CreateGroup(w http.ResponseWriter, r *http.Request) {
	var in GroupInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	a, _ := identity.ActorFrom(r.Context())
	out, err := h.svc.CreateGroup(r.Context(), a.TenantID, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, out)
}

// UpdateGroup handles PATCH /t/branch-groups/{id}.
func (h *Handler) UpdateGroup(w http.ResponseWriter, r *http.Request) {
	var in GroupInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	a, _ := identity.ActorFrom(r.Context())
	out, err := h.svc.UpdateGroup(r.Context(), a.TenantID, chi.URLParam(r, "id"), in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, out)
}

// DeleteGroup handles DELETE /t/branch-groups/{id}.
func (h *Handler) DeleteGroup(w http.ResponseWriter, r *http.Request) {
	a, _ := identity.ActorFrom(r.Context())
	if err := h.svc.DeleteGroup(r.Context(), a.TenantID, chi.URLParam(r, "id")); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
