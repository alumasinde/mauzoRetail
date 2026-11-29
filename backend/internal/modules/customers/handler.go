package customers

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
	mw "mauzoretail/internal/core/middleware"
)

// Handler serves /t/customers.
type Handler struct {
	svc *Service
	// outstanding derives the customer's open balance (payments supplies it —
	// set post-construction to avoid a module dependency).
	outstanding func(ctx context.Context, tenantID, customerID uint64) (string, error)
	// Derived reads supplied by payments/sales post-construction.
	statement   func(ctx context.Context, tenantID, customerID uint64, from, to string) (any, error)
	receivables func(ctx context.Context, tenantID uint64) (any, error)
	history     func(ctx context.Context, tenantID, customerID uint64) (any, error)
}

// NewHandler builds a Handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// SetOutstanding links the payments-derived balance for the detail read.
func (h *Handler) SetOutstanding(fn func(ctx context.Context, tenantID, customerID uint64) (string, error)) {
	h.outstanding = fn
}

// SetStatement links the account-statement derivation (payments).
func (h *Handler) SetStatement(fn func(ctx context.Context, tenantID, customerID uint64, from, to string) (any, error)) {
	h.statement = fn
}

// SetReceivables links the aging report derivation (payments).
func (h *Handler) SetReceivables(fn func(ctx context.Context, tenantID uint64) (any, error)) {
	h.receivables = fn
}

// SetHistory links the purchase-history derivation (sales).
func (h *Handler) SetHistory(fn func(ctx context.Context, tenantID, customerID uint64) (any, error)) {
	h.history = fn
}

func actor(r *http.Request) (identity.Actor, bool) {
	return identity.ActorFrom(r.Context())
}

// List handles GET /t/customers?q=&all=.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	pg := httpx.ParsePage(r)
	rows, total, err := h.svc.List(r.Context(), a,
		r.URL.Query().Get("q"), r.URL.Query().Get("all") == "1", pg)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]Response, len(rows))
	for i, c := range rows {
		out[i] = ToResponse(c)
	}
	httpx.List(w, out, pg.Meta(total))
}

// Create handles POST /t/customers.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in Upsert
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	c, err := h.svc.Create(r.Context(), a, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.Created(w, ToResponse(c))
}

// Get handles GET /t/customers/{id}.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	c, err := h.svc.Get(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := ToResponse(c)
	if h.outstanding != nil {
		if bal, err := h.outstanding(r.Context(), a.TenantID, c.ID); err == nil {
			out.Outstanding = bal
		}
	}
	httpx.OK(w, out)
}

// Update handles PATCH /t/customers/{id}.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in Upsert
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	c, err := h.svc.Update(r.Context(), a, chi.URLParam(r, "id"), in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, ToResponse(c))
}

// Archive handles DELETE /t/customers/{id}.
func (h *Handler) Archive(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	if err := h.svc.Archive(r.Context(), a, chi.URLParam(r, "id")); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, map[string]string{"status": "archived"})
}

// ---- groups --------------------------------------------------------------

// ListGroups handles GET /t/customers/groups?all=.
func (h *Handler) ListGroups(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	rows, err := h.svc.ListGroups(r.Context(), a, r.URL.Query().Get("all") == "1")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]GroupResponse, len(rows))
	for i, g := range rows {
		out[i] = groupResponse(g)
	}
	httpx.List(w, out, httpx.Page{}.Meta(len(out)))
}

// CreateGroup handles POST /t/customers/groups.
func (h *Handler) CreateGroup(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in GroupUpsert
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	g, err := h.svc.CreateGroup(r.Context(), a, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.Created(w, groupResponse(g))
}

// UpdateGroup handles PATCH /t/customers/groups/{id}.
func (h *Handler) UpdateGroup(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in GroupUpsert
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	g, err := h.svc.UpdateGroup(r.Context(), a, chi.URLParam(r, "id"), in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, groupResponse(g))
}

// ArchiveGroup handles DELETE /t/customers/groups/{id}.
func (h *Handler) ArchiveGroup(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	if err := h.svc.ArchiveGroup(r.Context(), a, chi.URLParam(r, "id")); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, map[string]string{"status": "archived"})
}

// ListPrices handles GET /t/customers/groups/{id}/prices.
func (h *Handler) ListPrices(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	rows, err := h.svc.ListPrices(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, rows)
}

// ReplacePrices handles PUT /t/customers/groups/{id}/prices (full list write).
func (h *Handler) ReplacePrices(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in []GroupPriceRow
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rows, err := h.svc.ReplacePrices(r.Context(), a, chi.URLParam(r, "id"), in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, rows)
}

// ---- credit ledger --------------------------------------------------------

// Adjust handles POST /t/customers/{id}/adjust.
func (h *Handler) Adjust(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in struct {
		Kind   string `json:"kind"`
		Amount string `json:"amount"`
		Reason string `json:"reason"`
	}
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	adj, err := h.svc.Adjust(r.Context(), a, chi.URLParam(r, "id"), in.Kind, in.Amount, in.Reason)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.Created(w, adj)
}

// Adjustments handles GET /t/customers/{id}/adjustments.
func (h *Handler) Adjustments(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	rows, err := h.svc.Adjustments(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, rows)
}

// Statement handles GET /t/customers/{id}/statement?from=&to=.
func (h *Handler) Statement(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok || h.statement == nil {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	c, err := h.svc.Get(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out, err := h.statement(r.Context(), a.TenantID, c.ID,
		r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, out)
}

// History handles GET /t/customers/{id}/history.
func (h *Handler) History(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok || h.history == nil {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	c, err := h.svc.Get(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out, err := h.history(r.Context(), a.TenantID, c.ID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, out)
}

// Receivables handles GET /t/customers/receivables.
func (h *Handler) Receivables(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok || h.receivables == nil {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	out, err := h.receivables(r.Context(), a.TenantID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, out)
}

// TenantRoutes mounts /t/customers.
func TenantRoutes(r chi.Router, h *Handler) {
	r.Route("/customers", func(r chi.Router) {
		r.With(mw.CanAny(PermView, "pos.use")).Get("/", h.List)
		r.With(mw.Can(PermManage)).Post("/", h.Create)
		r.With(mw.Can(PermView)).Get("/receivables", h.Receivables)
		r.With(mw.CanAny(PermView, "pos.use")).Get("/groups", h.ListGroups)
		r.With(mw.Can(PermGroupManage)).Post("/groups", h.CreateGroup)
		r.With(mw.Can(PermGroupManage)).Patch("/groups/{id}", h.UpdateGroup)
		r.With(mw.Can(PermGroupManage)).Delete("/groups/{id}", h.ArchiveGroup)
		r.With(mw.Can(PermView)).Get("/groups/{id}/prices", h.ListPrices)
		r.With(mw.Can(PermGroupManage)).Put("/groups/{id}/prices", h.ReplacePrices)
		r.With(mw.Can(PermView)).Get("/{id}", h.Get)
		r.With(mw.Can(PermManage)).Patch("/{id}", h.Update)
		r.With(mw.Can(PermManage)).Delete("/{id}", h.Archive)
		r.With(mw.Can(PermView)).Get("/{id}/statement", h.Statement)
		r.With(mw.Can(PermView)).Get("/{id}/history", h.History)
		r.With(mw.Can(PermView)).Get("/{id}/adjustments", h.Adjustments)
		r.With(mw.Can(PermCreditAdjust)).Post("/{id}/adjust", h.Adjust)
	})
}
