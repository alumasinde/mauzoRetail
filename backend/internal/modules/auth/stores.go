package auth

import (
	"context"

	"github.com/jmoiron/sqlx"

	"mauzoretail/internal/core/authz"
	"mauzoretail/internal/modules/tenants"
	"mauzoretail/internal/modules/users"
)

// Adapters map the users/tenants repos onto the account interfaces the service
// consumes.

// PlatformAccountStore adapts users.PlatformUserRepo.
type PlatformAccountStore struct {
	repo *users.PlatformUserRepo
}

// NewPlatformAccountStore builds a PlatformAccountStore.
func NewPlatformAccountStore(repo *users.PlatformUserRepo) *PlatformAccountStore {
	return &PlatformAccountStore{repo: repo}
}

func platformAccount(u users.PlatformUser) Account {
	return Account{
		ID:            u.ID,
		PublicID:      u.PublicID,
		Name:          u.DisplayName(),
		Identity:      u.Email,
		Email:         u.Email,
		PasswordHash:  &u.PasswordHash,
		Role:          u.Role,
		Status:        u.Status,
		TOTPSecret:    u.TOTPSecret,
		TOTPEnabled:   u.TOTPEnabled,
		RecoveryCodes: u.RecoveryCodes,
	}
}

// ByEmail implements platformAccountStore.
func (s *PlatformAccountStore) ByEmail(ctx context.Context, email string) (Account, error) {
	u, err := s.repo.ByEmail(ctx, email)
	return platformAccount(u), err
}

// ByID implements platformAccountStore.
func (s *PlatformAccountStore) ByID(ctx context.Context, id uint64) (Account, error) {
	u, err := s.repo.ByID(ctx, id)
	return platformAccount(u), err
}

// UpdatePassword implements platformAccountStore.
func (s *PlatformAccountStore) UpdatePassword(ctx context.Context, id uint64, hash string) error {
	return s.repo.UpdatePassword(ctx, id, hash)
}

// SetTOTP implements platformAccountStore.
func (s *PlatformAccountStore) SetTOTP(ctx context.Context, id uint64, secret *string, enabled bool, codes []byte) error {
	return s.repo.SetTOTP(ctx, id, secret, enabled, codes)
}

// UpdateRecoveryCodes implements platformAccountStore.
func (s *PlatformAccountStore) UpdateRecoveryCodes(ctx context.Context, id uint64, codes []byte) error {
	return s.repo.UpdateRecoveryCodes(ctx, id, codes)
}

// TouchLastLogin implements platformAccountStore.
func (s *PlatformAccountStore) TouchLastLogin(ctx context.Context, id uint64) error {
	return s.repo.TouchLastLogin(ctx, id)
}

// TenantAccountStore adapts users.UserRepo + users.MembershipRepo. Lookups join
// the membership so an account only exists inside its tenant.
type TenantAccountStore struct {
	db      *sqlx.DB
	users   *users.UserRepo
	members *users.MembershipRepo
}

// NewTenantAccountStore builds a TenantAccountStore.
func NewTenantAccountStore(conn *sqlx.DB, u *users.UserRepo, m *users.MembershipRepo) *TenantAccountStore {
	return &TenantAccountStore{db: conn, users: u, members: m}
}

// tenantAccount merges the user row with their tenant membership.
func tenantAccount(u users.User, m users.Membership) Account {
	return Account{
		ID:            u.ID,
		TenantID:      m.TenantID,
		MembershipID:  m.ID,
		PublicID:      u.PublicID,
		Name:          u.DisplayName(),
		Identity:      u.Email,
		Email:         u.Email,
		PasswordHash:  u.PasswordHash,
		Role:          m.Role,
		RoleName:      roleName(m.Role),
		AllBranches:   m.AllBranches,
		Status:        u.Status,
		MemberStatus:  m.Status,
		TOTPSecret:    u.TOTPSecret,
		TOTPEnabled:   u.TOTPEnabled,
		RecoveryCodes: u.RecoveryCodes,
	}
}

// roleName resolves a template code to its display name.
func roleName(code string) string {
	if t, ok := authz.Template(code); ok {
		return t.Name
	}
	return code
}

// ByEmail implements tenantAccountStore: user by email + membership in tenant.
func (s *TenantAccountStore) ByEmail(ctx context.Context, tenantID uint64, email string) (Account, error) {
	u, err := s.users.ByEmail(ctx, email)
	if err != nil {
		return Account{}, err
	}
	m, err := s.members.Get(ctx, tenantID, u.ID)
	if err != nil {
		return Account{}, err // ErrNoRows → unknown identity in this tenant
	}
	return tenantAccount(u, m), nil
}

// ByID implements tenantAccountStore.
func (s *TenantAccountStore) ByID(ctx context.Context, tenantID, userID uint64) (Account, error) {
	u, err := s.users.ByID(ctx, userID)
	if err != nil {
		return Account{}, err
	}
	m, err := s.members.Get(ctx, tenantID, u.ID)
	if err != nil {
		return Account{}, err
	}
	return tenantAccount(u, m), nil
}

// MembershipsForUser implements tenantAccountStore.
func (s *TenantAccountStore) MembershipsForUser(ctx context.Context, userID uint64) ([]MembershipInfo, error) {
	rows, err := s.members.ForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]MembershipInfo, len(rows))
	for i, m := range rows {
		out[i] = MembershipInfo{
			TenantID:       m.TenantID,
			TenantPublicID: m.TenantPublicID,
			TenantName:     m.TenantName,
			TenantSlug:     m.TenantSlug,
			TenantStatus:   m.TenantStatus,
			Role:           m.Role,
			IsOwner:        m.IsOwner,
			Status:         m.Status,
		}
	}
	return out, nil
}

// UpdatePassword implements tenantAccountStore.
func (s *TenantAccountStore) UpdatePassword(ctx context.Context, userID uint64, hash string) error {
	return s.users.SetPassword(ctx, userID, &hash)
}

// SetTOTP implements tenantAccountStore.
func (s *TenantAccountStore) SetTOTP(ctx context.Context, userID uint64, secret *string, enabled bool, codes []byte) error {
	return s.users.SetTOTP(ctx, userID, secret, enabled, codes)
}

// UpdateRecoveryCodes implements tenantAccountStore.
func (s *TenantAccountStore) UpdateRecoveryCodes(ctx context.Context, userID uint64, codes []byte) error {
	return s.users.UpdateRecoveryCodes(ctx, userID, codes)
}

// TouchLastLogin implements tenantAccountStore.
func (s *TenantAccountStore) TouchLastLogin(ctx context.Context, userID uint64) error {
	return s.users.TouchLastLogin(ctx, userID)
}

// TenantStore adapts tenants.Repo.
type TenantStore struct {
	repo *tenants.Repo
}

// NewTenantStore builds a TenantStore.
func NewTenantStore(repo *tenants.Repo) *TenantStore {
	return &TenantStore{repo: repo}
}

func tenantInfo(t tenants.Tenant) TenantInfo {
	return TenantInfo{ID: t.ID, PublicID: t.PublicID, Name: t.Name, Slug: t.Slug, Status: t.Status}
}

// BySlug implements tenantStore.
func (s *TenantStore) BySlug(ctx context.Context, slug string) (TenantInfo, error) {
	t, err := s.repo.BySlug(ctx, slug)
	return tenantInfo(t), err
}

// ByID implements tenantStore.
func (s *TenantStore) ByID(ctx context.Context, id uint64) (TenantInfo, error) {
	t, err := s.repo.ByID(ctx, id)
	return tenantInfo(t), err
}
