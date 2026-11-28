package approvals

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"mauzoretail/internal/core/audit"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
)

// Handler serves /t/approvals.
type Handler struct {
	svc   *Service
	audit *audit.Writer
}

// NewHandler builds a Handler.
func NewHandler(svc *Service, aw *audit.Writer) *Handler { return &Handler{svc: svc, audit: aw} }

// List handles GET /t/approvals?status=.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	a, _ := identity.ActorFrom(r.Context())
	rows, err := h.svc.List(r.Context(), a.TenantID, r.URL.Query().Get("status"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, map[string]any{"requests": rows})
}

// Policies handles GET /t/approvals/policies.
func (h *Handler) Policies(w http.ResponseWriter, r *http.Request) {
	a, _ := identity.ActorFrom(r.Context())
	rows, err := h.svc.ListPolicies(r.Context(), a.TenantID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, map[string]any{"policies": rows})
}

// SetPolicy handles PUT /t/approvals/policies.
func (h *Handler) SetPolicy(w http.ResponseWriter, r *http.Request) {
	var in PolicyInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if in.Action == "" || in.ApproverPermission == "" {
		httpx.WriteError(w, r, httpx.ErrValidation.WithDetails(map[string]any{
			"action": "required", "approver_permission": "required",
		}))
		return
	}
	a, _ := identity.ActorFrom(r.Context())
	if err := h.svc.SetPolicy(r.Context(), a.TenantID, in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	h.audit.Log(r.Context(), audit.FromRequest(r, audit.Entry{
		Action: PermPolicyManage, EntityType: "approval_policy", EntityID: in.Action,
		Data: map[string]any{"policy": in},
	}))
	httpx.OK(w, map[string]any{"ok": true})
}

// DeletePolicy handles DELETE /t/approvals/policies/{action}.
func (h *Handler) DeletePolicy(w http.ResponseWriter, r *http.Request) {
	a, _ := identity.ActorFrom(r.Context())
	action := chi.URLParam(r, "action")
	if err := h.svc.DeletePolicy(r.Context(), a.TenantID, action); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	h.audit.Log(r.Context(), audit.FromRequest(r, audit.Entry{
		Action: PermPolicyManage, EntityType: "approval_policy", EntityID: action,
	}))
	httpx.OK(w, map[string]any{"ok": true})
}

// decideRequest is the POST /t/approvals/{id}/decide body.
type decideRequest struct {
	Decision string `json:"decision"` // approved | rejected
	Note     string `json:"note"`
}

// Decide handles POST /t/approvals/{id}/decide.
func (h *Handler) Decide(w http.ResponseWriter, r *http.Request) {
	var in decideRequest
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if in.Decision != StatusApproved && in.Decision != StatusRejected {
		httpx.WriteError(w, r, httpx.ErrValidation.WithDetails(map[string]any{"decision": "approved|rejected"}))
		return
	}
	a, _ := identity.ActorFrom(r.Context())
	req, err := h.svc.Decide(r.Context(), a, chi.URLParam(r, "id"), in.Decision, in.Note)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	h.audit.Log(r.Context(), audit.FromRequest(r, audit.Entry{
		Action: PermRequestDecide, EntityType: "approval_request", EntityID: req.PublicID,
		Data: map[string]any{"decision": in.Decision, "action": req.Action},
	}))
	httpx.OK(w, req)
}
