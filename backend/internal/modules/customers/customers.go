// Package customers owns customer records: normalised names, +254 phones and
// credit limits. Phase 7 builds records + the credit seams sales needs;
// Phase 8 adds groups, pricing tiers, statements and collections.
package customers

import (
	"context"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"

	"mauzoretail/internal/core/audit"
	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
	"mauzoretail/internal/core/security"
	"mauzoretail/pkg/names"
)

// Sentinel errors.
var (
	ErrNotFound        = httpx.NewError(404, "customer_not_found", "Customer not found.")
	ErrArchived        = httpx.NewError(409, "customer_archived", "That customer is archived.")
	ErrCreditForbidden = httpx.NewError(403, "credit_forbidden",
		"Assigning or changing credit limits needs the credit-limit approval permission.")
	ErrEmail = httpx.NewError(422, "invalid_email", "That email address is not valid.")
)

// Customer is one account holder. credit_limit 0 means "no credit" — a sale
// can never go on their account (ADR 0004).
type Customer struct {
	ID           uint64          `db:"id"`
	TenantID     uint64          `db:"tenant_id"`
	PublicID     string          `db:"public_id"`
	FirstName    string          `db:"first_name"`
	MiddleName   *string         `db:"middle_name"`
	LastName     string          `db:"last_name"`
	BusinessName *string         `db:"business_name"`
	GroupID      *uint64         `db:"group_id"`
	GroupPubID   *string         `db:"group_public_id"` // join-only; not a column
	GroupName    *string         `db:"group_name"`      // join-only; not a column
	Phone        string          `db:"phone"`
	Email        *string         `db:"email"`
	KRAPIN       *string         `db:"kra_pin"`
	CreditLimit  decimal.Decimal `db:"credit_limit"`
	Status       string          `db:"status"`
	Notes        *string         `db:"notes"`
	CreatedAt    time.Time       `db:"created_at"`
	UpdatedAt    time.Time       `db:"updated_at"`
}

// Display is the name shown on documents.
func (c Customer) Display() string {
	if c.BusinessName != nil && *c.BusinessName != "" {
		return *c.BusinessName
	}
	return names.MustNormalise(c.FirstName, value(c.MiddleName), c.LastName).Display()
}

const custCols = `c.id, c.tenant_id, c.public_id, c.first_name, c.middle_name, c.last_name,
	c.business_name, c.group_id, g.public_id AS group_public_id, g.name AS group_name,
	c.phone, c.email, c.kra_pin, c.credit_limit, c.status, c.notes, c.created_at, c.updated_at`

const custSelect = `SELECT ` + custCols + `
	FROM customers c LEFT JOIN customer_groups g ON g.id=c.group_id`

// Repo is the customers store.
type Repo struct {
	db *sqlx.DB
}

// NewRepo builds a Repo.
func NewRepo(conn *sqlx.DB) *Repo { return &Repo{db: conn} }

// ByID loads one customer by internal id inside q's transaction (or pool).
func (r *Repo) ByID(ctx context.Context, q db.Querier, tenantID, id uint64) (Customer, error) {
	var c Customer
	err := q.GetContext(ctx, &c, custSelect+` WHERE c.id=? AND c.tenant_id=?`, id, tenantID)
	return c, err
}

// ByPublicID loads one customer by public id.
func (r *Repo) ByPublicID(ctx context.Context, q db.Querier, tenantID uint64, pub string) (Customer, error) {
	var c Customer
	err := q.GetContext(ctx, &c, custSelect+` WHERE c.public_id=? AND c.tenant_id=?`, pub, tenantID)
	return c, err
}

// List searches active (or all) customers by name/phone fragment.
func (r *Repo) List(ctx context.Context, tenantID uint64, query string, all bool, pg httpx.Page) ([]Customer, int, error) {
	where := `c.tenant_id=?`
	args := []any{tenantID}
	if !all {
		where += ` AND c.status='active'`
	}
	if query != "" {
		where += ` AND (c.first_name LIKE ? OR c.last_name LIKE ? OR c.business_name LIKE ? OR c.phone LIKE ?)`
		like := "%" + query + "%"
		args = append(args, like, like, like, like)
	}
	var total int
	if err := r.db.GetContext(ctx, &total,
		`SELECT COUNT(*) FROM customers c WHERE `+where, args...); err != nil {
		return nil, 0, err
	}
	var out []Customer
	if err := r.db.SelectContext(ctx, &out,
		custSelect+` WHERE `+where+` ORDER BY c.last_name, c.first_name LIMIT ? OFFSET ?`,
		append(args, pg.PerPage, pg.Offset())...); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

// Create inserts a customer.
func (r *Repo) Create(ctx context.Context, c *Customer) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO customers
		 (tenant_id, public_id, first_name, middle_name, last_name, business_name,
		  group_id, phone, email, kra_pin, credit_limit, notes)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		c.TenantID, c.PublicID, c.FirstName, c.MiddleName, c.LastName, c.BusinessName,
		c.GroupID, c.Phone, c.Email, c.KRAPIN, c.CreditLimit, c.Notes)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	c.ID = db.U64(id)
	return nil
}

