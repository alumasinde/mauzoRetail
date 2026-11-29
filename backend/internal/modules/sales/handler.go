package sales

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
	mw "mauzoretail/internal/core/middleware"
	"mauzoretail/pkg/receiptfmt"
)

// Handler serves /t/sales and /t/quotes.
type Handler struct {
	svc *Service
}

// NewHandler builds a Handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func actorOf(r *http.Request) (identity.Actor, bool) {
	return identity.ActorFrom(r.Context())
}

// ---- responses ------------------------------------------------------------

// ItemResponse is the API view of a sale line.
type ItemResponse struct {
	ProductID       string   `json:"product_id"`
	VariantID       string   `json:"variant_id,omitempty"`
	Description     string   `json:"description"`
	VariantName     string   `json:"variant_name,omitempty"`
	SKU             string   `json:"sku"`
	Qty             string   `json:"qty"`
	UnitPrice       string   `json:"unit_price"`
	PriceOverridden bool     `json:"price_overridden"`
	DiscountPct     string   `json:"discount_pct"`
	DiscountAmount  string   `json:"discount_amount"`
	TaxRate         string   `json:"tax_rate"`
	TaxAmount       string   `json:"tax_amount"`
	LineTotal       string   `json:"line_total"`
	Serials         []string `json:"serials,omitempty"`
}

func itemResponse(it Item) ItemResponse {
	out := ItemResponse{
		ProductID: it.ProductPublicID, VariantID: it.VariantPublicID,
		Description: it.Description, VariantName: it.VariantName, SKU: it.SKU,
		Qty: it.Qty.String(), UnitPrice: it.UnitPrice.String(),
		PriceOverridden: it.PriceOverridden, DiscountPct: it.DiscountPct.String(),
		DiscountAmount: it.DiscountAmount.String(), TaxRate: it.TaxRate.String(),
		TaxAmount: it.TaxAmount.String(), LineTotal: it.LineTotal.String(),
	}
	if len(it.SerialCodes) > 0 {
		out.Serials = it.SerialCodes
	}
	return out
}

// SaleResponse is the API view of a sale head.
type SaleResponse struct {
	ID              string         `json:"id"`
	SaleNo          string         `json:"sale_no"`
	Status          string         `json:"status"`
	BranchID        string         `json:"branch_id"`
	Branch          string         `json:"branch"`
	CustomerID      string         `json:"customer_id,omitempty"`
	Customer        string         `json:"customer,omitempty"`
	Seller          string         `json:"seller"`
	Currency        string         `json:"currency"`
	Subtotal        string         `json:"subtotal"`
	DiscountTotal   string         `json:"discount_total"`
	TaxTotal        string         `json:"tax_total"`
	Total           string         `json:"total"`
	AmountPaid      string         `json:"amount_paid"`
	Balance         string         `json:"balance"`
	OnCredit        string         `json:"on_credit"`
	SaleDiscountPct string         `json:"sale_discount_pct"`
	Note            *string        `json:"note,omitempty"`
	CompletedAt     *time.Time     `json:"completed_at,omitempty"`
	VoidedAt        *time.Time     `json:"voided_at,omitempty"`
	VoidReason      *string        `json:"void_reason,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	Items           []ItemResponse `json:"items,omitempty"`
	Tenders         []TenderResult `json:"tenders,omitempty"`
	Change          string         `json:"change,omitempty"`
}

func saleResponse(s Sale) SaleResponse {
	out := SaleResponse{
		ID: s.PublicID, SaleNo: s.SaleNo, Status: s.Status,
		BranchID: s.BranchPublicID, Branch: s.BranchName,
		CustomerID: s.CustomerPublicID, Customer: s.CustomerName,
		Seller: s.SellerName, Currency: s.Currency,
		Subtotal: s.Subtotal.String(), DiscountTotal: s.DiscountTotal.String(),
		TaxTotal: s.TaxTotal.String(), Total: s.Total.String(),
		AmountPaid: s.AmountPaid.String(), Balance: s.Balance().String(),
		OnCredit: s.OnCredit.String(), SaleDiscountPct: s.SaleDiscountPct.String(),
		Note: s.Note, CompletedAt: s.CompletedAt, VoidedAt: s.VoidedAt,
		VoidReason: s.VoidReason, CreatedAt: s.CreatedAt,
	}
	for _, it := range s.Items {
		out.Items = append(out.Items, itemResponse(it))
	}
	return out
}

func checkoutResponse(r CheckoutResult) SaleResponse {
	out := saleResponse(r.Sale)
	out.Tenders = r.Tenders
	if r.Change.IsPositive() {
		out.Change = r.Change.String()
	}
	return out
}

// QuoteResponse is the API view of a quotation.
type QuoteResponse struct {
	ID            string         `json:"id"`
	QuoteNo       string         `json:"quote_no"`
	Status        string         `json:"status"`
	BranchID      string         `json:"branch_id"`
	Branch        string         `json:"branch"`
	CustomerID    string         `json:"customer_id,omitempty"`
	Customer      string         `json:"customer,omitempty"`
	ValidUntil    *time.Time     `json:"valid_until,omitempty"`
	Currency      string         `json:"currency"`
	Subtotal      string         `json:"subtotal"`
	DiscountTotal string         `json:"discount_total"`
	TaxTotal      string         `json:"tax_total"`
	Total         string         `json:"total"`
	Note          *string        `json:"note,omitempty"`
	ConvertedSale string         `json:"converted_sale_id,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	Items         []ItemResponse `json:"items,omitempty"`
}

