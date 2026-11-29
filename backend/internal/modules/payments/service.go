package payments

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
	"mauzoretail/internal/core/security"
	"mauzoretail/internal/modules/customers"
)

// Sentinel errors.
var (
	ErrNotFound     = httpx.NewError(404, "payment_not_found", "Payment not found.")
	ErrMethod       = httpx.NewError(422, "method_invalid", "Unknown or disabled payment method.")
	ErrNotPosted    = httpx.NewError(409, "not_posted", "Only a posted payment can change.")
	ErrOverAllocate = httpx.NewError(422, "over_allocate", "Allocations exceed the payment amount.")
	ErrSaleNotOpen  = httpx.NewError(409, "sale_not_open", "That sale has no outstanding balance.")
	ErrBadAmount    = httpx.NewError(422, "amount_invalid", "Amount must be a positive decimal.")
	ErrPermDenied   = httpx.NewError(403, "permission_denied", "You do not have permission for this payment action.")
	ErrKind         = httpx.NewError(422, "kind_invalid", "Method kind must be cash, mobile_money, card, bank or other.")
)

// Sales is the slice of the sales service payments needs for allocation
// targets: resolve a sale to its internal id and check the caller can settle it.
type Sales interface {
	// SaleIDForPayment resolves a sale public id and reports (id, branchID,
	// balance, ok) — ok is false for cancelled/voided/fully-paid sales.
	SaleIDForPayment(ctx context.Context, q db.Querier, tenantID uint64, pub string) (id, branchID uint64, balance decimal.Decimal, ok bool, err error)
	// RecomputePaidInTx refreshes a sale's cached amount_paid inside tx.
	RecomputePaidInTx(ctx context.Context, q db.Querier, saleID uint64) error
}

// Customers resolves a customer public id for tagging payments.
type Customers interface {
	ByPublicID(ctx context.Context, tenantID uint64, pub string) (customers.Customer, error)
}

// Branches resolves branch public ids (for scoping manual payments).
type Branches interface {
	BranchByPublicID(ctx context.Context, tenantID uint64, publicID string) (uint64, error)
}

// Service owns payment rules.
type Service struct {
	conn      *sqlx.DB
	repo      *Repo
	sales     Sales
	customers Customers
}

// NewService builds a Service. sales may be nil until wired (set via SetSales
// — sales itself depends on payments for checkout).
func NewService(conn *sqlx.DB, repo *Repo, customers Customers) *Service {
	return &Service{conn: conn, repo: repo, customers: customers}
}

// SetSales links the sales seam after both services exist.
func (s *Service) SetSales(sales Sales) { s.sales = sales }

// ---- methods registry ---------------------------------------------------------

// Methods lists tenders, seeding defaults on first read.
func (s *Service) Methods(ctx context.Context, tenantID uint64, enabledOnly bool) ([]PaymentMethod, error) {
	if err := s.repo.EnsureDefaults(ctx, s.conn, tenantID); err != nil {
		return nil, err
	}
	return s.repo.Methods(ctx, s.conn, tenantID, enabledOnly)
}

// MethodUpsert is the configure payload.
type MethodUpsert struct {
	Code              string `json:"code"`
	Kind              string `json:"kind"`
	Label             string `json:"label"`
	RequiresReference bool   `json:"requires_reference"`
	Enabled           *bool  `json:"enabled"`
	SortOrder         int    `json:"sort_order"`
}

// UpsertMethod creates or rewrites a tender.
func (s *Service) UpsertMethod(ctx context.Context, actor identity.Actor, in MethodUpsert) (PaymentMethod, error) {
	code := strings.TrimSpace(strings.ToLower(in.Code))
	if code == "" || len(code) > 40 || strings.ContainsAny(code, " ") {
		return PaymentMethod{}, httpx.ErrValidation.WithDetails(map[string]any{"code": "required, no spaces"})
	}
	switch in.Kind {
	case KindCash, KindMobileMoney, KindCard, KindBank, KindOther:
	default:
		return PaymentMethod{}, ErrKind
	}
	label := strings.TrimSpace(in.Label)
	if label == "" || len(label) > 60 {
		return PaymentMethod{}, httpx.ErrValidation.WithDetails(map[string]any{"label": "1–60 characters"})
	}
	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	m := PaymentMethod{TenantID: actor.TenantID, Code: code, Kind: in.Kind,
		Label: label, RequiresReference: in.RequiresReference, Enabled: enabled, SortOrder: in.SortOrder}
	if err := s.repo.UpsertMethod(ctx, &m); err != nil {
		return m, err
	}
	return m, nil
}

