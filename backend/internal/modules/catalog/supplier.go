package catalog

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/security"
	"mauzoretail/pkg/names"

	"github.com/shopspring/decimal"
)

// SupplierRepo owns supplier rows (the `suppliers` module's registry) and their
// contact persons; the purchasing module builds documents on top.
type SupplierRepo struct{ db *sqlx.DB }

// NewSupplierRepo builds a SupplierRepo.
func NewSupplierRepo(conn *sqlx.DB) *SupplierRepo { return &SupplierRepo{db: conn} }

const supplierCols = `id, tenant_id, public_id, name, phone, email, tax_pin, payment_terms,
	credit_limit, address, notes, status, created_at, updated_at`

// ListSuppliers returns the tenant's suppliers with product counts.
func (r *SupplierRepo) ListSuppliers(ctx context.Context, tenantID uint64, status string) ([]Supplier, error) {
	where := `s.tenant_id = ?`
	args := []any{tenantID}
	switch status {
	case "all":
	case StatusArchived:
		where += ` AND s.status = 'archived'`
	default:
		where += ` AND s.status = 'active'`
	}
	var out []Supplier
	err := r.db.SelectContext(ctx, &out,
		`SELECT s.`+strings.ReplaceAll(supplierCols, ", ", ", s.")+`,
			(SELECT COUNT(*) FROM product_suppliers ps WHERE ps.supplier_id = s.id) AS product_count
		 FROM suppliers s WHERE `+where+` ORDER BY s.name`, args...)
	return out, err
}

// SupplierByPublicID loads a supplier by public id, scoped to a tenant.
func (r *SupplierRepo) SupplierByPublicID(ctx context.Context, tenantID uint64, publicID string) (Supplier, error) {
	var s Supplier
	err := r.db.GetContext(ctx, &s,
		`SELECT `+supplierCols+` FROM suppliers WHERE tenant_id = ? AND public_id = ?`, tenantID, publicID)
	return s, err
}

// CreateSupplier inserts a supplier.
func (r *SupplierRepo) CreateSupplier(ctx context.Context, s *Supplier) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO suppliers (tenant_id, public_id, name, phone, email, tax_pin, payment_terms,
		 credit_limit, address, notes, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		s.TenantID, s.PublicID, s.Name, s.Phone, s.Email, s.TaxPIN, s.PaymentTerms,
		s.CreditLimit, s.Address, s.Notes, s.Status)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	s.ID = db.U64(id)
	return nil
}

// UpdateSupplier rewrites a supplier's editable columns.
func (r *SupplierRepo) UpdateSupplier(ctx context.Context, s *Supplier) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE suppliers SET name = ?, phone = ?, email = ?, tax_pin = ?, payment_terms = ?,
		 credit_limit = ?, address = ?, notes = ? WHERE id = ?`,
		s.Name, s.Phone, s.Email, s.TaxPIN, s.PaymentTerms, s.CreditLimit, s.Address, s.Notes, s.ID)
	return err
}

// ArchiveSupplier soft-deletes a supplier (its product links stay for history).
func (r *SupplierRepo) ArchiveSupplier(ctx context.Context, id uint64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE suppliers SET status = 'archived' WHERE id = ?`, id)
	return err
}

// SupplierService owns supplier validation.
type SupplierService struct{ repo *SupplierRepo }

// NewSupplierService builds a SupplierService.
func NewSupplierService(repo *SupplierRepo) *SupplierService { return &SupplierService{repo: repo} }

// ListSuppliers returns suppliers for the directory.
func (s *SupplierService) ListSuppliers(ctx context.Context, tenantID uint64, status string) ([]Supplier, error) {
	return s.repo.ListSuppliers(ctx, tenantID, status)
}

// ByPublicID resolves a supplier (the purchasing module's Suppliers seam).
func (s *SupplierService) ByPublicID(ctx context.Context, tenantID uint64, publicID string) (Supplier, error) {
	return s.repo.SupplierByPublicID(ctx, tenantID, publicID)
}

// GetSupplier loads a supplier with its contacts for the detail screen.
func (s *SupplierService) GetSupplier(ctx context.Context, tenantID uint64, publicID string) (Supplier, error) {
	sup, err := s.repo.SupplierByPublicID(ctx, tenantID, publicID)
	if db.IsNotFound(err) {
		return Supplier{}, ErrNotFound
	}
	if err != nil {
		return Supplier{}, err
	}
	sup.Contacts, err = s.repo.ListContacts(ctx, sup.ID)
	return sup, err
}

