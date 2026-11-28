package users

import (
	"time"

	"mauzoretail/pkg/names"
)

// User is a global identity — one person can be a member of several tenants
// (guide.md §5: tenant context comes from membership + explicit switch).
// Names are always normalised (first/middle/last, never a blob).
type User struct {
	ID            uint64     `db:"id"`
	PublicID      string     `db:"public_id"`
	FirstName     string     `db:"first_name"`
	MiddleName    *string    `db:"middle_name"`
	LastName      string     `db:"last_name"`
	Email         string     `db:"email"`
	Phone         *string    `db:"phone"`
	PasswordHash  *string    `db:"password_hash"`
	Status        string     `db:"status"`
	TOTPSecret    *string    `db:"totp_secret"`
	TOTPEnabled   bool       `db:"totp_enabled"`
	RecoveryCodes []byte     `db:"recovery_codes"`
	LastLoginAt   *time.Time `db:"last_login_at"`
	CreatedAt     time.Time  `db:"created_at"`
	UpdatedAt     time.Time  `db:"updated_at"`
}

// DisplayName is the "First Middle Last" presentation form.
func (u User) DisplayName() string {
	middle := ""
	if u.MiddleName != nil {
		middle = *u.MiddleName
	}
	return names.MustNormalise(u.FirstName, middle, u.LastName).Display()
}

// Membership is the user ↔ tenant link carrying the per-tenant role and
// branch scope. Role is an authz template code until Phase 3 swaps it for a
// roles row.
type Membership struct {
	ID          uint64     `db:"id"`
	TenantID    uint64     `db:"tenant_id"`
	UserID      uint64     `db:"user_id"`
	Role        string     `db:"role"`
	IsOwner     bool       `db:"is_owner"`
	AllBranches bool       `db:"all_branches"`
	Status      string     `db:"status"`
	InvitedBy   *uint64    `db:"invited_by"`
	JoinedAt    *time.Time `db:"joined_at"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at"`
}

// MemberView is the staff-list row: membership + user fields.
type MemberView struct {
	Membership
	PublicID    string     `db:"public_id"`
	FirstName   string     `db:"first_name"`
	MiddleName  *string    `db:"middle_name"`
	LastName    string     `db:"last_name"`
	Email       string     `db:"email"`
	Phone       *string    `db:"phone"`
	UserStatus  string     `db:"user_status"`
	LastLoginAt *time.Time `db:"last_login_at"`
	// BranchIDs/GroupIDs are filled for scoped members (public ids); not columns.
	BranchIDs []string `db:"-"`
	GroupIDs  []string `db:"-"`
}

// DisplayName for the member row.
func (m MemberView) DisplayName() string {
	middle := ""
	if m.MiddleName != nil {
		middle = *m.MiddleName
	}
	return names.MustNormalise(m.FirstName, middle, m.LastName).Display()
}