// MethodByCode resolves an enabled method for a tender.
func (s *Service) methodByCode(ctx context.Context, q db.Querier, tenantID uint64, code string) (PaymentMethod, error) {
	if err := s.repo.EnsureDefaults(ctx, q, tenantID); err != nil {
		return PaymentMethod{}, err
	}
	m, err := s.repo.MethodByCode(ctx, q, tenantID, code)
	if db.IsNotFound(err) {
		return m, ErrMethod
	}
	if err != nil {
		return m, err
	}
	if !m.Enabled {
		return m, ErrMethod
	}
	return m, nil
}

// ---- seams for sales checkout --------------------------------------------------

// Tender is one payment instruction inside a checkout.
type Tender struct {
	MethodCode string `json:"method_code"`
	Amount     string `json:"amount"`
	Reference  string `json:"reference,omitempty"`
}

// PostInTx writes one posted payment and allocates it to a sale inside the
// caller's transaction. sessionID/customerID may be zero. Returns the method
// used (for response/change computation).
func (s *Service) PostInTx(ctx context.Context, tx *sqlx.Tx, actor identity.Actor, t Tender,
	sessionID, customerID uint64) (Payment, PaymentMethod, error) {
	m, err := s.methodByCode(ctx, tx, actor.TenantID, t.MethodCode)
	if err != nil {
		return Payment{}, m, err
	}
	amount, err := decimal.NewFromString(t.Amount)
	if err != nil || amount.LessThanOrEqual(decimal.Zero) {
		return Payment{}, m, ErrBadAmount
	}
	ref := strings.TrimSpace(t.Reference)
	if m.RequiresReference && ref == "" {
		return Payment{}, m, httpx.ErrValidation.WithDetails(
			map[string]any{"reference": m.Label + " needs a reference (transaction code, auth no)"})
	}
	p := Payment{
		TenantID: actor.TenantID, PublicID: security.NewPublicID(),
		MethodID: m.ID, Amount: amount, Currency: "KES",
		Status: StatusPosted, ReceivedBy: actor.ID, PaidAt: time.Now(),
	}
	if customerID != 0 {
		p.CustomerID = &customerID
	}
	if sessionID != 0 {
		p.SessionID = &sessionID
	}
	if ref != "" {
		p.Reference = &ref
	}
	if err := s.repo.InsertPayment(ctx, tx, &p); err != nil {
		return p, m, err
	}
	return p, m, nil
}

// AllocateInTx links part of a payment to a sale.
func (s *Service) AllocateInTx(ctx context.Context, tx *sqlx.Tx, tenantID, paymentID, saleID uint64, amount decimal.Decimal) error {
	a := Allocation{TenantID: tenantID, PaymentID: paymentID, SaleID: saleID, Amount: amount}
	return s.repo.InsertAllocation(ctx, tx, &a)
}

// VoidAllocationsForSaleInTx reverses a sale's allocations on void.
func (s *Service) VoidAllocationsForSaleInTx(ctx context.Context, tx *sqlx.Tx, saleID uint64) error {
	_, err := s.repo.VoidAllocationsForSale(ctx, tx, saleID)
	return err
}

// TendersForSale lists the payments applied to a sale (receipts, session
// detail).
func (s *Service) TendersForSale(ctx context.Context, q db.Querier, saleID uint64) ([]Payment, error) {
	return s.repo.ForSale(ctx, q, saleID)
}

// CustomerOutstanding reports the customer's open credit balance.
func (s *Service) CustomerOutstanding(ctx context.Context, q db.Querier, tenantID, customerID uint64) (decimal.Decimal, error) {
	return s.repo.CustomerOutstanding(ctx, q, tenantID, customerID)
}

// ---- statements & receivables ------------------------------------------------

