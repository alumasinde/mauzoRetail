package locations

import (
	"context"
	"net/http"

	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
)

// BranchIDResolver maps a branch public id to its internal id — implemented
// by modules/branches.
type BranchIDResolver interface {
	BranchIDByPublicID(ctx context.Context, tenantID uint64, publicID string) (uint64, error)
}

// Handler is the locations HTTP boundary.
type Handler struct {
	svc    *Service
	branch BranchIDResolver
}

// NewHandler builds a Handler.
func NewHandler(svc *Service, branch BranchIDResolver) *Handler {
	return &Handler{svc: svc, branch: branch}
}

// List handles GET /t/locations.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	actor, _ := identity.ActorFrom(r.Context())
	locs, err := h.svc.List(r.Context(), actor.TenantID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]Response, 0, len(locs))
	for _, l := range locs {
		out = append(out, ToResponse(l))
	}
	httpx.OK(w, out)
}

// Create handles POST /t/locations.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	actor, _ := identity.ActorFrom(r.Context())
	var req CreateRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	branchID, err := h.branch.BranchIDByPublicID(r.Context(), actor.TenantID, req.BranchPublicID)
	if err != nil {
		httpx.WriteError(w, r, httpx.ErrValidation.WithDetails(map[string]any{"branch_id": "unknown"}))
		return
	}
	l, err := h.svc.Create(r.Context(), actor.TenantID, branchID, req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	resp := ToResponse(l)
	resp.BranchID = req.BranchPublicID
	httpx.Created(w, resp)
}

// Update handles PATCH /t/locations/{id}.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	actor, _ := identity.ActorFrom(r.Context())
	var req UpdateRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	l, err := h.svc.Update(r.Context(), actor.TenantID, r.PathValue("id"), req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, ToResponse(l))
}
