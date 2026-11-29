-- +goose Up
-- Phase 6: purchasing & suppliers — supplier terms/contacts, requisitions,
-- purchase orders, goods receipts, supplier invoices, payments + allocations,
-- credit notes and supplier returns. Stock moves only via goods_receipts →
-- inventory_movements (never on the PO); payables derive from documents.

ALTER TABLE suppliers
  ADD COLUMN tax_pin       VARCHAR(20)   NULL AFTER email,
  ADD COLUMN payment_terms VARCHAR(60)   NULL,
  ADD COLUMN credit_limit  DECIMAL(19,4) NULL,
  ADD COLUMN address       VARCHAR(255)  NULL,
  ADD COLUMN notes         VARCHAR(255)  NULL;

-- Supplier contact persons — names normalised per guide.md §5 (never a blob).
CREATE TABLE supplier_contacts (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tenant_id   BIGINT UNSIGNED NOT NULL,
  supplier_id BIGINT UNSIGNED NOT NULL,
  first_name  VARCHAR(100)    NOT NULL,
  middle_name VARCHAR(100)    NULL,
  last_name   VARCHAR(100)    NOT NULL,
  phone       VARCHAR(20)     NULL,                     -- +254 normalised
  email       VARCHAR(160)    NULL,
  role        VARCHAR(60)     NULL,                     -- e.g. sales rep, accounts
  is_primary  TINYINT(1)      NOT NULL DEFAULT 0,
  created_at  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  KEY ix_scontact_sup (tenant_id, supplier_id),
  CONSTRAINT fk_scontact_tenant   FOREIGN KEY (tenant_id)   REFERENCES tenants(id),
  CONSTRAINT fk_scontact_supplier FOREIGN KEY (supplier_id) REFERENCES suppliers(id) ON DELETE CASCADE
);

-- Internal ask for stock before a PO exists. Optional flow:
-- draft → submitted → approved → converted (to a PO); rejected|cancelled off-path.
CREATE TABLE purchase_requisitions (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tenant_id   BIGINT UNSIGNED NOT NULL,
  branch_id   BIGINT UNSIGNED NOT NULL,
  public_id   VARCHAR(30)     NOT NULL,
  status      VARCHAR(15)     NOT NULL DEFAULT 'draft', -- draft|submitted|approved|rejected|converted|cancelled
  note        VARCHAR(255)    NULL,
  needed_by   DATE            NULL,
  created_by  BIGINT UNSIGNED NOT NULL,
  approved_by BIGINT UNSIGNED NULL,
  created_at  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uq_requisitions_pid (tenant_id, public_id),
  KEY ix_requisitions_branch (tenant_id, branch_id, status),
  CONSTRAINT fk_req_tenant FOREIGN KEY (tenant_id) REFERENCES tenants(id),
  CONSTRAINT fk_req_branch FOREIGN KEY (branch_id) REFERENCES branches(id)
);

CREATE TABLE purchase_requisition_items (
  id             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  requisition_id BIGINT UNSIGNED NOT NULL,
  product_id     BIGINT UNSIGNED NOT NULL,
  variant_id     BIGINT UNSIGNED NOT NULL DEFAULT 0,
  qty            DECIMAL(16,4)   NOT NULL,
  note           VARCHAR(255)    NULL,
  CONSTRAINT fk_reqitem_req     FOREIGN KEY (requisition_id) REFERENCES purchase_requisitions(id) ON DELETE CASCADE,
  CONSTRAINT fk_reqitem_product FOREIGN KEY (product_id)     REFERENCES products(id)
);