// StatementEntry is one API ledger line.
type StatementEntry struct {
	At      string `json:"at"`
	Kind    string `json:"kind"`
	Ref     string `json:"ref"`
	Detail  string `json:"detail"`
	Debit   string `json:"debit"`
	Credit  string `json:"credit"`
	Balance string `json:"balance"`
}

// Statement is the account view: opening balance, dated ledger, closing.
type Statement struct {
	From    string           `json:"from,omitempty"`
	To      string           `json:"to,omitempty"`
	Opening string           `json:"opening"`
	Entries []StatementEntry `json:"entries"`
	Closing string           `json:"closing"`
}

// CustomerStatement derives the running-balance ledger: sales debit, payment
// allocations credit, adjustments either side. from/to are YYYY-MM-DD (empty
// = unbounded); `to` is inclusive of its whole day.
func (s *Service) CustomerStatement(ctx context.Context, tenantID, customerID uint64,
	from, to string) (Statement, error) {
	var fromT, toT time.Time
	var err error
	if from != "" {
		if fromT, err = time.Parse("2006-01-02", from); err != nil {
			return Statement{}, httpx.ErrValidation.WithDetails(map[string]any{"from": "YYYY-MM-DD"})
		}
	}
	if to != "" {
		if toT, err = time.Parse("2006-01-02", to); err != nil {
			return Statement{}, httpx.ErrValidation.WithDetails(map[string]any{"to": "YYYY-MM-DD"})
		}
		toT = toT.AddDate(0, 0, 1) // inclusive end of day
	}
	events, err := s.repo.statementEvents(ctx, s.conn, tenantID, customerID)
	if err != nil {
		return Statement{}, err
	}
	opening := decimal.Zero
	var inRange []statementRow
	for _, e := range events {
		net := e.Debit.Sub(e.Credit)
		if !fromT.IsZero() && e.At.Before(fromT) {
			opening = opening.Add(net)
			continue
		}
		if !toT.IsZero() && !e.At.Before(toT) {
			continue
		}
		inRange = append(inRange, e)
	}
	bal := opening
	entries := make([]StatementEntry, len(inRange))
	for i, e := range inRange {
		bal = bal.Add(e.Debit).Sub(e.Credit)
		entries[i] = StatementEntry{
			At: e.At.Format(time.RFC3339), Kind: e.Kind, Ref: e.Ref, Detail: e.Detail,
			Debit: e.Debit.String(), Credit: e.Credit.String(), Balance: bal.String(),
		}
	}
	return Statement{
		From: from, To: to, Opening: opening.String(),
		Entries: entries, Closing: bal.String(),
	}, nil
}

// Receivables reports every customer's open balance split into aging buckets.
func (s *Service) Receivables(ctx context.Context, tenantID uint64) ([]ReceivableRow, error) {
	return s.repo.Receivables(ctx, s.conn, tenantID)
}

// SessionTotalsInTx derives the tender split for a closing session.
func (s *Service) SessionTotalsInTx(ctx context.Context, q db.Querier, sessionID uint64) (SessionTotals, error) {
	return s.repo.SessionTotals(ctx, q, sessionID)
}

// ---- back-office payments (credit collection / manual) ---------------------------

// CollectRequest settles customer credit balances: one payment, allocated
// across open credit sales.
type CollectRequest struct {
	CustomerID  string `json:"customer_id"`
	MethodCode  string `json:"method_code"`
	Amount      string `json:"amount"`
	Reference   string `json:"reference"`
	Note        string `json:"note"`
	Allocations []struct {
		SaleID string `json:"sale_id"`
		Amount string `json:"amount"`
	} `json:"allocations"`
}

