package locations

import (
	"context"
	"strings"
	"time"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
)

// ErrNotFound is returned for unknown location public ids.
var ErrNotFound = httpx.NewError(404, "location_not_found", "The location was not found.")

// BranchResolver confirms a branch belongs to the tenant — implemented by
// modules/branches so this module never queries another module's table.
type BranchResolver interface {
	BranchInTenant(ctx context.Context, tenantID, branchID uint64) (bool, error)
}

// Service owns location business rules.
type Service struct {
	repo     *Repo
	branches BranchResolver
}

// NewService builds a Service.
func NewService(repo *Repo, br BranchResolver) *Service { return &Service{repo: repo, branches: br} }

// CreateRequest is the POST/PATCH payload.
type CreateRequest struct {
	BranchPublicID string `json:"branch_id"`
	Code           string `json:"code"`
	Name           string `json:"name"`
	Type           string `json:"type"`
}

// Response is the API shape.
type Response struct {
	ID         string    `json:"id"`
	BranchID   string    `json:"branch_id"`
	BranchName string    `json:"branch_name"`
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	Type       string    `json:"type"`
	IsDefault  bool      `json:"is_default"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

// Create validates and inserts a location.
func (s *Service) Create(ctx context.Context, tenantID uint64, branchID uint64, req CreateRequest) (Location, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return Location{}, httpx.ErrValidation.WithDetails(map[string]any{"name": "required"})
	}
	typ := req.Type
	if typ == "" {
		typ = TypeStore
	}
	if !ValidType(typ) {
		return Location{}, httpx.ErrValidation.WithDetails(map[string]any{"type": "shop_floor|store|warehouse|damaged"})
	}
	ok, err := s.branches.BranchInTenant(ctx, tenantID, branchID)
	if err != nil {
		return Location{}, err
	}
	if !ok {
		return Location{}, httpx.ErrValidation.WithDetails(map[string]any{"branch_id": "unknown"})
	}
	code := strings.TrimSpace(req.Code)
	if code == "" {
		code = slugify(name)
	}
	l := Location{TenantID: tenantID, BranchID: branchID, Code: code, Name: name, Type: typ, Status: "active"}
	return l, s.repo.Create(ctx, &l)
}

// CreateDefault inserts the branch's default stock location; idempotent —
// if the branch already has a default, the existing row is returned.
func (s *Service) CreateDefault(ctx context.Context, tenantID, branchID uint64, name string) (Location, error) {
	exists, err := s.repo.DefaultExists(ctx, tenantID, branchID)
	if err != nil {
		return Location{}, err
	}
	l := Location{TenantID: tenantID, BranchID: branchID, Code: slugify(name), Name: name,
		Type: TypeStore, IsDefault: true, Status: "active"}
	if exists {
		return l, nil
	}
	return l, s.repo.Create(ctx, &l)
}

// List returns the tenant's locations.
func (s *Service) List(ctx context.Context, tenantID uint64) ([]Location, error) {
	return s.repo.List(ctx, tenantID)
}

// UpdateRequest is the PATCH payload.
type UpdateRequest struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	Status string `json:"status"`
}

// Update patches a location.
func (s *Service) Update(ctx context.Context, tenantID uint64, publicID string, req UpdateRequest) (Location, error) {
	if req.Type != "" && !ValidType(req.Type) {
		return Location{}, httpx.ErrValidation.WithDetails(map[string]any{"type": "invalid"})
	}
	if req.Status != "" && req.Status != "active" && req.Status != "closed" {
		return Location{}, httpx.ErrValidation.WithDetails(map[string]any{"status": "active|closed"})
	}
	l, err := s.repo.Update(ctx, tenantID, publicID, req.Name, req.Type, req.Status)
	if db.IsNotFound(err) {
		return Location{}, ErrNotFound
	}
	return l, err
}

// ToResponse maps a Location to its API shape.
func ToResponse(l Location) Response {
	return Response{ID: l.PublicID, BranchName: l.BranchName, Code: l.Code, Name: l.Name,
		Type: l.Type, IsDefault: l.IsDefault, Status: l.Status, CreatedAt: l.CreatedAt}
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else if b.Len() > 0 {
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		out = "loc"
	}
	if len(out) > 20 {
		out = out[:20]
	}
	return out
}
