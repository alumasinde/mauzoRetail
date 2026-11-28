package supportaccess

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
)

// Repo persists support-access grants.
type Repo struct {
	db *sqlx.DB
}

// NewRepo builds a Repo.
func NewRepo(conn *sqlx.DB) *Repo {
	return &Repo{db: conn}
}

// Create inserts a grant.
func (r *Repo) Create(ctx context.Context, g *Grant) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO support_access_grants
		 (public_id, tenant_id, platform_user_id, reason, granted_at, expires_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		g.PublicID, g.TenantID, g.PlatformUserID, g.Reason, g.GrantedAt, g.ExpiresAt)
	if err != nil {
		return err
	}
	g.ID, err = lastID(res)
	return err
}

// ByPublicID loads a grant.
func (r *Repo) ByPublicID(ctx context.Context, publicID string) (Grant, error) {
	var g Grant
	err := r.db.GetContext(ctx, &g,
		`SELECT `+grantCols+` FROM support_access_grants WHERE public_id = ?`, publicID)
	return g, err
}

// List returns grants, optionally filtered to one tenant, newest first.
func (r *Repo) List(ctx context.Context, tenantID uint64, limit int) ([]Grant, error) {
	var out []Grant
	if tenantID != 0 {
		err := r.db.SelectContext(ctx, &out,
			`SELECT `+grantCols+` FROM support_access_grants
			 WHERE tenant_id = ? ORDER BY id DESC LIMIT ?`, tenantID, limit)
		return out, err
	}
	err := r.db.SelectContext(ctx, &out,
		`SELECT `+grantCols+` FROM support_access_grants ORDER BY id DESC LIMIT ?`, limit)
	return out, err
}

// Revoke marks a grant revoked.
func (r *Repo) Revoke(ctx context.Context, id uint64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE support_access_grants SET revoked_at = NOW(3)
		 WHERE id = ? AND revoked_at IS NULL`, id)
	return err
}

// ActiveGrantTenant returns the tenant of a still-live grant — unrevoked and
// unexpired. Called by auth on every support-session request; ErrNoRows means
// the grant is dead and the session must be rejected.
func (r *Repo) ActiveGrantTenant(ctx context.Context, grantID uint64) (uint64, error) {
	var tenantID uint64
	err := r.db.GetContext(ctx, &tenantID,
		`SELECT tenant_id FROM support_access_grants
		 WHERE id = ? AND revoked_at IS NULL AND expires_at > NOW(3)`, grantID)
	return tenantID, err
}

func lastID(res sql.Result) (uint64, error) {
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if id < 0 {
		return 0, errors.New("negative insert id")
	}
	return uint64(id), nil
}