-- Purchase orders commit spend but never move stock. Status flow:
-- draft → approved → partial → received | closed; cancelled only before receipts.
CREATE TABLE purchase_orders (
  id             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tenant_id      BIGINT UNSIGNED NOT NULL,
  branch_id      BIGINT UNSIGNED NOT NULL,
  supplier_id    BIGINT UNSIGNED NOT NULL,
  public_id      VARCHAR(30)     NOT NULL,
  requisition_id BIGINT UNSIGNED NULL,
  reference      VARCHAR(60)     NULL,                     -- our ref sent to the supplier
  status         VARCHAR(15)     NOT NULL DEFAULT 'draft', -- draft|approved|partial|received|closed|cancelled
  expected_date  DATE            NULL,
  currency       VARCHAR(3)      NOT NULL DEFAULT 'KES',
  subtotal       DECIMAL(19,4)   NOT NULL DEFAULT 0,       -- net of tax
  tax_total      DECIMAL(19,4)   NOT NULL DEFAULT 0,
  total          DECIMAL(19,4)   NOT NULL DEFAULT 0,       -- subtotal + tax
  note           VARCHAR(255)    NULL,
  created_by     BIGINT UNSIGNED NOT NULL,
  approved_by    BIGINT UNSIGNED NULL,
  approved_at    DATETIME(3)     NULL,
  closed_at      DATETIME(3)     NULL,
  created_at     DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at     DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uq_po_pid (tenant_id, public_id),
  KEY ix_po_supplier (tenant_id, supplier_id, status),
  KEY ix_po_branch   (tenant_id, branch_id, status),
  CONSTRAINT fk_po_tenant   FOREIGN KEY (tenant_id)      REFERENCES tenants(id),
  CONSTRAINT fk_po_branch   FOREIGN KEY (branch_id)      REFERENCES branches(id),
  CONSTRAINT fk_po_supplier FOREIGN KEY (supplier_id)    REFERENCES suppliers(id),
  CONSTRAINT fk_po_req      FOREIGN KEY (requisition_id) REFERENCES purchase_requisitions(id)
);

CREATE TABLE purchase_order_items (
  id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  po_id         BIGINT UNSIGNED NOT NULL,
  public_id     VARCHAR(30)      NOT NULL,
  product_id    BIGINT UNSIGNED NOT NULL,
  variant_id    BIGINT UNSIGNED NOT NULL DEFAULT 0,
  supplier_sku  VARCHAR(64)      NULL,                     -- their code, snapshotted
  qty_ordered   DECIMAL(16,4)    NOT NULL,
  qty_received  DECIMAL(16,4)    NOT NULL DEFAULT 0,       -- accepted units so far
  unit_cost     DECIMAL(19,4)    NOT NULL,
  tax_rate      DECIMAL(5,2)     NOT NULL DEFAULT 0,       -- % snapshot
  line_total    DECIMAL(19,4)    NOT NULL,                 -- qty × unit_cost (net)
  tax_amount    DECIMAL(19,4)    NOT NULL DEFAULT 0,       -- line_total × rate
  CONSTRAINT fk_poitem_po      FOREIGN KEY (po_id)      REFERENCES purchase_orders(id) ON DELETE CASCADE,
  CONSTRAINT fk_poitem_product FOREIGN KEY (product_id) REFERENCES products(id)
);

-- Goods receipts (GRN): the ONLY path from a PO into stock. Posted receipts
-- write 'receive' movements in the same transaction; rejected quantities are
-- recorded for the discrepancy trail and never enter stock.
CREATE TABLE goods_receipts (
  id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tenant_id     BIGINT UNSIGNED NOT NULL,
  branch_id     BIGINT UNSIGNED NOT NULL,
  po_id         BIGINT UNSIGNED NOT NULL,
  supplier_id   BIGINT UNSIGNED NOT NULL,
  public_id     VARCHAR(30)     NOT NULL,
  delivery_note VARCHAR(60)     NULL,                      -- supplier's delivery note no.
  status        VARCHAR(10)     NOT NULL DEFAULT 'posted', -- append-only
  note          VARCHAR(255)    NULL,
  received_by   BIGINT UNSIGNED NOT NULL,
  created_at    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  UNIQUE KEY uq_grn_pid (tenant_id, public_id),
  KEY ix_grn_po (tenant_id, po_id),
  KEY ix_grn_supplier (tenant_id, supplier_id),
  CONSTRAINT fk_grn_tenant   FOREIGN KEY (tenant_id)   REFERENCES tenants(id),
  CONSTRAINT fk_grn_branch   FOREIGN KEY (branch_id)   REFERENCES branches(id),
  CONSTRAINT fk_grn_po       FOREIGN KEY (po_id)       REFERENCES purchase_orders(id),
  CONSTRAINT fk_grn_supplier FOREIGN KEY (supplier_id) REFERENCES suppliers(id)
);

