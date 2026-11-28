package users

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
)

// UserRepo is the global users data store — identity, credentials, MFA.
// Tenant-scoping lives on memberships, not on users.
type UserRepo struct {
	db db.Querier
}

// NewUserRepo builds a UserRepo.
func NewUserRepo(conn *sqlx.DB) *UserRepo {
	return &UserRepo{db: conn}
}

// InTx runs fn with a repo bound to one transaction.
func (r *UserRepo) InTx(ctx context.Context, conn *sqlx.DB, fn func(txr *UserRepo) error) error {
	return db.WithTx(ctx, conn, func(tx *sqlx.Tx) error { return fn(&UserRepo{db: tx}) })
}

const userCols = `id, public_id, first_name, middle_name, last_name, email, phone,
	password_hash, status, totp_secret, totp_enabled, recovery_codes,
	last_login_at, created_at, updated_at`

// Create inserts a user.
func (r *UserRepo) Create(ctx context.Context, u *User) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO users (public_id, first_name, middle_name, last_name, email, phone, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		u.PublicID, u.FirstName, u.MiddleName, u.LastName, u.Email, u.Phone, u.Status)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	u.ID = db.U64(id)
	fresh, err := r.ByID(ctx, u.ID)
	if err != nil {
		return err
	}
	*u = fresh
	return nil
}

// ByID loads a user by internal id.
func (r *UserRepo) ByID(ctx context.Context, id uint64) (User, error) {
	var u User
	err := r.db.GetContext(ctx, &u,
		`SELECT `+userCols+` FROM users WHERE id = ?`, id)
	return u, err
}

// ByEmail loads a user by email (sign-in, invitations).
func (r *UserRepo) ByEmail(ctx context.Context, email string) (User, error) {
	var u User
	err := r.db.GetContext(ctx, &u,
		`SELECT `+userCols+` FROM users WHERE email = ?`, email)
	return u, err
}

// EmailExists reports whether email is used by another user.
func (r *UserRepo) EmailExists(ctx context.Context, email string, excludeID uint64) (bool, error) {
	var n int
	err := r.db.GetContext(ctx, &n,
		`SELECT COUNT(*) FROM users WHERE email = ? AND id <> ?`, email, excludeID)
	return n > 0, err
}

// SetPassword stores a new argon2 hash (or clears it with NULL).
func (r *UserRepo) SetPassword(ctx context.Context, id uint64, hash *string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE users SET password_hash = ? WHERE id = ?`, hash, id)
	return err
}

// SetStatus activates or disables the global account.
func (r *UserRepo) SetStatus(ctx context.Context, id uint64, status string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE users SET status = ? WHERE id = ?`, status, id)
	return err
}

// SetTOTP stores or clears the TOTP secret and recovery-code hashes.
func (r *UserRepo) SetTOTP(ctx context.Context, id uint64, secret *string, enabled bool, codes []byte) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE users SET totp_secret = ?, totp_enabled = ?, recovery_codes = ? WHERE id = ?`,
		secret, enabled, codes, id)
	return err
}

// UpdateRecoveryCodes replaces the unused recovery-code hashes after one was spent.
func (r *UserRepo) UpdateRecoveryCodes(ctx context.Context, id uint64, codes []byte) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE users SET recovery_codes = ? WHERE id = ?`, codes, id)
	return err
}