func quoteResponse(q Quote) QuoteResponse {
	out := QuoteResponse{
		ID: q.PublicID, QuoteNo: q.QuoteNo, Status: q.Status,
		BranchID: q.BranchPublicID, Branch: q.BranchName,
		CustomerID: q.CustomerPublicID, Customer: q.CustomerName,
		ValidUntil: q.ValidUntil, Currency: q.Currency,
		Subtotal: q.Subtotal.String(), DiscountTotal: q.DiscountTotal.String(),
		TaxTotal: q.TaxTotal.String(), Total: q.Total.String(),
		Note: q.Note, ConvertedSale: q.ConvertedSalePub, CreatedAt: q.CreatedAt,
	}
	for _, it := range q.Items {
		out.Items = append(out.Items, itemResponse(it))
	}
	return out
}

func idemKey(r *http.Request) string {
	k := r.Header.Get("Idempotency-Key")
	if len(k) > 64 {
		k = k[:64]
	}
	return k
}

// ---- sales endpoints ---------------------------------------------------------

// List handles GET /t/sales.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	f := Filter{Status: r.URL.Query().Get("status"), Query: r.URL.Query().Get("q")}
	if b := r.URL.Query().Get("branch_id"); b != "" {
		id, err := h.svc.branches.BranchByPublicID(r.Context(), a.TenantID, b)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		f.BranchID = id
	}
	if c := r.URL.Query().Get("customer_id"); c != "" {
		cust, err := h.svc.customers.ByPublicID(r.Context(), a.TenantID, c)
		if err != nil {
			httpx.WriteError(w, r, ErrCustomer)
			return
		}
		f.CustomerID = cust.ID
	}
	if d := r.URL.Query().Get("from"); d != "" {
		if t, err := time.Parse("2006-01-02", d); err == nil {
			f.From = &t
		}
	}
	if d := r.URL.Query().Get("to"); d != "" {
		if t, err := time.Parse("2006-01-02", d); err == nil {
			t = t.Add(24 * time.Hour)
			f.To = &t
		}
	}
	pg := httpx.ParsePage(r)
	rows, total, err := h.svc.List(r.Context(), a, f, pg)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]SaleResponse, len(rows))
	for i, s := range rows {
		out[i] = saleResponse(s)
	}
	httpx.List(w, out, pg.Meta(total))
}

// CreateDraft handles POST /t/sales — opens a working (draft) sale.
func (h *Handler) CreateDraft(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in SaleInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	sale, err := h.svc.CreateDraft(r.Context(), a, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.Created(w, saleResponse(sale))
}

// Checkout handles POST /t/sales/checkout — completes a sale in one write.
func (h *Handler) Checkout(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in SaleInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	res, err := h.svc.Checkout(r.Context(), a, in, idemKey(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.Created(w, checkoutResponse(res))
}

// Get handles GET /t/sales/{id}.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	sale, err := h.svc.Get(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, saleResponse(sale))
}

// Receipt handles GET /t/sales/{id}/receipt — the printable document (JSON
// data + pre-rendered text at the tenant's paper width).
func (h *Handler) Receipt(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	rcpt, width, err := h.svc.Receipt(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, map[string]any{
		"width":   width,
		"text":    receiptfmt.Render(rcpt, width),
		"receipt": rcpt,
	})
}

// Update handles PUT /t/sales/{id} — rewrites a draft/held sale.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in SaleInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	sale, err := h.svc.UpdateDraft(r.Context(), a, chi.URLParam(r, "id"), in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, saleResponse(sale))
}

// Complete handles POST /t/sales/{id}/complete — finishes a draft/held sale.
func (h *Handler) Complete(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in SaleInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	res, err := h.svc.CompleteDraft(r.Context(), a, chi.URLParam(r, "id"), in, idemKey(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, checkoutResponse(res))
}

// Hold handles POST /t/sales/{id}/hold.
func (h *Handler) Hold(w http.ResponseWriter, r *http.Request) {
	h.setHeld(w, r, true)
}

// Resume handles POST /t/sales/{id}/resume.
func (h *Handler) Resume(w http.ResponseWriter, r *http.Request) {
	h.setHeld(w, r, false)
}

func (h *Handler) setHeld(w http.ResponseWriter, r *http.Request, held bool) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	sale, err := h.svc.SetHeld(r.Context(), a, chi.URLParam(r, "id"), held)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, saleResponse(sale))
}

