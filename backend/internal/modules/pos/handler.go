package pos

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/shopspring/decimal"

	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
	mw "mauzoretail/internal/core/middleware"
	"mauzoretail/internal/modules/payments"
	"mauzoretail/internal/modules/sales"
	"mauzoretail/internal/modules/terminals"
)

// Handler serves /pos.
type Handler struct {
	svc *Service
}

// NewHandler builds a Handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func actorOf(r *http.Request) (identity.Actor, bool) {
	return identity.ActorFrom(r.Context())
}

// SessionResponse is the API view of a cash session.
type SessionResponse struct {
	ID           string     `json:"id"`
	Branch       string     `json:"branch"`
	TerminalID   string     `json:"terminal_id,omitempty"`
	Terminal     string     `json:"terminal"`
	User         string     `json:"user"`
	Status       string     `json:"status"`
	Float        string     `json:"float"`
	CountedCash  *string    `json:"counted_cash,omitempty"`
	ExpectedCash *string    `json:"expected_cash,omitempty"`
	Variance     *string    `json:"variance,omitempty"`
	OpenedAt     time.Time  `json:"opened_at"`
	ClosedAt     *time.Time `json:"closed_at,omitempty"`
	ReviewNote   *string    `json:"review_note,omitempty"`
}

func sessionResponse(s CashSession) SessionResponse {
	out := SessionResponse{
		ID: s.PublicID, Branch: s.BranchName, Terminal: s.TerminalName,
		User: s.UserName, Status: s.Status, Float: s.FloatAmount.String(),
		OpenedAt: s.OpenedAt, ClosedAt: s.ClosedAt, ReviewNote: s.ReviewNote,
	}
	if s.CountedCash != nil {
		v := s.CountedCash.String()
		out.CountedCash = &v
	}
	if s.ExpectedCash != nil {
		v := s.ExpectedCash.String()
		out.ExpectedCash = &v
	}
	if s.Variance != nil {
		v := s.Variance.String()
		out.Variance = &v
	}
	return out
}