// Update rewrites profile fields (never credit_limit — SetCreditLimit owns it).
func (r *Repo) Update(ctx context.Context, c *Customer) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE customers SET first_name=?, middle_name=?, last_name=?, business_name=?,
		 group_id=?, phone=?, email=?, kra_pin=?, notes=? WHERE id=? AND tenant_id=?`,
		c.FirstName, c.MiddleName, c.LastName, c.BusinessName,
		c.GroupID, c.Phone, c.Email, c.KRAPIN, c.Notes, c.ID, c.TenantID)
	return err
}

// SetCreditLimit changes the limit inside q's transaction — called only after
// the permission gate.
func (r *Repo) SetCreditLimit(ctx context.Context, q db.Querier, tenantID, id uint64, limit decimal.Decimal) error {
	_, err := q.ExecContext(ctx,
		`UPDATE customers SET credit_limit=? WHERE id=? AND tenant_id=?`, limit, id, tenantID)
	return err
}

// Archive flips status; history (sales, payments) is untouched.
func (r *Repo) Archive(ctx context.Context, tenantID, id uint64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE customers SET status='archived' WHERE id=? AND tenant_id=?`, id, tenantID)
	return err
}

// ---- service ---------------------------------------------------------------

// Service owns customer business rules.
type Service struct {
	repo     *Repo
	products Products // catalog seam for price-list writes
}

// NewService builds a Service.
func NewService(repo *Repo) *Service { return &Service{repo: repo} }

// Upsert is the create/update payload.
type Upsert struct {
	FirstName    string  `json:"first_name"`
	MiddleName   string  `json:"middle_name"`
	LastName     string  `json:"last_name"`
	BusinessName string  `json:"business_name"`
	GroupID      *string `json:"group_id,omitempty"` // group public id; "" clears
	Phone        string  `json:"phone"`
	Email        string  `json:"email"`
	KRAPIN       string  `json:"kra_pin"`
	CreditLimit  *string `json:"credit_limit,omitempty"` // setting/raising needs credit.approve
	Notes        string  `json:"notes"`
}

// Response is the API view; outstanding is filled from payments when loaded
// through GetForAPI.
type Response struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	FirstName    string  `json:"first_name"`
	MiddleName   *string `json:"middle_name,omitempty"`
	LastName     string  `json:"last_name"`
	BusinessName *string `json:"business_name,omitempty"`
	GroupID      *string `json:"group_id,omitempty"`
	GroupName    *string `json:"group_name,omitempty"`
	Phone        string  `json:"phone"`
	Email        *string `json:"email,omitempty"`
	KRAPIN       *string `json:"kra_pin,omitempty"`
	CreditLimit  string  `json:"credit_limit"`
	Outstanding  string  `json:"outstanding,omitempty"` // detail reads only (payments seam)
	Status       string  `json:"status"`
	Notes        *string `json:"notes,omitempty"`
	CreatedAt    string  `json:"created_at"`
}

// ToResponse maps the row.
func ToResponse(c Customer) Response {
	return Response{
		ID: c.PublicID, Name: c.Display(), FirstName: c.FirstName,
		MiddleName: c.MiddleName, LastName: c.LastName, BusinessName: c.BusinessName,
		GroupID: c.GroupPubID, GroupName: c.GroupName,
		Phone: c.Phone, Email: c.Email, KRAPIN: c.KRAPIN,
		CreditLimit: c.CreditLimit.String(), Status: c.Status, Notes: c.Notes,
		CreatedAt: c.CreatedAt.Format(time.RFC3339),
	}
}

func build(tenantID uint64, in Upsert) (Customer, *decimal.Decimal, error) {
	n, err := names.Normalise(in.FirstName, in.MiddleName, in.LastName)
	if err != nil {
		return Customer{}, nil, httpx.ErrValidation.WithDetails(map[string]any{"name": "first and last name required"})
	}
	phone, err := names.PhoneKE(in.Phone)
	if err != nil {
		return Customer{}, nil, httpx.ErrValidation.WithDetails(map[string]any{"phone": "a Kenyan phone number is required"})
	}
	c := Customer{
		TenantID: tenantID, PublicID: security.NewPublicID(),
		FirstName: n.First, LastName: n.Last, Phone: phone, Status: "active",
	}
	if n.Middle != "" {
		c.MiddleName = &n.Middle
	}
	c.BusinessName = opt(in.BusinessName)
	c.Email = opt(in.Email)
	if c.Email != nil && !strings.Contains(*c.Email, "@") {
		return Customer{}, nil, ErrEmail
	}
	c.KRAPIN = opt(strings.ToUpper(strings.TrimSpace(in.KRAPIN)))
	c.Notes = opt(in.Notes)
	var limit *decimal.Decimal
	if in.CreditLimit != nil {
		d, err := decimal.NewFromString(*in.CreditLimit)
		if err != nil || d.IsNegative() {
			return Customer{}, nil, httpx.ErrValidation.WithDetails(map[string]any{"credit_limit": "zero or positive decimal"})
		}
		limit = &d
	}
	return c, limit, nil
}