// Cancel handles POST /t/sales/{id}/cancel.
func (h *Handler) Cancel(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	if err := h.svc.Cancel(r.Context(), a, chi.URLParam(r, "id")); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, map[string]string{"status": StatusCancelled})
}

// Void handles POST /t/sales/{id}/void.
func (h *Handler) Void(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var body struct {
		Reason string `json:"reason"`
	}
	if err := httpx.Decode(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	sale, err := h.svc.Void(r.Context(), a, chi.URLParam(r, "id"), body.Reason)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, saleResponse(sale))
}

// ---- quote endpoints -----------------------------------------------------------

// ListQuotes handles GET /t/quotes.
func (h *Handler) ListQuotes(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	f := QuoteFilter{Status: r.URL.Query().Get("status")}
	if b := r.URL.Query().Get("branch_id"); b != "" {
		id, err := h.svc.branches.BranchByPublicID(r.Context(), a.TenantID, b)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		f.BranchID = id
	}
	pg := httpx.ParsePage(r)
	rows, total, err := h.svc.ListQuotes(r.Context(), a, f, pg)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]QuoteResponse, len(rows))
	for i, q := range rows {
		out[i] = quoteResponse(q)
	}
	httpx.List(w, out, pg.Meta(total))
}

// CreateQuote handles POST /t/quotes.
func (h *Handler) CreateQuote(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in QuoteInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	qt, err := h.svc.CreateQuote(r.Context(), a, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.Created(w, quoteResponse(qt))
}

// GetQuote handles GET /t/quotes/{id}.
func (h *Handler) GetQuote(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	qt, err := h.svc.GetQuote(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, quoteResponse(qt))
}

// SetQuoteStatus handles POST /t/quotes/{id}/status.
func (h *Handler) SetQuoteStatus(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := httpx.Decode(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	qt, err := h.svc.SetQuoteStatus(r.Context(), a, chi.URLParam(r, "id"), body.Status)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, quoteResponse(qt))
}

// ConvertQuote handles POST /t/quotes/{id}/convert.
func (h *Handler) ConvertQuote(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	sale, err := h.svc.ConvertQuote(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.Created(w, saleResponse(sale))
}

// TenantRoutes mounts /t/sales and /t/quotes.
func TenantRoutes(r chi.Router, h *Handler) {
	r.Route("/sales", func(r chi.Router) {
		r.With(mw.CanAny(PermView, "pos.use")).Get("/", h.List)
		// pos.use cashiers create drafts and check out from the till; the
		// sales view perm is for back-office reads.
		r.With(mw.CanAny(PermView, "pos.use")).Post("/", h.CreateDraft)
		r.With(mw.CanAny(PermView, "pos.use")).Post("/checkout", h.Checkout)
		r.With(mw.Can(PermView)).Get("/{id}", h.Get)
		r.With(mw.CanAny(PermView, "pos.use")).Get("/{id}/receipt", h.Receipt)
		r.With(mw.CanAny(PermView, "pos.use")).Put("/{id}", h.Update)
		r.With(mw.CanAny(PermView, "pos.use")).Post("/{id}/complete", h.Complete)
		r.With(mw.CanAny(PermView, "pos.use")).Post("/{id}/hold", h.Hold)
		r.With(mw.CanAny(PermView, "pos.use")).Post("/{id}/resume", h.Resume)
		r.With(mw.CanAny(PermView, "pos.use")).Post("/{id}/cancel", h.Cancel)
		r.With(mw.Can(PermVoid)).Post("/{id}/void", h.Void)
	})
	r.Route("/quotes", func(r chi.Router) {
		r.With(mw.Can(PermQuoteManage)).Get("/", h.ListQuotes)
		r.With(mw.Can(PermQuoteManage)).Post("/", h.CreateQuote)
		r.With(mw.Can(PermQuoteManage)).Get("/{id}", h.GetQuote)
		r.With(mw.Can(PermQuoteManage)).Post("/{id}/status", h.SetQuoteStatus)
		r.With(mw.Can(PermQuoteManage)).Post("/{id}/convert", h.ConvertQuote)
	})
}
