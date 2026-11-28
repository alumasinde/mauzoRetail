package approvals

import (
	"context"

	"github.com/shopspring/decimal"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
	"mauzoretail/internal/core/security"
)

// Service is the approval engine.
type Service struct {
	repo *Repo
}

// NewService builds a Service.
func NewService(repo *Repo) *Service { return &Service{repo: repo} }

// Errors.
var (
	ErrNotPending   = httpx.NewError(409, "approval_not_pending", "This request was already decided.")
	ErrSelfApprove  = httpx.NewError(403, "approval_self", "You cannot approve your own request.")
	ErrApproverPerm = httpx.NewError(403, "approval_no_permission", "You do not hold the approver permission for this action.")
	ErrNoPolicy     = httpx.NewError(404, "approval_policy_not_found", "No approval policy exists for this action.")
)

// Needs reports whether an action at the given amount/percent requires a
// request: no policy, or the values fall inside every set threshold, means
// the action may proceed immediately.
func (s *Service) Needs(ctx context.Context, tenantID uint64, action string, amount, percent decimal.NullDecimal) (bool, error) {
	p, err := s.repo.PolicyFor(ctx, tenantID, action)
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if p.ThresholdAmount.Valid && (!amount.Valid || !amount.Decimal.GreaterThan(p.ThresholdAmount.Decimal)) {
		return false, nil
	}
	if p.ThresholdPercent.Valid && (!percent.Valid || !percent.Decimal.GreaterThan(p.ThresholdPercent.Decimal)) {
		return false, nil
	}
	return true, nil
}

// Require creates a pending request when the action needs one. Returns
// (request, needed): when needed is false the caller may proceed at once.
func (s *Service) Require(ctx context.Context, a identity.Actor, action, entityType, entityID string, payload []byte, amount, percent decimal.NullDecimal) (*Request, bool, error) {
	needed, err := s.Needs(ctx, a.TenantID, action, amount, percent)
	if err != nil || !needed {
		return nil, needed, err
	}
	p, _ := s.repo.PolicyFor(ctx, a.TenantID, action)
	req := &Request{
		TenantID: a.TenantID, PublicID: security.NewPublicID(), Action: action,
		EntityType: entityType, EntityID: entityID, Payload: payload,
		Status: StatusPending, RequestedBy: a.ID,
	}
	if p.ID != 0 {
		req.PolicyID = &p.ID
	}
	if err := s.repo.Insert(ctx, req); err != nil {
		return nil, false, err
	}
	return req, true, nil
}

// ListPolicies returns the tenant's policies.
func (s *Service) ListPolicies(ctx context.Context, tenantID uint64) ([]Policy, error) {
	return s.repo.Policies(ctx, tenantID)
}

// PolicyInput is a policy upsert.
type PolicyInput struct {
	Action             string           `json:"action"`
	ThresholdAmount    *decimal.Decimal `json:"threshold_amount"`
	ThresholdPercent   *decimal.Decimal `json:"threshold_percent"`
	ApproverPermission string           `json:"approver_permission"`
}

// SetPolicy upserts the policy for an action (validated by the caller).
func (s *Service) SetPolicy(ctx context.Context, tenantID uint64, in PolicyInput) error {
	p := Policy{
		TenantID: tenantID, Action: in.Action,
		ApproverPermission: in.ApproverPermission,
	}
	if in.ThresholdAmount != nil {
		p.ThresholdAmount = decimal.NullDecimal{Decimal: *in.ThresholdAmount, Valid: true}
	}
	if in.ThresholdPercent != nil {
		p.ThresholdPercent = decimal.NullDecimal{Decimal: *in.ThresholdPercent, Valid: true}
	}
	return s.repo.UpsertPolicy(ctx, &p)
}

// DeletePolicy removes a policy.
func (s *Service) DeletePolicy(ctx context.Context, tenantID uint64, action string) error {
	return s.repo.DeletePolicy(ctx, tenantID, action)
}

// List requests, optionally by status.
func (s *Service) List(ctx context.Context, tenantID uint64, status string) ([]Request, error) {
	return s.repo.List(ctx, tenantID, status)
}

// Decide approves or rejects a pending request. The decider must hold the
// policy's approver permission and must not be the requester.
func (s *Service) Decide(ctx context.Context, a identity.Actor, publicID, decision, note string) (Request, error) {
	req, err := s.repo.ByPublicID(ctx, a.TenantID, publicID)
	if err != nil {
		return Request{}, err
	}
	if req.Status != StatusPending {
		return Request{}, ErrNotPending
	}
	if req.RequestedBy == a.ID {
		return Request{}, ErrSelfApprove
	}
	if req.PolicyID != nil {
		p, err := s.repo.policyByID(ctx, *req.PolicyID)
		if err != nil {
			return Request{}, err
		}
		if p.ApproverPermission != "" && !a.Can(p.ApproverPermission) {
			return Request{}, ErrApproverPerm
		}
	}
	ok, err := s.repo.Decide(ctx, a.TenantID, req.ID, a.ID, decision, note)
	if err != nil {
		return Request{}, err
	}
	if !ok {
		return Request{}, ErrNotPending
	}
	return s.repo.ByPublicID(ctx, a.TenantID, publicID)
}