// MovementResponse is the API view of a cash movement.
type MovementResponse struct {
	Kind      string    `json:"kind"`
	Amount    string    `json:"amount"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

// TotalsResponse is the session's derived tender split.
type TotalsResponse struct {
	Cash     string `json:"cash"`
	Mpesa    string `json:"mpesa"`
	Card     string `json:"card"`
	Bank     string `json:"bank"`
	Other    string `json:"other"`
	Total    string `json:"total"`
	MoveIn   string `json:"movements_in"`
	MoveOut  string `json:"movements_out"`
	Expected string `json:"expected_cash"`
}

func totalsResponse(t payments.SessionTotals, ins, outs, floatAmt decimal.Decimal) TotalsResponse {
	expected := floatAmt.Add(t.Cash).Add(ins).Sub(outs)
	return TotalsResponse{
		Cash: t.Cash.String(), Mpesa: t.Mpesa.String(), Card: t.Card.String(),
		Bank: t.Bank.String(), Other: t.Other.String(), Total: t.Total.String(),
		MoveIn: ins.String(), MoveOut: outs.String(), Expected: expected.String(),
	}
}

// RegisterTerminal handles POST /pos/terminals/register — the browser find-or-create.
func (h *Handler) RegisterTerminal(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in struct {
		BranchID  string `json:"branch_id"`
		DeviceKey string `json:"device_key"`
		Name      string `json:"name"`
	}
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	t, err := h.svc.RegisterTerminal(r.Context(), a, in.BranchID, in.DeviceKey, in.Name)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, terminals.ToResponse(t))
}

// Heartbeat handles POST /pos/terminals/{id}/heartbeat.
func (h *Handler) Heartbeat(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	if err := h.svc.Heartbeat(r.Context(), a, chi.URLParam(r, "id")); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, map[string]string{"status": "ok"})
}

// Scan handles GET /pos/scan?code=.
func (h *Handler) Scan(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	res, err := h.svc.Scan(r.Context(), a, r.URL.Query().Get("code"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, res)
}

// Checkout handles POST /pos/checkout — same one-transaction completion as /t.
func (h *Handler) Checkout(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in sales.SaleInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	key := r.Header.Get("Idempotency-Key")
	if len(key) > 64 {
		key = key[:64]
	}
	res, err := h.svc.Checkout(r.Context(), a, in, key)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.Created(w, res)
}

// Drawer handles POST /pos/sessions/{id}/drawer — open-no-sale (audited).
func (h *Handler) Drawer(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var body struct {
		Reason string `json:"reason"`
	}
	_ = httpx.Decode(w, r, &body)
	if err := h.svc.Drawer(r.Context(), a, chi.URLParam(r, "id"), body.Reason); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, map[string]string{"status": "ok"})
}

// OpenSession handles POST /pos/sessions/open.
func (h *Handler) OpenSession(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in struct {
		TerminalID string `json:"terminal_id"`
		Float      string `json:"float"`
	}
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	sess, err := h.svc.Open(r.Context(), a, in.TerminalID, in.Float)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.Created(w, sessionResponse(sess))
}

// CurrentSession handles GET /pos/sessions/current?terminal_id=.
func (h *Handler) CurrentSession(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	sess, err := h.svc.Current(r.Context(), a, r.URL.Query().Get("terminal_id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, sessionResponse(sess))
}

// ListSessions handles GET /pos/sessions.
func (h *Handler) ListSessions(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	pg := httpx.ParsePage(r)
	rows, total, err := h.svc.List(r.Context(), a,
		r.URL.Query().Get("branch_id"), r.URL.Query().Get("status"), pg)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]SessionResponse, len(rows))
	for i, s := range rows {
		out[i] = sessionResponse(s)
	}
	httpx.List(w, out, pg.Meta(total))
}

// GetSession handles GET /pos/sessions/{id}.
func (h *Handler) GetSession(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	sess, err := h.svc.Get(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, sessionResponse(sess))
}

// SessionTotals handles GET /pos/sessions/{id}/totals.
func (h *Handler) SessionTotals(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	totals, ins, outs, err := h.svc.Totals(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	sess, _ := h.svc.Get(r.Context(), a, chi.URLParam(r, "id"))
	httpx.OK(w, totalsResponse(totals, ins, outs, sess.FloatAmount))
}

// Movements handles GET /pos/sessions/{id}/movements.
func (h *Handler) Movements(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	rows, err := h.svc.Movements(r.Context(), a, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]MovementResponse, len(rows))
	for i, m := range rows {
		out[i] = MovementResponse{Kind: m.Kind, Amount: m.Amount.String(),
			Reason: m.Reason, CreatedAt: m.CreatedAt}
	}
	httpx.OK(w, out)
}

// AddMovement handles POST /pos/sessions/{id}/movements.
func (h *Handler) AddMovement(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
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
	m, err := h.svc.AddMovement(r.Context(), a, chi.URLParam(r, "id"), in.Kind, in.Amount, in.Reason)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.Created(w, MovementResponse{Kind: m.Kind, Amount: m.Amount.String(),
		Reason: m.Reason, CreatedAt: m.CreatedAt})
}

// CloseSession handles POST /pos/sessions/{id}/close (blind count).
func (h *Handler) CloseSession(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in struct {
		CountedCash string `json:"counted_cash"`
	}
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	sess, err := h.svc.Close(r.Context(), a, chi.URLParam(r, "id"), in.CountedCash)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, sessionResponse(sess))
}

// ReviewSession handles POST /pos/sessions/{id}/review.
func (h *Handler) ReviewSession(w http.ResponseWriter, r *http.Request) {
	a, ok := actorOf(r)
	if !ok {
		httpx.WriteError(w, r, httpx.ErrForbidden)
		return
	}
	var in struct {
		Note string `json:"note"`
	}
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	sess, err := h.svc.Review(r.Context(), a, chi.URLParam(r, "id"), in.Note)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, sessionResponse(sess))
}

// Routes mounts /pos endpoints (tenant-user cashier context for Phase 7; the
// exe's terminal-actor auth joins it in the sync phase).
func Routes(r chi.Router, h *Handler) {
	r.With(mw.Can(PermUse)).Post("/terminals/register", h.RegisterTerminal)
	r.With(mw.Can(PermUse)).Post("/terminals/{id}/heartbeat", h.Heartbeat)
	r.With(mw.Can(PermUse)).Get("/scan", h.Scan)
	r.With(mw.Can(PermUse)).Post("/checkout", h.Checkout)
	r.With(mw.Can(PermSessionOpen)).Post("/sessions/open", h.OpenSession)
	r.With(mw.Can(PermUse)).Get("/sessions/current", h.CurrentSession)
	r.With(mw.Can(PermUse)).Get("/sessions", h.ListSessions)
	r.With(mw.Can(PermUse)).Get("/sessions/{id}", h.GetSession)
	r.With(mw.Can(PermUse)).Get("/sessions/{id}/movements", h.Movements)
	r.With(mw.Can(PermUse)).Post("/sessions/{id}/movements", h.AddMovement)
	r.With(mw.Can(PermSessionReview)).Get("/sessions/{id}/totals", h.SessionTotals)
	r.With(mw.Can(PermSessionClose)).Post("/sessions/{id}/close", h.CloseSession)
	r.With(mw.Can(PermSessionReview)).Post("/sessions/{id}/review", h.ReviewSession)
	r.With(mw.Can(PermDrawerNoSale)).Post("/sessions/{id}/drawer", h.Drawer)
}
