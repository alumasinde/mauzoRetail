package purchasing

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
)

// Handler serves /t/purchasing document endpoints: requisitions, orders and
// goods receipts.
type Handler struct {
	svc *Service
}

// NewHandler builds a Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func actor(r *http.Request) (identity.Actor, bool) {
	return identity.ActorFrom(r.Context())
}

// ---- requisitions ---------------------------------------------------------------

// ListRequisitions handles GET /t/purchasing/requisitions.
func (h *Handler) ListRequisitions(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	page := httpx.ParsePage(r)
	rows, total, err := h.svc.Requisitions(r.Context(), a,
		r.URL.Query().Get("branch_id"), r.URL.Query().Get("status"), page)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]RequisitionResponse, len(rows))
	for i, d := range rows {
		out[i] = reqResponse(d)
	}
	httpx.List(w, out, page.Meta(total))
}

// CreateRequisition handles POST /t/purchasing/requisitions.
func (h *Handler) CreateRequisition(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in RequisitionRequest
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	d, err := h.svc.CreateRequisition(r.Context(), a, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.Created(w, reqResponse(d))
}

// GetRequisition handles GET /t/purchasing/requisitions/{id}.
func (h *Handler) GetRequisition(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	d, err := h.svc.GetRequisition(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, reqResponse(d))
}

// SubmitRequisition handles POST /t/purchasing/requisitions/{id}/submit.
func (h *Handler) SubmitRequisition(w http.ResponseWriter, r *http.Request) {
	h.decideRequisition(w, r, "submit")
}

// ApproveRequisition handles POST /t/purchasing/requisitions/{id}/approve.
func (h *Handler) ApproveRequisition(w http.ResponseWriter, r *http.Request) {
	h.decideRequisition(w, r, "approve")
}

// RejectRequisition handles POST /t/purchasing/requisitions/{id}/reject.
func (h *Handler) RejectRequisition(w http.ResponseWriter, r *http.Request) {
	h.decideRequisition(w, r, "reject")
}

func (h *Handler) decideRequisition(w http.ResponseWriter, r *http.Request, action string) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	d, err := h.svc.DecideRequisition(r.Context(), a, chi.URLParam(r, "id"), action)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, reqResponse(d))
}

// CancelRequisition handles POST /t/purchasing/requisitions/{id}/cancel.
func (h *Handler) CancelRequisition(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	d, err := h.svc.CancelRequisition(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, reqResponse(d))
}

// ConvertRequisition handles POST /t/purchasing/requisitions/{id}/convert
// with {"supplier_id": "…"} — mints a draft PO from the requisition lines.
func (h *Handler) ConvertRequisition(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in struct {
		SupplierID string `json:"supplier_id"`
	}
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	d, err := h.svc.ConvertRequisition(r.Context(), a, chi.URLParam(r, "id"), in.SupplierID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.Created(w, poResponse(d))
}

// ---- purchase orders --------------------------------------------------------------

// ListPOs handles GET /t/purchasing/orders.
func (h *Handler) ListPOs(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	page := httpx.ParsePage(r)
	rows, total, err := h.svc.POs(r.Context(), a,
		r.URL.Query().Get("branch_id"), r.URL.Query().Get("supplier_id"),
		r.URL.Query().Get("status"), page)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]POResponse, len(rows))
	for i, d := range rows {
		out[i] = poResponse(d)
	}
	httpx.List(w, out, page.Meta(total))
}

// CreatePO handles POST /t/purchasing/orders.
func (h *Handler) CreatePO(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in PORequest
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	d, err := h.svc.CreatePO(r.Context(), a, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.Created(w, poResponse(d))
}

// GetPO handles GET /t/purchasing/orders/{id}.
func (h *Handler) GetPO(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	d, err := h.svc.GetPO(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, poResponse(d))
}

// UpdatePO handles PUT /t/purchasing/orders/{id} — draft orders only.
func (h *Handler) UpdatePO(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in PORequest
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	d, err := h.svc.UpdatePO(r.Context(), a, chi.URLParam(r, "id"), in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, poResponse(d))
}

// ApprovePO handles POST /t/purchasing/orders/{id}/approve.
func (h *Handler) ApprovePO(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	d, err := h.svc.ApprovePO(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, poResponse(d))
}

// CancelPO handles POST /t/purchasing/orders/{id}/cancel.
func (h *Handler) CancelPO(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	d, err := h.svc.CancelPO(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, poResponse(d))
}

// ClosePO handles POST /t/purchasing/orders/{id}/close — stops receiving on a
// partially-received order (supplier short-shipped, etc).
func (h *Handler) ClosePO(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	d, err := h.svc.ClosePO(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, poResponse(d))
}

// ---- goods receipts ---------------------------------------------------------------

// ListReceipts handles GET /t/purchasing/receipts.
func (h *Handler) ListReceipts(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	page := httpx.ParsePage(r)
	rows, total, err := h.svc.Receipts(r.Context(), a,
		r.URL.Query().Get("branch_id"), r.URL.Query().Get("supplier_id"),
		r.URL.Query().Get("po_id"), page)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]ReceiptResponse, len(rows))
	for i, d := range rows {
		out[i] = grnResponse(d)
	}
	httpx.List(w, out, page.Meta(total))
}

// CreateReceipt handles POST /t/purchasing/receipts.
func (h *Handler) CreateReceipt(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in ReceiptRequest
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	d, err := h.svc.CreateReceipt(r.Context(), a, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.Created(w, grnResponse(d))
}

// GetReceipt handles GET /t/purchasing/receipts/{id}.
func (h *Handler) GetReceipt(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	d, err := h.svc.GetReceipt(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, grnResponse(d))
}