// CreateSupplier validates and inserts a supplier. Phone is normalised to
// E.164 (+254…) via pkg/names; email is checked shape-wise only.
func (s *SupplierService) CreateSupplier(ctx context.Context, tenantID uint64, req SupplierUpsert) (Supplier, error) {
	sup, err := s.build(ctx, tenantID, req)
	if err != nil {
		return Supplier{}, err
	}
	sup.TenantID = tenantID
	sup.PublicID = security.NewPublicID()
	sup.Status = StatusActive
	sup.CreatedAt = time.Now().UTC()
	if err := s.repo.CreateSupplier(ctx, &sup); err != nil {
		if db.IsDuplicate(err) {
			return Supplier{}, ErrNameTaken
		}
		return Supplier{}, err
	}
	return sup, nil
}

// UpdateSupplier rewrites a supplier.
func (s *SupplierService) UpdateSupplier(ctx context.Context, tenantID uint64, publicID string, req SupplierUpsert) (Supplier, error) {
	existing, err := s.repo.SupplierByPublicID(ctx, tenantID, publicID)
	if db.IsNotFound(err) {
		return Supplier{}, ErrNotFound
	}
	if err != nil {
		return Supplier{}, err
	}
	sup, err := s.build(ctx, tenantID, req)
	if err != nil {
		return Supplier{}, err
	}
	sup.ID = existing.ID
	if err := s.repo.UpdateSupplier(ctx, &sup); err != nil {
		if db.IsDuplicate(err) {
			return Supplier{}, ErrNameTaken
		}
		return Supplier{}, err
	}
	return s.repo.SupplierByPublicID(ctx, tenantID, publicID)
}

// ArchiveSupplier soft-deletes a supplier.
func (s *SupplierService) ArchiveSupplier(ctx context.Context, tenantID uint64, publicID string) error {
	sup, err := s.repo.SupplierByPublicID(ctx, tenantID, publicID)
	if db.IsNotFound(err) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	return s.repo.ArchiveSupplier(ctx, sup.ID)
}

func (s *SupplierService) build(_ context.Context, _ uint64, req SupplierUpsert) (Supplier, error) {
	sup := Supplier{}
	fields := map[string]any{}
	sup.Name = strings.TrimSpace(req.Name)
	if sup.Name == "" {
		fields["name"] = "required"
	} else if len(sup.Name) > 160 {
		fields["name"] = "too long"
	}
	if p := strings.TrimSpace(req.Phone); p != "" {
		if norm, err := names.PhoneKE(p); err != nil {
			fields["phone"] = "must be a valid Kenyan phone number"
		} else {
			sup.Phone = &norm
		}
	}
	if e := strings.TrimSpace(req.Email); e != "" {
		if !strings.Contains(e, "@") || len(e) > 160 {
			fields["email"] = "must be a valid email"
		} else {
			sup.Email = &e
		}
	}
	if pin := strings.ToUpper(strings.TrimSpace(req.TaxPIN)); pin != "" {
		if !kraPIN.MatchString(pin) {
			fields["tax_pin"] = "must be a valid KRA PIN (e.g. P051234567A)"
		} else {
			sup.TaxPIN = &pin
		}
	}
	if t := strings.TrimSpace(req.PaymentTerms); t != "" {
		if len(t) > 60 {
			fields["payment_terms"] = "too long"
		} else {
			sup.PaymentTerms = &t
		}
	}
	if req.CreditLimit != nil && strings.TrimSpace(*req.CreditLimit) != "" {
		d, err := decimal.NewFromString(strings.TrimSpace(*req.CreditLimit))
		if err != nil || d.IsNegative() {
			fields["credit_limit"] = "must be a non-negative amount"
		} else {
			sup.CreditLimit = &d
		}
	}
	if a := strings.TrimSpace(req.Address); a != "" {
		if len(a) > 255 {
			fields["address"] = "too long"
		} else {
			sup.Address = &a
		}
	}
	if n := strings.TrimSpace(req.Notes); n != "" {
		if len(n) > 255 {
			fields["notes"] = "too long"
		} else {
			sup.Notes = &n
		}
	}
	if len(fields) > 0 {
		return Supplier{}, httpx.ErrValidation.WithDetails(fields)
	}
	return sup, nil
}

// kraPIN is the KRA PIN shape: letter + 9 digits + letter (P051234567A).
var kraPIN = regexp.MustCompile(`^[A-Z][0-9]{9}[A-Z]$`)