CREATE TABLE goods_receipt_items (
  id               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  receipt_id       BIGINT UNSIGNED NOT NULL,
  po_item_id       BIGINT UNSIGNED NULL,
  product_id       BIGINT UNSIGNED NOT NULL,
  variant_id       BIGINT UNSIGNED NOT NULL DEFAULT 0,
  location_id      BIGINT UNSIGNED NOT NULL,
  batch_id         BIGINT UNSIGNED NOT NULL DEFAULT 0,
  qty              DECIMAL(16,4)   NOT NULL,               -- accepted into stock
  qty_rejected     DECIMAL(16,4)   NOT NULL DEFAULT 0,
  rejection_reason VARCHAR(120)    NULL,
  unit_cost        DECIMAL(19,4)   NOT NULL,
  CONSTRAINT fk_grnitem_receipt FOREIGN KEY (receipt_id) REFERENCES goods_receipts(id) ON DELETE CASCADE,
  CONSTRAINT fk_grnitem_poitem  FOREIGN KEY (po_item_id) REFERENCES purchase_order_items(id),
  CONSTRAINT fk_grnitem_product FOREIGN KEY (product_id) REFERENCES products(id),
  CONSTRAINT fk_grnitem_loc     FOREIGN KEY (location_id) REFERENCES locations(id)
);

-- Supplier invoices are the payable document — separate from the GRN (the
-- paperwork arrives on its own schedule). amount_paid is a same-tx projection
-- of payment + credit-note allocations; void is only possible before any
-- allocation lands.
CREATE TABLE supplier_invoices (
  id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tenant_id    BIGINT UNSIGNED NOT NULL,
  branch_id    BIGINT UNSIGNED NULL,                       -- NULL = whole-company bill
  supplier_id  BIGINT UNSIGNED NOT NULL,
  public_id    VARCHAR(30)     NOT NULL,
  invoice_no   VARCHAR(60)     NOT NULL,                   -- the supplier's number
  po_id        BIGINT UNSIGNED NULL,
  status       VARCHAR(15)     NOT NULL DEFAULT 'open',    -- open|part_paid|paid|void
  invoice_date DATE            NOT NULL,
  due_date     DATE            NULL,
  currency     VARCHAR(3)      NOT NULL DEFAULT 'KES',
  subtotal     DECIMAL(19,4)   NOT NULL DEFAULT 0,
  tax_total    DECIMAL(19,4)   NOT NULL DEFAULT 0,
  total        DECIMAL(19,4)   NOT NULL,
  amount_paid  DECIMAL(19,4)   NOT NULL DEFAULT 0,
  note         VARCHAR(255)    NULL,
  created_by   BIGINT UNSIGNED NOT NULL,
  voided_by    BIGINT UNSIGNED NULL,
  created_at   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uq_sinvoices_pid (tenant_id, public_id),
  UNIQUE KEY uq_sinvoices_no  (tenant_id, supplier_id, invoice_no), -- supplier invoice dedupe
  KEY ix_sinvoices_supplier (tenant_id, supplier_id, status),
  CONSTRAINT fk_sinv_tenant   FOREIGN KEY (tenant_id)   REFERENCES tenants(id),
  CONSTRAINT fk_sinv_branch   FOREIGN KEY (branch_id)   REFERENCES branches(id),
  CONSTRAINT fk_sinv_supplier FOREIGN KEY (supplier_id) REFERENCES suppliers(id),
  CONSTRAINT fk_sinv_po       FOREIGN KEY (po_id)       REFERENCES purchase_orders(id)
);

