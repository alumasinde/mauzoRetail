package payments

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
	mw "mauzoretail/internal/core/middleware"
)

// Handler serves /t/payments.
type Handler struct {
	svc *Service
}

// NewHandler builds a Handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func actor(r *http.Request) (identity.Actor, bool) {
	return identity.ActorFrom(r.Context())
}

// MethodResponse is the API view of a tender.
type MethodResponse struct {
	Code              string `json:"code"`
	Kind              string `json:"kind"`
	Label             string `json:"label"`
	RequiresReference bool   `json:"requires_reference"`
	Enabled           bool   `json:"enabled"`
	SortOrder         int    `json:"sort_order"`
}

func methodResponse(m PaymentMethod) MethodResponse {
	return MethodResponse{Code: m.Code, Kind: m.Kind, Label: m.Label,
		RequiresReference: m.RequiresReference, Enabled: m.Enabled, SortOrder: m.SortOrder}
}

// PaymentResponse is the API view of a payment.
type PaymentResponse struct {
	ID          string       `json:"id"`
	MethodCode  string       `json:"method_code"`
	MethodKind  string       `json:"method_kind"`
	MethodLabel string       `json:"method_label"`
	Amount      string       `json:"amount"`
	Currency    string       `json:"currency"`
	Reference   *string      `json:"reference,omitempty"`
	Status      string       `json:"status"`
	PaidAt      time.Time    `json:"paid_at"`
	Note        *string      `json:"note,omitempty"`
	Allocated   string       `json:"allocated"`
	Unallocated string       `json:"unallocated"`
	Allocations []Allocation `json:"allocations"`
}

func payResponse(p Payment) PaymentResponse {
	out := PaymentResponse{
		ID: p.PublicID, MethodCode: p.MethodCode, MethodKind: p.MethodKind,
		MethodLabel: p.MethodLabel, Amount: p.Amount.String(), Currency: p.Currency,
		Reference: p.Reference, Status: p.Status, PaidAt: p.PaidAt, Note: p.Note,
	}
	unallocated := p.Amount
	for _, a := range p.Allocations {
		out.Allocations = append(out.Allocations, a)
		unallocated = unallocated.Sub(a.Amount)
	}
	out.Allocated = p.Amount.Sub(unallocated).String()
	out.Unallocated = unallocated.String()
	return out
}

// ListMethods handles GET /t/payments/methods.
func (h *Handler) ListMethods(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	rows, err := h.svc.Methods(r.Context(), a.TenantID, r.URL.Query().Get("enabled") == "1")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]MethodResponse, len(rows))
	for i, m := range rows {
		out[i] = methodResponse(m)
	}
	httpx.OK(w, out)
}

// UpsertMethod handles PUT /t/payments/methods.
func (h *Handler) UpsertMethod(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in MethodUpsert
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	m, err := h.svc.UpsertMethod(r.Context(), a, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, methodResponse(m))
}

// List handles GET /t/payments.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	pg := httpx.ParsePage(r)
	f := Filter{
		MethodCode: r.URL.Query().Get("method"),
		Status:     r.URL.Query().Get("status"),
	}
	rows, total, err := h.svc.List(r.Context(), a, f, pg)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]PaymentResponse, len(rows))
	for i, p := range rows {
		out[i] = payResponse(p)
	}
	httpx.List(w, out, pg.Meta(total))
}

// Collect handles POST /t/payments — records a customer payment allocated to
// open credit sales.
func (h *Handler) Collect(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in CollectRequest
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	p, err := h.svc.Collect(r.Context(), a, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.Created(w, payResponse(p))
}

// Get handles GET /t/payments/{id}.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	p, err := h.svc.Get(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, payResponse(p))
}

// Void handles POST /t/payments/{id}/void.
func (h *Handler) Void(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	p, err := h.svc.Void(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, payResponse(p))
}

// TenantRoutes mounts /t/payments.
func TenantRoutes(r chi.Router, h *Handler) {
	r.Route("/payments", func(r chi.Router) {
		r.With(mw.CanAny(PermView, "pos.use")).Get("/methods", h.ListMethods)
		r.With(mw.Can(PermMethodManage)).Put("/methods", h.UpsertMethod)
		r.With(mw.Can(PermView)).Get("/", h.List)
		r.With(mw.Can(PermCollect)).Post("/", h.Collect)
		r.With(mw.Can(PermView)).Get("/{id}", h.Get)
		r.With(mw.Can(PermVoid)).Post("/{id}/void", h.Void)
	})
}
