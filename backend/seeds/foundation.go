package seeds

import (
	"context"
	"os"
	"time"

	"github.com/jmoiron/sqlx"

	"mauzoretail/internal/core/authz"
	"mauzoretail/internal/core/security"
	"mauzoretail/internal/modules/tenants"
	"mauzoretail/internal/modules/users"
)

// Foundation seeds the base accounts every development environment needs:
// one platform super admin, one demo tenant and its owner membership.
type Foundation struct{}

// Name implements Seeder.
func (Foundation) Name() string { return "foundation" }

// Seed implements Seeder.
func (Foundation) Seed(ctx context.Context, conn *sqlx.DB) error {
	if os.Getenv("APP_ENV") != "development" {
		return nil
	}
	params := security.DefaultArgon2Params

	var admins int
	if err := conn.GetContext(ctx, &admins, `SELECT COUNT(*) FROM platform_users`); err != nil {
		return err
	}
	if admins == 0 {
		svc := users.NewPlatformUserService(users.NewPlatformUserRepo(conn), params)
		if _, err := svc.Create(ctx, users.CreatePlatformUserRequest{
			FirstName: "Super", LastName: "Admin",
			Email: "admin@mauzoretail.local", Password: "ChangeMe123!",
			Role: authz.RoleSuperAdmin,
		}); err != nil {
			return err
		}
	}

	// Each step is independently idempotent — a previous partial run must not
	// skip the owner membership.
	tenant, err := tenants.NewRepo(conn).BySlug(ctx, "demo")
	if err != nil {
		tenant = tenants.Tenant{
			PublicID: security.NewPublicID(),
			Name:     "Demo Shop",
			Slug:     "demo",
			Status:   tenants.StatusActive,
		}
		if err := tenants.NewRepo(conn).Create(ctx, &tenant); err != nil {
			return err
		}
	}

	userRepo := users.NewUserRepo(conn)
	if _, err := userRepo.ByEmail(ctx, "owner@demo.local"); err == nil {
		return nil
	}
	hash, err := params.HashPassword("ChangeMe123!")
	if err != nil {
		return err
	}
	owner := users.User{
		PublicID:  security.NewPublicID(),
		FirstName: "Demo",
		LastName:  "Owner",
		Email:     "owner@demo.local",
		Status:    users.StatusActive,
	}
	if err := userRepo.Create(ctx, &owner); err != nil {
		return err
	}
	if err := userRepo.SetPassword(ctx, owner.ID, &hash); err != nil {
		return err
	}
	now := time.Now()
	return users.NewMembershipRepo(conn).Create(ctx, &users.Membership{
		TenantID:    tenant.ID,
		UserID:      owner.ID,
		Role:        authz.RoleOwner,
		IsOwner:     true,
		AllBranches: true,
		Status:      users.StatusActive,
		JoinedAt:    &now,
	})
}

func init() { Register(Foundation{}) }
