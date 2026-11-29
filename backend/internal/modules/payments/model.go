// Package payments owns the tender registry (payment_methods) and customer
// payments with their sale allocations. Sale checkout writes through
// PostInTx so a sale and its payments commit in the same transaction.
package payments

import (
	"time"

	"github.com/shopspring/decimal"
)

// Method kinds drive behaviour (cash-session splits, reference requirements).
const (
	KindCash        = "cash"
	KindMobileMoney = "mobile_money"
	KindCard        = "card"
	KindBank        = "bank"
	KindOther       = "other"
)

// PaymentMethod is one configured tender.
type PaymentMethod struct {
	ID                uint64    `db:"id"`
	TenantID          uint64    `db:"tenant_id"`
	Code              string    `db:"code"`
	Kind              string    `db:"kind"`
	Label             string    `db:"label"`
	RequiresReference bool      `db:"requires_reference"`
	Enabled           bool      `db:"enabled"`
	SortOrder         int       `db:"sort_order"`
	CreatedAt         time.Time `db:"created_at"`
}

// Payment statuses.
const (
	StatusPosted  = "posted"
	StatusPending = "pending"
	StatusVoided  = "voided"
	StatusFailed  = "failed"
)

// Payment is money received from a customer. Allocations link it to the
// sale(s) it settles; the unallocated remainder is an advance/credit balance.
type Payment struct {
	ID         uint64          `db:"id"`
	TenantID   uint64          `db:"tenant_id"`
	PublicID   string          `db:"public_id"`
	MethodID   uint64          `db:"method_id"`
	CustomerID *uint64         `db:"customer_id"`
	SessionID  *uint64         `db:"session_id"`
	Amount     decimal.Decimal `db:"amount"`
	Currency   string          `db:"currency"`
	Reference  *string         `db:"reference"`
	Status     string          `db:"status"`
	ReceivedBy uint64          `db:"received_by"`
	PaidAt     time.Time       `db:"paid_at"`
	Note       *string         `db:"note"`
	CreatedAt  time.Time       `db:"created_at"`

	// Joined fields (reads only).
	MethodCode  string `db:"method_code"`
	MethodKind  string `db:"method_kind"`
	MethodLabel string `db:"method_label"`

	Allocations []Allocation `db:"-"`
}

// Allocation links part of a payment to one sale.
type Allocation struct {
	ID        uint64          `db:"id"`
	TenantID  uint64          `db:"tenant_id"`
	PaymentID uint64          `db:"payment_id"`
	SaleID    uint64          `db:"sale_id"`
	Amount    decimal.Decimal `db:"amount"`
	VoidedAt  *time.Time      `db:"voided_at"`
	CreatedAt time.Time       `db:"created_at"`

	// Joined display fields.
	SalePublicID string `db:"sale_public_id"`
	SaleNo       string `db:"sale_no"`
}

// SessionTotals is the cash-vs-M-Pesa split for a till session (derived from
// posted payments; cash = kind 'cash', mpesa = kind 'mobile_money').
type SessionTotals struct {
	Cash  decimal.Decimal
	Mpesa decimal.Decimal
	Card  decimal.Decimal
	Bank  decimal.Decimal
	Other decimal.Decimal
	Total decimal.Decimal
}
