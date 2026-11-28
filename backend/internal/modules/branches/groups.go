package branches

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/security"
)

// Group is a named collection of branches (a region or format). Members may
// be scoped to groups as well as single branches.
type Group struct {
	ID        uint64    `db:"id"`
	TenantID  uint64    `db:"tenant_id"`
	PublicID  string    `db:"public_id"`
	Name      string    `db:"name"`
	CreatedAt time.Time `db:"created_at"`

	BranchIDs   []uint64 `db:"-"` // filled on Get/List
	BranchNames []string `db:"-"`
}

// ErrGroupNotFound is returned for unknown groups.
var ErrGroupNotFound = httpx.NewError(404, "branch_group_not_found", "Branch group not found.")

// GroupRepo owns branch_groups and branch_group_branches.
type GroupRepo struct {
	q db.Querier
}

// NewGroupRepo builds a GroupRepo.
func NewGroupRepo(conn *sqlx.DB) *GroupRepo { return &GroupRepo{q: conn} }

// List returns a tenant's groups with their branch ids.
func (r *GroupRepo) List(ctx context.Context, tenantID uint64) ([]Group, error) {
	var out []Group
	if err := r.q.SelectContext(ctx, &out,
		`SELECT * FROM branch_groups WHERE tenant_id = ? ORDER BY name`, tenantID); err != nil {
		return nil, err
	}
	for i := range out {
		ids, err := r.branchIDs(ctx, tenantID, out[i].ID)
		if err != nil {
			return nil, err
		}
		out[i].BranchIDs = ids
	}
	return out, nil
}

// ByPublicID loads one group with its branch ids.
func (r *GroupRepo) ByPublicID(ctx context.Context, tenantID uint64, publicID string) (Group, error) {
	var g Group
	err := r.q.GetContext(ctx, &g,
		`SELECT * FROM branch_groups WHERE tenant_id = ? AND public_id = ?`, tenantID, publicID)
	if err != nil {
		return g, err
	}
	g.BranchIDs, err = r.branchIDs(ctx, tenantID, g.ID)
	return g, err
}

// GroupIDByPublicID resolves a public id within the tenant.
func (r *GroupRepo) GroupIDByPublicID(ctx context.Context, tenantID uint64, publicID string) (uint64, error) {
	var id uint64
	err := r.q.GetContext(ctx, &id,
		`SELECT id FROM branch_groups WHERE tenant_id = ? AND public_id = ?`, tenantID, publicID)
	return id, err
}

func (r *GroupRepo) branchIDs(ctx context.Context, tenantID, groupID uint64) ([]uint64, error) {
	var ids []uint64
	err := r.q.SelectContext(ctx, &ids,
		`SELECT branch_id FROM branch_group_branches WHERE tenant_id = ? AND group_id = ? ORDER BY branch_id`,
		tenantID, groupID)
	return ids, err
}

// Create inserts a group.
func (r *GroupRepo) Create(ctx context.Context, g *Group) error {
	g.PublicID = security.NewPublicID()
	res, err := r.q.ExecContext(ctx,
		`INSERT INTO branch_groups (tenant_id, public_id, name) VALUES (?, ?, ?)`,
		g.TenantID, g.PublicID, g.Name)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	g.ID = db.U64(id)
	return nil
}

// Update renames a group.
func (r *GroupRepo) Update(ctx context.Context, tenantID, id uint64, name string) error {
	_, err := r.q.ExecContext(ctx,
		`UPDATE branch_groups SET name = ? WHERE tenant_id = ? AND id = ?`, name, tenantID, id)
	return err
}

// Delete removes a group (its branch links cascade).
func (r *GroupRepo) Delete(ctx context.Context, tenantID, id uint64) error {
	_, err := r.q.ExecContext(ctx,
		`DELETE FROM branch_groups WHERE tenant_id = ? AND id = ?`, tenantID, id)
	return err
}

// SetBranches replaces a group's branch list.
func (r *GroupRepo) SetBranches(ctx context.Context, tenantID, groupID uint64, ids []uint64) error {
	if _, err := r.q.ExecContext(ctx,
		`DELETE FROM branch_group_branches WHERE tenant_id = ? AND group_id = ?`, tenantID, groupID); err != nil {
		return err
	}
	for _, b := range ids {
		if _, err := r.q.ExecContext(ctx,
			`INSERT INTO branch_group_branches (tenant_id, group_id, branch_id) VALUES (?, ?, ?)`,
			tenantID, groupID, b); err != nil {
			return err
		}
	}
	return nil
}
