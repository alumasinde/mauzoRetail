// Package supportaccess implements platform support sessions: explicit,
// time-boxed, audited access into one tenant — never implicit (guide.md §12,
// permissions.md §3). A grant is issued by a platform operator for a reason,
// then "opened" into a read-only session that every tenant request rechecks.
package supportaccess

import "time"

// Grant is a time-boxed, revocable support-access approval.
type Grant struct {
	ID             uint64     `db:"id"`
	PublicID       string     `db:"public_id"`
	TenantID       uint64     `db:"tenant_id"`
	PlatformUserID uint64     `db:"platform_user_id"`
	Reason         string     `db:"reason"`
	GrantedAt      time.Time  `db:"granted_at"`
	ExpiresAt      time.Time  `db:"expires_at"`
	RevokedAt      *time.Time `db:"revoked_at"`
	CreatedAt      time.Time  `db:"created_at"`
}

const grantCols = `id, public_id, tenant_id, platform_user_id, reason,
	granted_at, expires_at, revoked_at, created_at`