// Create registers a customer; an explicit credit limit needs the approve perm.
func (s *Service) Create(ctx context.Context, actor identity.Actor, in Upsert) (Customer, error) {
	c, limit, err := build(actor.TenantID, in)
	if err != nil {
		return c, err
	}
	if in.GroupID != nil && *in.GroupID != "" {
		g, err := s.groupByPublic(ctx, actor.TenantID, *in.GroupID)
		if err != nil {
			return c, err
		}
		c.GroupID = &g.ID
	}
	if limit != nil {
		if !actor.Can(PermCreditApprove) {
			return c, ErrCreditForbidden
		}
		c.CreditLimit = *limit
	}
	err = db.WithTxRetry(ctx, s.repo.db, 3, func(tx *sqlx.Tx) error {
		if err := s.repo.Create(ctx, &c); err != nil {
			return err
		}
		if limit == nil {
			return nil
		}
		return s.auditLimit(ctx, tx, actor, c, c.CreditLimit)
	})
	return c, err
}

// Update rewrites profile fields; changing the limit needs the approve perm.
func (s *Service) Update(ctx context.Context, actor identity.Actor, pub string, in Upsert) (Customer, error) {
	c, err := s.byPublic(ctx, actor.TenantID, pub)
	if err != nil {
		return c, err
	}
	built, limit, err := build(actor.TenantID, in)
	if err != nil {
		return c, err
	}
	built.ID, built.PublicID = c.ID, c.PublicID
	built.GroupID = c.GroupID
	if in.GroupID != nil {
		if *in.GroupID == "" {
			built.GroupID = nil
		} else {
			g, err := s.groupByPublic(ctx, actor.TenantID, *in.GroupID)
			if err != nil {
				return c, err
			}
			built.GroupID = &g.ID
		}
	}
	built.CreditLimit = c.CreditLimit // repo never touches the column
	if err := s.repo.Update(ctx, &built); err != nil {
		return c, err
	}
	if limit != nil && !limit.Equal(c.CreditLimit) {
		if !actor.Can(PermCreditApprove) {
			return built, ErrCreditForbidden
		}
		err = db.WithTxRetry(ctx, s.repo.db, 3, func(tx *sqlx.Tx) error {
			if err := s.repo.SetCreditLimit(ctx, tx, actor.TenantID, c.ID, *limit); err != nil {
				return err
			}
			return s.auditLimit(ctx, tx, actor, built, *limit)
		})
		if err != nil {
			return built, err
		}
		built.CreditLimit = *limit
	}
	return built, nil
}

// auditLimit records a credit-limit decision — the sensitive-permission
// trail (docs/permissions.md §3).
func (s *Service) auditLimit(ctx context.Context, tx *sqlx.Tx, actor identity.Actor,
	c Customer, limit decimal.Decimal) error {
	return audit.Insert(ctx, tx, audit.Entry{
		TenantID: &actor.TenantID, ActorType: string(actor.Type), ActorID: &actor.ID,
		Action: "customer.credit_limit", EntityType: "customer", EntityID: c.PublicID,
		Data: map[string]any{"customer": c.Display(), "credit_limit": limit.String()},
	})
}

// Archive removes a customer from active use; documents keep the link.
func (s *Service) Archive(ctx context.Context, actor identity.Actor, pub string) error {
	c, err := s.byPublic(ctx, actor.TenantID, pub)
	if err != nil {
		return err
	}
	return s.repo.Archive(ctx, actor.TenantID, c.ID)
}

// List searches customers.
func (s *Service) List(ctx context.Context, actor identity.Actor, query string, all bool, pg httpx.Page) ([]Customer, int, error) {
	return s.repo.List(ctx, actor.TenantID, query, all, pg)
}

// Get loads one customer.
func (s *Service) Get(ctx context.Context, actor identity.Actor, pub string) (Customer, error) {
	return s.byPublic(ctx, actor.TenantID, pub)
}

func (s *Service) byPublic(ctx context.Context, tenantID uint64, pub string) (Customer, error) {
	c, err := s.repo.ByPublicID(ctx, s.repo.db, tenantID, pub)
	if db.IsNotFound(err) {
		return c, ErrNotFound
	}
	return c, err
}

// ---- seams for other modules -------------------------------------------------

// ByPublicID resolves a customer for sales checkout (active only).
func (s *Service) ByPublicID(ctx context.Context, tenantID uint64, pub string) (Customer, error) {
	c, err := s.byPublic(ctx, tenantID, pub)
	if err != nil {
		return c, err
	}
	if c.Status != "active" {
		return c, ErrArchived
	}
	return c, nil
}

func opt(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}

func value(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
