// Package approvals is the generic multi-level approval engine. Modules call
// NeedsApproval before a sensitive action; when a policy matches they either
// proceed or record a pending request that a holder of the approver
// permission decides. Separation of duties is structural: the requester can
// never decide their own request.
package approvals

import (
	"time"

	"github.com/shopspring/decimal"
)

// Policy describes when an action needs sign-off and who may approve it.
type Policy struct {
	ID                 uint64              `db:"id" json:"-"`
	TenantID           uint64              `db:"tenant_id" json:"-"`
	Action             string              `db:"action" json:"action"`
	ThresholdAmount    decimal.NullDecimal `db:"threshold_amount" json:"threshold_amount"`
	ThresholdPercent   decimal.NullDecimal `db:"threshold_percent" json:"threshold_percent"`
	ApproverPermission string              `db:"approver_permission" json:"approver_permission"`
	CreatedAt          time.Time           `db:"created_at" json:"created_at"`
	UpdatedAt          time.Time           `db:"updated_at" json:"updated_at"`
}

// Request statuses.
const (
	StatusPending   = "pending"
	StatusApproved  = "approved"
	StatusRejected  = "rejected"
	StatusCancelled = "cancelled"
)

// Request is one pending or decided approval.
type Request struct {
	ID           uint64     `db:"id" json:"-"`
	TenantID     uint64     `db:"tenant_id" json:"-"`
	PublicID     string     `db:"public_id" json:"id"`
	PolicyID     *uint64    `db:"policy_id" json:"-"`
	Action       string     `db:"action" json:"action"`
	EntityType   string     `db:"entity_type" json:"entity_type"`
	EntityID     string     `db:"entity_id" json:"entity_id"`
	Payload      []byte     `db:"payload" json:"payload,omitempty"`
	Status       string     `db:"status" json:"status"`
	RequestedBy  uint64     `db:"requested_by" json:"-"`
	DecidedBy    *uint64    `db:"decided_by" json:"-"`
	DecidedAt    *time.Time `db:"decided_at" json:"decided_at,omitempty"`
	DecisionNote *string    `db:"decision_note" json:"decision_note,omitempty"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
}
