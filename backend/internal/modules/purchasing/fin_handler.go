package purchasing

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"mauzoretail/internal/core/httpx"
)

// FinHandler serves the procure-to-pay financial endpoints: invoices,
// payments, credit notes, returns and the derived reports.
type FinHandler struct {
	svc *Service
}

// NewFinHandler builds a FinHandler.
func NewFinHandler(svc *Service) *FinHandler {
	return &FinHandler{svc: svc}
}

// ---- invoices ---------------------------------------------------------------

// ListInvoices handles GET /t/purchasing/invoices.
func (h *FinHandler) ListInvoices(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	page := httpx.ParsePage(r)
	rows, total, err := h.svc.Invoices(r.Context(), a,
		r.URL.Query().Get("supplier_id"), r.URL.Query().Get("status"), page)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]InvoiceResponse, len(rows))
	for i, d := range rows {
		out[i] = invResponse(d)
	}
	httpx.List(w, out, page.Meta(total))
}

// OpenInvoices handles GET /t/purchasing/invoices/open?supplier_id= — the
// payment form's invoice picker.
func (h *FinHandler) OpenInvoices(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	rows, err := h.svc.OpenInvoices(r.Context(), a, r.URL.Query().Get("supplier_id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]InvoiceResponse, len(rows))
	for i, d := range rows {
		out[i] = invResponse(d)
	}
	httpx.OK(w, out)
}

// CreateInvoice handles POST /t/purchasing/invoices.
func (h *FinHandler) CreateInvoice(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in InvoiceRequest
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	d, err := h.svc.CreateInvoice(r.Context(), a, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.Created(w, invResponse(d))
}

// GetInvoice handles GET /t/purchasing/invoices/{id}.
func (h *FinHandler) GetInvoice(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	d, err := h.svc.GetInvoice(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, invResponse(d))
}

// VoidInvoice handles POST /t/purchasing/invoices/{id}/void.
func (h *FinHandler) VoidInvoice(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	d, err := h.svc.VoidInvoice(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, invResponse(d))
}

// ---- payments ---------------------------------------------------------------

// ListPayments handles GET /t/purchasing/payments.
func (h *FinHandler) ListPayments(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	page := httpx.ParsePage(r)
	rows, total, err := h.svc.Payments(r.Context(), a, r.URL.Query().Get("supplier_id"), page)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]PaymentResponse, len(rows))
	for i, d := range rows {
		out[i] = payResponse(d)
	}
	httpx.List(w, out, page.Meta(total))
}

// CreatePayment handles POST /t/purchasing/payments.
func (h *FinHandler) CreatePayment(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in PaymentRequest
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	d, err := h.svc.CreatePayment(r.Context(), a, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.Created(w, payResponse(d))
}

// GetPayment handles GET /t/purchasing/payments/{id}.
func (h *FinHandler) GetPayment(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	d, err := h.svc.GetPayment(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, payResponse(d))
}

// VoidPayment handles POST /t/purchasing/payments/{id}/void.
func (h *FinHandler) VoidPayment(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	d, err := h.svc.VoidPayment(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, payResponse(d))
}

// ---- credit notes ---------------------------------------------------------------

// ListCreditNotes handles GET /t/purchasing/credit-notes.
func (h *FinHandler) ListCreditNotes(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	page := httpx.ParsePage(r)
	rows, total, err := h.svc.CreditNotes(r.Context(), a,
		r.URL.Query().Get("supplier_id"), r.URL.Query().Get("status"), page)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]CreditNoteResponse, len(rows))
	for i, d := range rows {
		out[i] = cnResponse(d, nil)
	}
	httpx.List(w, out, page.Meta(total))
}

// CreateCreditNote handles POST /t/purchasing/credit-notes.
func (h *FinHandler) CreateCreditNote(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in CreditNoteRequest
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	d, err := h.svc.CreateCreditNote(r.Context(), a, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.Created(w, cnResponse(d, nil))
}

// GetCreditNote handles GET /t/purchasing/credit-notes/{id}.
func (h *FinHandler) GetCreditNote(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	d, allocs, err := h.svc.GetCreditNote(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, cnResponse(d, allocs))
}

// ApplyCreditNote handles POST /t/purchasing/credit-notes/{id}/apply.
func (h *FinHandler) ApplyCreditNote(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in ApplyCreditRequest
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	d, err := h.svc.ApplyCredit(r.Context(), a, chi.URLParam(r, "id"), in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, cnResponse(d, nil))
}

// VoidCreditNote handles POST /t/purchasing/credit-notes/{id}/void.
func (h *FinHandler) VoidCreditNote(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	d, err := h.svc.VoidCreditNote(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, cnResponse(d, nil))
}

// ---- supplier returns ---------------------------------------------------------------

// ListReturns handles GET /t/purchasing/returns.
func (h *FinHandler) ListReturns(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	page := httpx.ParsePage(r)
	rows, total, err := h.svc.Returns(r.Context(), a,
		r.URL.Query().Get("branch_id"), r.URL.Query().Get("supplier_id"), page)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]ReturnResponse, len(rows))
	for i, d := range rows {
		out[i] = retResponse(d)
	}
	httpx.List(w, out, page.Meta(total))
}

// CreateReturn handles POST /t/purchasing/returns.
func (h *FinHandler) CreateReturn(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in ReturnRequest
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	d, err := h.svc.CreateReturn(r.Context(), a, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.Created(w, retResponse(d))
}

// GetReturn handles GET /t/purchasing/returns/{id}.
func (h *FinHandler) GetReturn(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	d, err := h.svc.GetReturn(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, retResponse(d))
}

// ---- derived reads ---------------------------------------------------------------

// Payables handles GET /t/purchasing/payables.
func (h *FinHandler) Payables(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	rows, err := h.svc.Payables(r.Context(), a)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]PayableResponse, len(rows))
	for i, row := range rows {
		out[i] = payableResponse(row)
	}
	httpx.OK(w, out)
}

// Prices handles GET /t/purchasing/prices?product_id=.
func (h *FinHandler) Prices(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	rows, err := h.svc.Prices(r.Context(), a, r.URL.Query().Get("product_id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]PriceResponse, len(rows))
	for i, row := range rows {
		out[i] = priceResponse(row)
	}
	httpx.OK(w, out)
}

// History handles GET /t/purchasing/history?product_id=&supplier_id=.
func (h *FinHandler) History(w http.ResponseWriter, r *http.Request) {
	a, ok := actor(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	page := httpx.ParsePage(r)
	rows, total, err := h.svc.History(r.Context(), a,
		r.URL.Query().Get("product_id"), r.URL.Query().Get("supplier_id"), page)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]HistoryResponse, len(rows))
	for i, row := range rows {
		out[i] = historyResponse(row)
	}
	httpx.List(w, out, page.Meta(total))
}