// TouchLastLogin stamps the last successful sign-in.
func (r *UserRepo) TouchLastLogin(ctx context.Context, id uint64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE users SET last_login_at = ? WHERE id = ?`, time.Now(), id)
	return err
}

// MembershipRepo is the tenant_memberships data store.
type MembershipRepo struct {
	db db.Querier
}

// NewMembershipRepo builds a MembershipRepo.
func NewMembershipRepo(conn *sqlx.DB) *MembershipRepo {
	return &MembershipRepo{db: conn}
}

const membershipCols = `id, tenant_id, user_id, role, is_owner, all_branches,
	status, invited_by, joined_at, created_at, updated_at`

// Create inserts a membership.
func (r *MembershipRepo) Create(ctx context.Context, m *Membership) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO tenant_memberships
		 (tenant_id, user_id, role, is_owner, all_branches, status, invited_by, joined_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		m.TenantID, m.UserID, m.Role, m.IsOwner, m.AllBranches, m.Status, m.InvitedBy, m.JoinedAt)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	m.ID = db.U64(id)
	fresh, err := r.ByID(ctx, m.ID)
	if err != nil {
		return err
	}
	*m = fresh
	return nil
}

// ByID loads a membership by internal id.
func (r *MembershipRepo) ByID(ctx context.Context, id uint64) (Membership, error) {
	var m Membership
	err := r.db.GetContext(ctx, &m,
		`SELECT `+membershipCols+` FROM tenant_memberships WHERE id = ?`, id)
	return m, err
}

// Get loads the membership of userID in tenantID.
func (r *MembershipRepo) Get(ctx context.Context, tenantID, userID uint64) (Membership, error) {
	var m Membership
	err := r.db.GetContext(ctx, &m,
		`SELECT `+membershipCols+` FROM tenant_memberships WHERE tenant_id = ? AND user_id = ?`,
		tenantID, userID)
	return m, err
}

// TenantMember is the membership + tenant info used for the switch-tenant list.
type TenantMember struct {
	Membership
	TenantPublicID string `db:"tenant_public_id"`
	TenantName     string `db:"tenant_name"`
	TenantSlug     string `db:"tenant_slug"`
	TenantStatus   string `db:"tenant_status"`
}

// ByUserPublicID loads the membership of a user's public id within a tenant —
// the key staff endpoints operate on.
func (r *MembershipRepo) ByUserPublicID(ctx context.Context, tenantID uint64, userPublicID string) (Membership, error) {
	var m Membership
	err := r.db.GetContext(ctx, &m,
		`SELECT m.id, m.tenant_id, m.user_id, m.role, m.is_owner, m.all_branches,
		        m.status, m.invited_by, m.joined_at, m.created_at, m.updated_at
		 FROM tenant_memberships m JOIN users u ON u.id = m.user_id
		 WHERE m.tenant_id = ? AND u.public_id = ?`, tenantID, userPublicID)
	return m, err
}

// ForUser lists the user's memberships with their tenants, newest first.
func (r *MembershipRepo) ForUser(ctx context.Context, userID uint64) ([]TenantMember, error) {
	var out []TenantMember
	err := r.db.SelectContext(ctx, &out,
		`SELECT m.id, m.tenant_id, m.user_id, m.role, m.is_owner, m.all_branches,
		        m.status, m.invited_by, m.joined_at, m.created_at, m.updated_at,
		        t.public_id AS tenant_public_id, t.name AS tenant_name,
		        t.slug AS tenant_slug, t.status AS tenant_status
		 FROM tenant_memberships m JOIN tenants t ON t.id = m.tenant_id
		 WHERE m.user_id = ? ORDER BY t.name`, userID)
	return out, err
}

// ListMembers returns a page of tenant staff (membership + user fields).
func (r *MembershipRepo) ListMembers(ctx context.Context, tenantID uint64, query string, p httpx.Page) ([]MemberView, int, error) {
	where := ` WHERE m.tenant_id = ?`
	args := []any{tenantID}
	if query != "" {
		where += ` AND (u.first_name LIKE ? OR u.last_name LIKE ? OR u.email LIKE ?)`
		like := "%" + query + "%"
		args = append(args, like, like, like)
	}
	var total int
	if err := r.db.GetContext(ctx, &total,
		`SELECT COUNT(*) FROM tenant_memberships m JOIN users u ON u.id = m.user_id`+where, args...); err != nil {
		return nil, 0, err
	}
	var out []MemberView
	err := r.db.SelectContext(ctx, &out,
		`SELECT m.id, m.tenant_id, m.user_id, m.role, m.is_owner, m.all_branches,
		        m.status, m.invited_by, m.joined_at, m.created_at, m.updated_at,
		        u.public_id, u.first_name, u.middle_name, u.last_name, u.email, u.phone,
		        u.status AS user_status, u.last_login_at
		 FROM tenant_memberships m JOIN users u ON u.id = m.user_id`+where+
			` ORDER BY u.last_name, u.first_name LIMIT ? OFFSET ?`,
		append(args, p.Limit(), p.Offset())...)
	return out, total, err
}

// SetRole changes the membership role.
func (r *MembershipRepo) SetRole(ctx context.Context, id uint64, role string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tenant_memberships SET role = ? WHERE id = ?`, role, id)
	return err
}