-- Optional itemisation; header totals are used when no lines exist.
CREATE TABLE supplier_invoice_items (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  invoice_id  BIGINT UNSIGNED NOT NULL,
  product_id  BIGINT UNSIGNED NULL,
  variant_id  BIGINT UNSIGNED NOT NULL DEFAULT 0,
  description VARCHAR(180)    NULL,
  qty         DECIMAL(16,4)   NOT NULL DEFAULT 1,
  unit_cost   DECIMAL(19,4)   NOT NULL,
  tax_rate    DECIMAL(5,2)    NOT NULL DEFAULT 0,
  line_total  DECIMAL(19,4)   NOT NULL,                    -- qty × unit_cost + tax
  CONSTRAINT fk_sinvitem_inv     FOREIGN KEY (invoice_id) REFERENCES supplier_invoices(id) ON DELETE CASCADE,
  CONSTRAINT fk_sinvitem_product FOREIGN KEY (product_id) REFERENCES products(id)
);

-- Supplier payments are append-only: a void marks the record and reverses the
-- invoice projections in one tx — it never edits or deletes the row.
CREATE TABLE supplier_payments (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tenant_id   BIGINT UNSIGNED NOT NULL,
  supplier_id BIGINT UNSIGNED NOT NULL,
  public_id   VARCHAR(30)     NOT NULL,
  method      VARCHAR(20)     NOT NULL,                    -- cash|mpesa|bank|cheque|card|other
  amount      DECIMAL(19,4)   NOT NULL,
  currency    VARCHAR(3)      NOT NULL DEFAULT 'KES',
  reference   VARCHAR(80)     NULL,                        -- cheque no., M-Pesa code…
  paid_at     DATETIME(3)     NOT NULL,
  status      VARCHAR(10)     NOT NULL DEFAULT 'posted',   -- posted|voided
  note        VARCHAR(255)    NULL,
  created_by  BIGINT UNSIGNED NOT NULL,
  voided_by   BIGINT UNSIGNED NULL,
  created_at  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  UNIQUE KEY uq_spayments_pid (tenant_id, public_id),
  KEY ix_spayments_supplier (tenant_id, supplier_id),
  CONSTRAINT fk_spay_tenant   FOREIGN KEY (tenant_id)   REFERENCES tenants(id),
  CONSTRAINT fk_spay_supplier FOREIGN KEY (supplier_id) REFERENCES suppliers(id)
);

CREATE TABLE supplier_payment_allocations (
  id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  payment_id BIGINT UNSIGNED NOT NULL,
  invoice_id BIGINT UNSIGNED NOT NULL,
  amount     DECIMAL(19,4)   NOT NULL,
  UNIQUE KEY uq_spayalloc_row (payment_id, invoice_id),
  CONSTRAINT fk_spayalloc_pay FOREIGN KEY (payment_id) REFERENCES supplier_payments(id),
  CONSTRAINT fk_spayalloc_inv FOREIGN KEY (invoice_id) REFERENCES supplier_invoices(id)
);

-- Credit notes reduce what the tenant owes (returns, rebates, overbilling).
-- Applying one to an invoice is an allocation, same tx as the invoice update.
CREATE TABLE supplier_credit_notes (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tenant_id   BIGINT UNSIGNED NOT NULL,
  supplier_id BIGINT UNSIGNED NOT NULL,
  public_id   VARCHAR(30)     NOT NULL,
  return_id   BIGINT UNSIGNED NULL,                        -- set when a return created it
  invoice_id  BIGINT UNSIGNED NULL,                        -- which invoice it corrects
  amount      DECIMAL(19,4)   NOT NULL,
  amount_used DECIMAL(19,4)   NOT NULL DEFAULT 0,
  status      VARCHAR(15)     NOT NULL DEFAULT 'open',     -- open|applied|void
  reason      VARCHAR(120)    NOT NULL,
  note        VARCHAR(255)    NULL,
  created_by  BIGINT UNSIGNED NOT NULL,
  voided_by   BIGINT UNSIGNED NULL,
  created_at  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uq_scnotes_pid (tenant_id, public_id),
  KEY ix_scnotes_supplier (tenant_id, supplier_id, status),
  CONSTRAINT fk_scn_tenant   FOREIGN KEY (tenant_id)   REFERENCES tenants(id),
  CONSTRAINT fk_scn_supplier FOREIGN KEY (supplier_id) REFERENCES suppliers(id),
  CONSTRAINT fk_scn_invoice  FOREIGN KEY (invoice_id)  REFERENCES supplier_invoices(id)
);

