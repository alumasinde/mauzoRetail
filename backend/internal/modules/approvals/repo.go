package approvals

import (
	"context"

	"github.com/jmoiron/sqlx"

	"mauzoretail/internal/core/db"
)

// Repo owns approval_policies and approval_requests.
type Repo struct {
	q db.Querier
}

// NewRepo builds a Repo.
func NewRepo(conn *sqlx.DB) *Repo { return &Repo{q: conn} }

// Policies lists a tenant's policies.
func (r *Repo) Policies(ctx context.Context, tenantID uint64) ([]Policy, error) {
	var out []Policy
	err := r.q.SelectContext(ctx, &out,
		`SELECT * FROM approval_policies WHERE tenant_id = ? ORDER BY action`, tenantID)
	return out, err
}

// PolicyFor loads the policy governing an action, if any.
func (r *Repo) PolicyFor(ctx context.Context, tenantID uint64, action string) (Policy, error) {
	var p Policy
	err := r.q.GetContext(ctx, &p,
		`SELECT * FROM approval_policies WHERE tenant_id = ? AND action = ?`, tenantID, action)
	return p, err
}

// UpsertPolicy creates or updates the policy for an action.
func (r *Repo) UpsertPolicy(ctx context.Context, p *Policy) error {
	res, err := r.q.ExecContext(ctx,
		`INSERT INTO approval_policies (tenant_id, action, threshold_amount, threshold_percent, approver_permission)
		 VALUES (?, ?, ?, ?, ?)
		 ON DUPLICATE KEY UPDATE threshold_amount = VALUES(threshold_amount),
		   threshold_percent = VALUES(threshold_percent),
		   approver_permission = VALUES(approver_permission)`,
		p.TenantID, p.Action, p.ThresholdAmount, p.ThresholdPercent, p.ApproverPermission)
	if err != nil {
		return err
	}
	if id, e := res.LastInsertId(); e == nil && id != 0 {
		p.ID = db.U64(id)
	}
	return nil
}

// DeletePolicy removes the policy for an action.
func (r *Repo) DeletePolicy(ctx context.Context, tenantID uint64, action string) error {
	_, err := r.q.ExecContext(ctx,
		`DELETE FROM approval_policies WHERE tenant_id = ? AND action = ?`, tenantID, action)
	return err
}

// Insert stores a new pending request.
func (r *Repo) Insert(ctx context.Context, req *Request) error {
	res, err := r.q.ExecContext(ctx,
		`INSERT INTO approval_requests
		 (tenant_id, public_id, policy_id, action, entity_type, entity_id, payload, status, requested_by)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		req.TenantID, req.PublicID, req.PolicyID, req.Action, req.EntityType,
		req.EntityID, req.Payload, req.Status, req.RequestedBy)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	req.ID = db.U64(id)
	return nil
}

// ByPublicID loads one request.
func (r *Repo) ByPublicID(ctx context.Context, tenantID uint64, publicID string) (Request, error) {
	var req Request
	err := r.q.GetContext(ctx, &req,
		`SELECT * FROM approval_requests WHERE tenant_id = ? AND public_id = ?`, tenantID, publicID)
	return req, err
}

// List returns requests, optionally filtered by status.
func (r *Repo) List(ctx context.Context, tenantID uint64, status string) ([]Request, error) {
	var out []Request
	if status != "" {
		err := r.q.SelectContext(ctx, &out,
			`SELECT * FROM approval_requests WHERE tenant_id = ? AND status = ? ORDER BY id DESC LIMIT 200`, tenantID, status)
		return out, err
	}
	err := r.q.SelectContext(ctx, &out,
		`SELECT * FROM approval_requests WHERE tenant_id = ? ORDER BY id DESC LIMIT 200`, tenantID)
	return out, err
}

// Decide marks a pending request decided in one atomic update — the WHERE
// keeps it pending and blocks self-approval.
func (r *Repo) Decide(ctx context.Context, tenantID, id, decider uint64, status, note string) (bool, error) {
	res, err := r.q.ExecContext(ctx,
		`UPDATE approval_requests SET status = ?, decided_by = ?, decided_at = NOW(3), decision_note = ?
		 WHERE tenant_id = ? AND id = ? AND status = 'pending' AND requested_by <> ?`,
		status, decider, note, tenantID, id, decider)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}

// policyByID loads a policy row by id.
func (r *Repo) policyByID(ctx context.Context, id uint64) (Policy, error) {
	var p Policy
	err := r.q.GetContext(ctx, &p, `SELECT * FROM approval_policies WHERE id = ?`, id)
	return p, err
}