// SetStatus activates or disables the membership.
func (r *MembershipRepo) SetStatus(ctx context.Context, id uint64, status string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tenant_memberships SET status = ? WHERE id = ?`, status, id)
	return err
}

// CountActiveOwners counts active owner memberships of a tenant (last-owner guard).
func (r *MembershipRepo) CountActiveOwners(ctx context.Context, tenantID uint64) (int, error) {
	var n int
	err := r.db.GetContext(ctx, &n,
		`SELECT COUNT(*) FROM tenant_memberships
		 WHERE tenant_id = ? AND is_owner = 1 AND status = 'active'`, tenantID)
	return n, err
}

// CountActiveMembers counts active memberships (plan seat limit, Phase 2).
func (r *MembershipRepo) CountActiveMembers(ctx context.Context, tenantID uint64) (int, error) {
	var n int
	err := r.db.GetContext(ctx, &n,
		`SELECT COUNT(*) FROM tenant_memberships WHERE tenant_id = ? AND status = 'active'`, tenantID)
	return n, err
}

// UserBranchIDs returns the branch ids a member may access (empty when the
// membership is all_branches — checked by the caller).
func (r *MembershipRepo) UserBranchIDs(ctx context.Context, tenantID, userID uint64) ([]uint64, error) {
	var out []uint64
	err := r.db.SelectContext(ctx, &out,
		`SELECT branch_id FROM member_branches WHERE tenant_id = ? AND user_id = ?
		 UNION
		 SELECT bgb.branch_id FROM member_groups mg
		 JOIN branch_group_branches bgb ON bgb.tenant_id = mg.tenant_id AND bgb.group_id = mg.group_id
		 WHERE mg.tenant_id = ? AND mg.user_id = ?`, tenantID, userID, tenantID, userID)
	return out, err
}

// SetAllBranches updates the membership's all_branches flag.
func (r *MembershipRepo) SetAllBranches(ctx context.Context, id uint64, all bool) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tenant_memberships SET all_branches = ? WHERE id = ?`, all, id)
	return err
}

// BranchAccess maps user_id → branch public ids for every scoped member.
func (r *MembershipRepo) BranchAccess(ctx context.Context, tenantID uint64) (map[uint64][]string, error) {
	rows := []struct {
		UserID   uint64 `db:"user_id"`
		PublicID string `db:"public_id"`
	}{}
	if err := r.db.SelectContext(ctx, &rows,
		`SELECT mb.user_id, b.public_id FROM member_branches mb
		 JOIN branches b ON b.tenant_id = mb.tenant_id AND b.id = mb.branch_id
		 WHERE mb.tenant_id = ?`, tenantID); err != nil {
		return nil, err
	}
	out := map[uint64][]string{}
	for _, row := range rows {
		out[row.UserID] = append(out[row.UserID], row.PublicID)
	}
	return out, nil
}

// SetGroups replaces a member's branch-group scope.
func (r *MembershipRepo) SetGroups(ctx context.Context, tenantID, userID uint64, ids []uint64) error {
	if _, err := r.db.ExecContext(ctx,
		`DELETE FROM member_groups WHERE tenant_id = ? AND user_id = ?`, tenantID, userID); err != nil {
		return err
	}
	for _, g := range ids {
		if _, err := r.db.ExecContext(ctx,
			`INSERT INTO member_groups (tenant_id, user_id, group_id) VALUES (?, ?, ?)`,
			tenantID, userID, g); err != nil {
			return err
		}
	}
	return nil
}

// GroupAccess maps user_id → group public ids for every scoped member.
func (r *MembershipRepo) GroupAccess(ctx context.Context, tenantID uint64) (map[uint64][]string, error) {
	rows := []struct {
		UserID   uint64 `db:"user_id"`
		PublicID string `db:"public_id"`
	}{}
	if err := r.db.SelectContext(ctx, &rows,
		`SELECT mg.user_id, g.public_id FROM member_groups mg
		 JOIN branch_groups g ON g.tenant_id = mg.tenant_id AND g.id = mg.group_id
		 WHERE mg.tenant_id = ?`, tenantID); err != nil {
		return nil, err
	}
	out := map[uint64][]string{}
	for _, row := range rows {
		out[row.UserID] = append(out[row.UserID], row.PublicID)
	}
	return out, nil
}

// SetBranches replaces a member's branch access list (all_branches = 0).
func (r *MembershipRepo) SetBranches(ctx context.Context, tenantID, userID uint64, ids []uint64) error {
	if _, err := r.db.ExecContext(ctx,
		`DELETE FROM member_branches WHERE tenant_id = ? AND user_id = ?`, tenantID, userID); err != nil {
		return err
	}
	for _, b := range ids {
		if _, err := r.db.ExecContext(ctx,
			`INSERT INTO member_branches (tenant_id, user_id, branch_id) VALUES (?, ?, ?)`,
			tenantID, userID, b); err != nil {
			return err
		}
	}
	return nil
}