CREATE TABLE supplier_credit_allocations (
  id             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  credit_note_id BIGINT UNSIGNED NOT NULL,
  invoice_id     BIGINT UNSIGNED NOT NULL,
  amount         DECIMAL(19,4)   NOT NULL,
  UNIQUE KEY uq_scnalloc_row (credit_note_id, invoice_id),
  CONSTRAINT fk_scnalloc_note FOREIGN KEY (credit_note_id) REFERENCES supplier_credit_notes(id),
  CONSTRAINT fk_scnalloc_inv  FOREIGN KEY (invoice_id)     REFERENCES supplier_invoices(id)
);

-- Supplier returns send stock back to the vendor ('supplier_return' outbound
-- movements) and mint an open credit note for the returned value.
CREATE TABLE supplier_returns (
  id             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tenant_id      BIGINT UNSIGNED NOT NULL,
  branch_id      BIGINT UNSIGNED NOT NULL,
  supplier_id    BIGINT UNSIGNED NOT NULL,
  public_id      VARCHAR(30)     NOT NULL,
  status         VARCHAR(10)     NOT NULL DEFAULT 'posted', -- append-only
  reason         VARCHAR(60)     NOT NULL,                  -- damaged|wrong_item|expired|over_delivered|quality|other
  total          DECIMAL(19,4)   NOT NULL DEFAULT 0,
  credit_note_id BIGINT UNSIGNED NULL,
  note           VARCHAR(255)    NULL,
  created_by     BIGINT UNSIGNED NOT NULL,
  created_at     DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  UNIQUE KEY uq_sreturns_pid (tenant_id, public_id),
  KEY ix_sreturns_supplier (tenant_id, supplier_id),
  CONSTRAINT fk_sret_tenant    FOREIGN KEY (tenant_id)      REFERENCES tenants(id),
  CONSTRAINT fk_sret_branch    FOREIGN KEY (branch_id)      REFERENCES branches(id),
  CONSTRAINT fk_sret_supplier  FOREIGN KEY (supplier_id)    REFERENCES suppliers(id),
  CONSTRAINT fk_sret_credit    FOREIGN KEY (credit_note_id) REFERENCES supplier_credit_notes(id)
);

CREATE TABLE supplier_return_items (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  return_id   BIGINT UNSIGNED NOT NULL,
  product_id  BIGINT UNSIGNED NOT NULL,
  variant_id  BIGINT UNSIGNED NOT NULL DEFAULT 0,
  location_id BIGINT UNSIGNED NOT NULL,
  qty         DECIMAL(16,4)   NOT NULL,
  unit_cost   DECIMAL(19,4)   NOT NULL,
  CONSTRAINT fk_sretitem_return  FOREIGN KEY (return_id)   REFERENCES supplier_returns(id) ON DELETE CASCADE,
  CONSTRAINT fk_sretitem_product FOREIGN KEY (product_id)  REFERENCES products(id),
  CONSTRAINT fk_sretitem_loc     FOREIGN KEY (location_id) REFERENCES locations(id)
);

-- +goose Down
DROP TABLE supplier_return_items;
DROP TABLE supplier_returns;
DROP TABLE supplier_credit_allocations;
DROP TABLE supplier_credit_notes;
DROP TABLE supplier_payment_allocations;
DROP TABLE supplier_payments;
DROP TABLE supplier_invoice_items;
DROP TABLE supplier_invoices;
DROP TABLE goods_receipt_items;
DROP TABLE goods_receipts;
DROP TABLE purchase_order_items;
DROP TABLE purchase_orders;
DROP TABLE purchase_requisition_items;
DROP TABLE purchase_requisitions;
DROP TABLE supplier_contacts;
ALTER TABLE suppliers
  DROP COLUMN tax_pin,
  DROP COLUMN payment_terms,
  DROP COLUMN credit_limit,
  DROP COLUMN address,
  DROP COLUMN notes;
