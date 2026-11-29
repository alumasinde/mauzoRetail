// Package pos owns the till surface: browser terminal registration, cash
// sessions (open → movements → blind close → review), scan and checkout.
// Checkout delegates to the sales module — the same single-transaction
// completion the back-office uses. Web POS refuses checkout when the API is
// unreachable; offline selling is exe-only.
package pos

import (
	"time"

	"github.com/shopspring/decimal"
)

// Session statuses.
const (
	SessionOpen     = "open"
	SessionClosed   = "closed"
	SessionReviewed = "reviewed"
)

// Movement kinds.
const (
	MovePayIn  = "pay_in"
	MovePayOut = "pay_out"
	MovePickup = "pickup"
)

// MovementKinds is the accepted set.
var MovementKinds = []string{MovePayIn, MovePayOut, MovePickup}

// CashSession is one till shift: float in, sales through, blind count out.
// expected_cash/variance freeze at close — the cashier only submits the count.
type CashSession struct {
	ID           uint64           `db:"id"`
	TenantID     uint64           `db:"tenant_id"`
	BranchID     uint64           `db:"branch_id"`
	TerminalID   uint64           `db:"terminal_id"`
	UserID       uint64           `db:"user_id"`
	PublicID     string           `db:"public_id"`
	Status       string           `db:"status"`
	FloatAmount  decimal.Decimal  `db:"float_amount"`
	CountedCash  *decimal.Decimal `db:"counted_cash"`
	ExpectedCash *decimal.Decimal `db:"expected_cash"`
	Variance     *decimal.Decimal `db:"variance"`
	OpenedAt     time.Time        `db:"opened_at"`
	ClosedAt     *time.Time       `db:"closed_at"`
	ReviewedBy   *uint64          `db:"reviewed_by"`
	ReviewedAt   *time.Time       `db:"reviewed_at"`
	ReviewNote   *string          `db:"review_note"`
	CreatedAt    time.Time        `db:"created_at"`

	// Joined display fields.
	BranchName   string `db:"branch_name"`
	TerminalName string `db:"terminal_name"`
	UserName     string `db:"user_name"`
}

// Movement is a manual cash event inside a session (never a sale receipt —
// those derive from payments).
type Movement struct {
	ID        uint64          `db:"id"`
	SessionID uint64          `db:"session_id"`
	Kind      string          `db:"kind"`
	Amount    decimal.Decimal `db:"amount"`
	Reason    string          `db:"reason"`
	ActorID   uint64          `db:"actor_id"`
	CreatedAt time.Time       `db:"created_at"`
}
