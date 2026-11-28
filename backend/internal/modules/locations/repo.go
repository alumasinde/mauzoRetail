package locations

import (
	"context"

	"github.com/jmoiron/sqlx"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/security"
)

// Repo is the locations data store.
type Repo struct {
	db *sqlx.DB
}

// NewRepo builds a Repo.
func NewRepo(conn *sqlx.DB) *Repo { return &Repo{db: conn} }

const locationCols = `l.id, l.tenant_id, l.branch_id, l.public_id, l.code, l.name,
	l.type, l.is_default, l.status, l.created_at, b.name AS branch_name`

// Create inserts a location.
func (r *Repo) Create(ctx context.Context, l *Location) error {
	l.PublicID = security.NewPublicID()
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO locations (tenant_id, branch_id, public_id, code, name, type, is_default, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		l.TenantID, l.BranchID, l.PublicID, l.Code, l.Name, l.Type, l.IsDefault, l.Status)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	l.ID = db.U64(id)
	return err
}

// List returns every location for a tenant, joined with branch names.
func (r *Repo) List(ctx context.Context, tenantID uint64) ([]Location, error) {
	var out []Location
	err := r.db.SelectContext(ctx, &out,
		`SELECT `+locationCols+` FROM locations l
		 JOIN branches b ON b.id = l.branch_id AND b.tenant_id = l.tenant_id
		 WHERE l.tenant_id = ? ORDER BY b.name, l.is_default DESC, l.name`, tenantID)
	return out, err
}

// DefaultExists reports whether the branch already has a default location.
func (r *Repo) DefaultExists(ctx context.Context, tenantID, branchID uint64) (bool, error) {
	var n int
	err := r.db.GetContext(ctx, &n,
		`SELECT COUNT(*) FROM locations WHERE tenant_id = ? AND branch_id = ? AND is_default = 1`,
		tenantID, branchID)
	return n > 0, err
}

// Update renames/retypes a location or toggles its status.
func (r *Repo) Update(ctx context.Context, tenantID uint64, publicID, name, typ, status string) (Location, error) {
	_, err := r.db.ExecContext(ctx,
		`UPDATE locations SET name = ?, type = ?, status = ? WHERE tenant_id = ? AND public_id = ?`,
		name, typ, status, tenantID, publicID)
	if err != nil {
		return Location{}, err
	}
	var l Location
	err = r.db.GetContext(ctx, &l,
		`SELECT `+locationCols+` FROM locations l
		 JOIN branches b ON b.id = l.branch_id AND b.tenant_id = l.tenant_id
		 WHERE l.tenant_id = ? AND l.public_id = ?`, tenantID, publicID)
	return l, err
}

// IsNotFound re-exports db.IsNotFound for callers.
func IsNotFound(err error) bool { return db.IsNotFound(err) }
