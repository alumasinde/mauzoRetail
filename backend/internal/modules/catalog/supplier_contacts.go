package catalog

import (
	"context"
	"strings"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/pkg/names"
)

// ---- supplier contacts --------------------------------------------------------

// ListContacts returns a supplier's contact people, primary first.
func (r *SupplierRepo) ListContacts(ctx context.Context, supplierID uint64) ([]SupplierContact, error) {
	var out []SupplierContact
	err := r.db.SelectContext(ctx, &out,
		`SELECT * FROM supplier_contacts WHERE supplier_id = ?
		 ORDER BY is_primary DESC, last_name, first_name`, supplierID)
	return out, err
}

// CreateContact inserts a contact and enforces one primary per supplier.
func (r *SupplierRepo) CreateContact(ctx context.Context, c *SupplierContact) error {
	if c.IsPrimary {
		if _, err := r.db.ExecContext(ctx,
			`UPDATE supplier_contacts SET is_primary = 0 WHERE supplier_id = ?`, c.SupplierID); err != nil {
			return err
		}
	}
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO supplier_contacts
		 (tenant_id, supplier_id, first_name, middle_name, last_name, phone, email, role, is_primary)
		 VALUES (?,?,?,?,?,?,?,?,?)`,
		c.TenantID, c.SupplierID, c.FirstName, c.MiddleName, c.LastName,
		c.Phone, c.Email, c.Role, c.IsPrimary)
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

// UpdateContact rewrites a contact row.
func (r *SupplierRepo) UpdateContact(ctx context.Context, c *SupplierContact) error {
	if c.IsPrimary {
		if _, err := r.db.ExecContext(ctx,
			`UPDATE supplier_contacts SET is_primary = 0 WHERE supplier_id = ? AND id <> ?`,
			c.SupplierID, c.ID); err != nil {
			return err
		}
	}
	res, err := r.db.ExecContext(ctx,
		`UPDATE supplier_contacts SET first_name = ?, middle_name = ?, last_name = ?,
		 phone = ?, email = ?, role = ?, is_primary = ? WHERE id = ? AND supplier_id = ?`,
		c.FirstName, c.MiddleName, c.LastName, c.Phone, c.Email, c.Role, c.IsPrimary,
		c.ID, c.SupplierID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteContact removes a contact row scoped to its supplier.
func (r *SupplierRepo) DeleteContact(ctx context.Context, supplierID, contactID uint64) error {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM supplier_contacts WHERE id = ? AND supplier_id = ?`, contactID, supplierID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return ErrNotFound
	}
	return nil
}

// contact builds a validated contact row.
func (s *SupplierService) contact(_ context.Context, req ContactUpsert) (SupplierContact, error) {
	c := SupplierContact{IsPrimary: req.IsPrimary}
	fields := map[string]any{}
	n, err := names.Normalise(req.FirstName, req.MiddleName, req.LastName)
	if err != nil {
		fields["name"] = "first and last name are required"
	} else {
		c.FirstName, c.LastName = n.First, n.Last
		if n.Middle != "" {
			c.MiddleName = &n.Middle
		}
	}
	if p := strings.TrimSpace(req.Phone); p != "" {
		if norm, err := names.PhoneKE(p); err != nil {
			fields["phone"] = "must be a valid Kenyan phone number"
		} else {
			c.Phone = &norm
		}
	}
	if e := strings.TrimSpace(req.Email); e != "" {
		if !strings.Contains(e, "@") || len(e) > 160 {
			fields["email"] = "must be a valid email"
		} else {
			c.Email = &e
		}
	}
	if r := strings.TrimSpace(req.Role); r != "" {
		if len(r) > 60 {
			fields["role"] = "too long"
		} else {
			c.Role = &r
		}
	}
	if len(fields) > 0 {
		return SupplierContact{}, httpx.ErrValidation.WithDetails(fields)
	}
	return c, nil
}

// AddContact validates and inserts a contact on a supplier.
func (s *SupplierService) AddContact(ctx context.Context, tenantID uint64, supplierPub string, req ContactUpsert) (SupplierContact, error) {
	sup, err := s.repo.SupplierByPublicID(ctx, tenantID, supplierPub)
	if db.IsNotFound(err) {
		return SupplierContact{}, ErrNotFound
	}
	if err != nil {
		return SupplierContact{}, err
	}
	c, err := s.contact(ctx, req)
	if err != nil {
		return SupplierContact{}, err
	}
	c.TenantID, c.SupplierID = tenantID, sup.ID
	if err := s.repo.CreateContact(ctx, &c); err != nil {
		return SupplierContact{}, err
	}
	return c, nil
}

// UpdateContact rewrites a contact on a supplier.
func (s *SupplierService) UpdateContact(ctx context.Context, tenantID uint64, supplierPub string, contactID uint64, req ContactUpsert) error {
	sup, err := s.repo.SupplierByPublicID(ctx, tenantID, supplierPub)
	if db.IsNotFound(err) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	c, err := s.contact(ctx, req)
	if err != nil {
		return err
	}
	c.ID, c.SupplierID = contactID, sup.ID
	return s.repo.UpdateContact(ctx, &c)
}

// DeleteContact removes a contact from a supplier.
func (s *SupplierService) DeleteContact(ctx context.Context, tenantID uint64, supplierPub string, contactID uint64) error {
	sup, err := s.repo.SupplierByPublicID(ctx, tenantID, supplierPub)
	if db.IsNotFound(err) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	return s.repo.DeleteContact(ctx, sup.ID, contactID)
}
