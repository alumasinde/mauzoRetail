package users

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
)

// Invitation is a pending email invite to join a tenant. On accept the user
// row is created (new person) or reused (existing account → new membership).
type Invitation struct {
	ID             uint64     `db:"id"`
	TenantID       uint64     `db:"tenant_id"`
	PublicID       string     `db:"public_id"`
	Email          string     `db:"email"`
	FirstName      string     `db:"first_name"`
	MiddleName     *string    `db:"middle_name"`
	LastName       string     `db:"last_name"`
	Role           string     `db:"role"`
	TokenHash      string     `db:"token_hash"`
	InvitedBy      uint64     `db:"invited_by"`
	ExpiresAt      time.Time  `db:"expires_at"`
	AcceptedAt     *time.Time `db:"accepted_at"`
	AcceptedUserID *uint64    `db:"accepted_user_id"`
	RevokedAt      *time.Time `db:"revoked_at"`
	CreatedAt      time.Time  `db:"created_at"`
}

// InvitationRepo is the tenant_invitations data store.
type InvitationRepo struct {
	db db.Querier
}

// NewInvitationRepo builds an InvitationRepo.
func NewInvitationRepo(conn *sqlx.DB) *InvitationRepo {
	return &InvitationRepo{db: conn}
}

// InTx runs fn with a repo bound to one transaction.
func (r *InvitationRepo) InTx(ctx context.Context, conn *sqlx.DB, fn func(txr *InvitationRepo) error) error {
	return db.WithTx(ctx, conn, func(tx *sqlx.Tx) error { return fn(&InvitationRepo{db: tx}) })
}

const invCols = `id, tenant_id, public_id, email, first_name, middle_name, last_name,
	role, token_hash, invited_by, expires_at, accepted_at, accepted_user_id,
	revoked_at, created_at`

// Create inserts an invitation.
func (r *InvitationRepo) Create(ctx context.Context, inv *Invitation) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO tenant_invitations
		 (tenant_id, public_id, email, first_name, middle_name, last_name, role,
		  token_hash, invited_by, expires_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		inv.TenantID, inv.PublicID, inv.Email, inv.FirstName, inv.MiddleName,
		inv.LastName, inv.Role, inv.TokenHash, inv.InvitedBy, inv.ExpiresAt)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	inv.ID = db.U64(id)
	return nil
}

// ByTokenHash loads an invitation by the stored token hash.
func (r *InvitationRepo) ByTokenHash(ctx context.Context, hash string) (Invitation, error) {
	var inv Invitation
	err := r.db.GetContext(ctx, &inv,
		`SELECT `+invCols+` FROM tenant_invitations WHERE token_hash = ?`, hash)
	return inv, err
}

// ByPublicID loads an invitation by its API id within a tenant.
func (r *InvitationRepo) ByPublicID(ctx context.Context, tenantID uint64, publicID string) (Invitation, error) {
	var inv Invitation
	err := r.db.GetContext(ctx, &inv,
		`SELECT `+invCols+` FROM tenant_invitations WHERE tenant_id = ? AND public_id = ?`,
		tenantID, publicID)
	return inv, err
}

// HasPendingForEmail reports whether a live invite already targets this email.
func (r *InvitationRepo) HasPendingForEmail(ctx context.Context, tenantID uint64, email string) (bool, error) {
	var n int
	err := r.db.GetContext(ctx, &n,
		`SELECT COUNT(*) FROM tenant_invitations
		 WHERE tenant_id = ? AND email = ? AND accepted_at IS NULL
		   AND revoked_at IS NULL AND expires_at > NOW(3)`, tenantID, email)
	return n > 0, err
}

// ListForTenant returns a page of invitations, newest first.
func (r *InvitationRepo) ListForTenant(ctx context.Context, tenantID uint64, p httpx.Page) ([]Invitation, int, error) {
	var total int
	if err := r.db.GetContext(ctx, &total,
		`SELECT COUNT(*) FROM tenant_invitations WHERE tenant_id = ?`, tenantID); err != nil {
		return nil, 0, err
	}
	var out []Invitation
	err := r.db.SelectContext(ctx, &out,
		`SELECT `+invCols+` FROM tenant_invitations WHERE tenant_id = ?
		 ORDER BY created_at DESC LIMIT ? OFFSET ?`, tenantID, p.Limit(), p.Offset())
	return out, total, err
}

// MarkAccepted stamps the invitation consumed. Returns false when already
// accepted/revoked — an invite can be redeemed at most once.
func (r *InvitationRepo) MarkAccepted(ctx context.Context, id, userID uint64, now time.Time) (bool, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE tenant_invitations SET accepted_at = ?, accepted_user_id = ?
		 WHERE id = ? AND accepted_at IS NULL AND revoked_at IS NULL`,
		now, userID, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// Revoke cancels a pending invitation.
func (r *InvitationRepo) Revoke(ctx context.Context, id uint64, now time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tenant_invitations SET revoked_at = ?
		 WHERE id = ? AND accepted_at IS NULL AND revoked_at IS NULL`, now, id)
	return err
}