// Collect records a customer payment and allocates it to open sales. The
// unallocated remainder stays on the payment as an advance.
func (s *Service) Collect(ctx context.Context, actor identity.Actor, in CollectRequest) (Payment, error) {
	if !actor.Can(PermCollect) {
		return Payment{}, ErrPermDenied
	}
	cust, err := s.customers.ByPublicID(ctx, actor.TenantID, in.CustomerID)
	if err != nil {
		return Payment{}, err
	}
	customerID := cust.ID
	type allocTarget struct {
		saleID uint64
		amount decimal.Decimal
	}
	var p Payment
	err = db.WithTxRetry(ctx, s.conn, 3, func(tx *sqlx.Tx) error {
		m, err := s.methodByCode(ctx, tx, actor.TenantID, in.MethodCode)
		if err != nil {
			return err
		}
		amount, err := decimal.NewFromString(in.Amount)
		if err != nil || amount.LessThanOrEqual(decimal.Zero) {
			return ErrBadAmount
		}
		p = Payment{
			TenantID: actor.TenantID, PublicID: security.NewPublicID(),
			MethodID: m.ID, CustomerID: &customerID, Amount: amount, Currency: "KES",
			Status: StatusPosted, ReceivedBy: actor.ID, PaidAt: time.Now(),
		}
		if r := strings.TrimSpace(in.Reference); r != "" {
			p.Reference = &r
		}
		if m.RequiresReference && p.Reference == nil {
			return httpx.ErrValidation.WithDetails(map[string]any{"reference": m.Label + " needs a reference"})
		}
		if n := strings.TrimSpace(in.Note); n != "" {
			p.Note = &n
		}
		// Validate every allocation target before writing anything.
		var targets []allocTarget
		allocated := decimal.Zero
		for i, al := range in.Allocations {
			saleID, _, balance, ok, err := s.sales.SaleIDForPayment(ctx, tx, actor.TenantID, al.SaleID)
			if err != nil {
				return err
			}
			if !ok {
				return ErrSaleNotOpen
			}
			amt, err := decimal.NewFromString(al.Amount)
			if err != nil || amt.LessThanOrEqual(decimal.Zero) {
				return httpx.ErrValidation.WithDetails(
					map[string]any{"allocations." + strconv.Itoa(i) + ".amount": "positive decimal required"})
			}
			if amt.GreaterThan(balance) {
				return ErrOverAllocate
			}
			allocated = allocated.Add(amt)
			if allocated.GreaterThan(amount) {
				return ErrOverAllocate
			}
			targets = append(targets, allocTarget{saleID: saleID, amount: amt})
		}
		if err := s.repo.InsertPayment(ctx, tx, &p); err != nil {
			return err
		}
		for _, t := range targets {
			if err := s.AllocateInTx(ctx, tx, actor.TenantID, p.ID, t.saleID, t.amount); err != nil {
				return err
			}
			if err := s.sales.RecomputePaidInTx(ctx, tx, t.saleID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return Payment{}, err
	}
	return s.repo.ByPublicID(ctx, actor.TenantID, p.PublicID)
}

// Void reverses a posted payment (credit collection mistake) — allocations go
// with it; affected sales recompute their paid cache.
func (s *Service) Void(ctx context.Context, actor identity.Actor, pub string) (Payment, error) {
	if !actor.Can(PermVoid) {
		return Payment{}, ErrPermDenied
	}
	err := db.WithTxRetry(ctx, s.conn, 3, func(tx *sqlx.Tx) error {
		p, err := s.repo.ByPublicIDForUpdate(ctx, tx, actor.TenantID, pub)
		if db.IsNotFound(err) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if p.Status != StatusPosted {
			return ErrNotPosted
		}
		var saleIDs []uint64
		if err := tx.SelectContext(ctx, &saleIDs,
			`SELECT sale_id FROM payment_allocations WHERE payment_id=?`, p.ID); err != nil {
			return err
		}
		if err := s.repo.VoidPayment(ctx, tx, p.ID); err != nil {
			return err
		}
		for _, sid := range saleIDs {
			if err := s.sales.RecomputePaidInTx(ctx, tx, sid); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return Payment{}, err
	}
	return s.repo.ByPublicID(ctx, actor.TenantID, pub)
}

// Get loads one payment.
func (s *Service) Get(ctx context.Context, actor identity.Actor, pub string) (Payment, error) {
	p, err := s.repo.ByPublicID(ctx, actor.TenantID, pub)
	if db.IsNotFound(err) {
		return p, ErrNotFound
	}
	return p, err
}

// List filters payments.
func (s *Service) List(ctx context.Context, actor identity.Actor, f Filter, pg httpx.Page) ([]Payment, int, error) {
	return s.repo.List(ctx, actor.TenantID, f, pg)
}
