-- +goose Up
-- Phase 5: inventory engine — append-only ledger, balances, batches,
-- serialized items, documents (adjustments, transfers, counts).

CREATE TABLE product_batches (
  id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tenant_id    BIGINT UNSIGNED NOT NULL,
  product_id   BIGINT UNSIGNED NOT NULL,
  variant_id   BIGINT UNSIGNED NOT NULL DEFAULT 0,        -- 0 = no variant
  batch_no     VARCHAR(60)      NOT NULL,
  expiry_date  DATE             NULL,
  received_at  DATETIME(3)      NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  created_at   DATETIME(3)      NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  UNIQUE KEY uq_batches_no (tenant_id, product_id, variant_id, batch_no),
  KEY ix_batches_expiry (tenant_id, expiry_date),
  CONSTRAINT fk_batch_tenant  FOREIGN KEY (tenant_id) REFERENCES tenants(id),
  CONSTRAINT fk_batch_product FOREIGN KEY (product_id) REFERENCES products(id)
);

-- inventory_movements is an append-only ledger: the only way stock ever
-- changes. qty is a signed delta in the product's base unit.
CREATE TABLE inventory_movements (
  id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tenant_id     BIGINT UNSIGNED NOT NULL,
  branch_id     BIGINT UNSIGNED NOT NULL,
  location_id   BIGINT UNSIGNED NOT NULL,
  product_id    BIGINT UNSIGNED NOT NULL,
  variant_id    BIGINT UNSIGNED NOT NULL DEFAULT 0,
  batch_id      BIGINT UNSIGNED NOT NULL DEFAULT 0,
  qty           DECIMAL(16,4)   NOT NULL,                 -- signed delta
  unit_cost     DECIMAL(16,4)   NULL,                     -- cost basis for inbound moves
  kind          VARCHAR(20)     NOT NULL,                 -- receive|sale|adjust|transfer_out|transfer_in|count|waste|return|reserve|release|damage|loss
  ref_type      VARCHAR(30)     NULL,                     -- adjustment|transfer|count|sale|wastage|receive|reservation
  ref_public_id VARCHAR(30)     NULL,
  reason        VARCHAR(40)     NULL,
  note          VARCHAR(255)    NULL,
  actor_id      BIGINT UNSIGNED NULL,
  created_at    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  KEY ix_mov_product (tenant_id, product_id, created_at),
  KEY ix_mov_branch  (tenant_id, branch_id, kind, created_at),
  KEY ix_mov_ref     (tenant_id, ref_type, ref_public_id),
  CONSTRAINT fk_mov_tenant   FOREIGN KEY (tenant_id) REFERENCES tenants(id),
  CONSTRAINT fk_mov_branch   FOREIGN KEY (branch_id) REFERENCES branches(id),
  CONSTRAINT fk_mov_location FOREIGN KEY (location_id) REFERENCES locations(id),
  CONSTRAINT fk_mov_product  FOREIGN KEY (product_id) REFERENCES products(id)
);

-- Derived balances; only ever written inside the same transaction as an
-- inventory_movements insert. avg_cost is the weighted-average cost (WAC,
-- ADR 0003). reserved_qty is stock committed to open orders/transfers.
CREATE TABLE inventory_balances (
  id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tenant_id    BIGINT UNSIGNED NOT NULL,
  branch_id    BIGINT UNSIGNED NOT NULL,
  location_id  BIGINT UNSIGNED NOT NULL,
  product_id   BIGINT UNSIGNED NOT NULL,
  variant_id   BIGINT UNSIGNED NOT NULL DEFAULT 0,
  batch_id     BIGINT UNSIGNED NOT NULL DEFAULT 0,
  qty          DECIMAL(16,4)    NOT NULL DEFAULT 0,
  reserved_qty DECIMAL(16,4)    NOT NULL DEFAULT 0,
  avg_cost     DECIMAL(16,4)    NOT NULL DEFAULT 0,
  updated_at   DATETIME(3)      NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uq_balances_row (tenant_id, location_id, product_id, variant_id, batch_id),
  KEY ix_balances_product (tenant_id, product_id),
  CONSTRAINT fk_bal_tenant   FOREIGN KEY (tenant_id) REFERENCES tenants(id),
  CONSTRAINT fk_bal_location FOREIGN KEY (location_id) REFERENCES locations(id),
  CONSTRAINT fk_bal_product  FOREIGN KEY (product_id) REFERENCES products(id)
);

-- Serialized items: one row per physical unit, tracked by serial number
-- and (for phones/devices) up to two IMEIs.
CREATE TABLE inventory_serials (
  id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tenant_id    BIGINT UNSIGNED NOT NULL,
  branch_id    BIGINT UNSIGNED NOT NULL,
  location_id  BIGINT UNSIGNED NOT NULL,
  product_id   BIGINT UNSIGNED NOT NULL,
  variant_id   BIGINT UNSIGNED NOT NULL DEFAULT 0,
  serial_no    VARCHAR(80)      NULL,                     -- NULL allowed only with an IMEI
  imei1        VARCHAR(20)      NULL,
  imei2        VARCHAR(20)      NULL,
  status       VARCHAR(15)      NOT NULL DEFAULT 'in_stock', -- in_stock|reserved|sold|in_transit|returned|damaged|lost
  ref_type     VARCHAR(30)      NULL,                     -- last document that moved it
  ref_public_id VARCHAR(30)     NULL,
  created_at   DATETIME(3)      NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at   DATETIME(3)      NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uq_serials_no  (tenant_id, product_id, variant_id, serial_no),
  UNIQUE KEY uq_serials_imei1 (tenant_id, imei1),
  UNIQUE KEY uq_serials_imei2 (tenant_id, imei2),
  KEY ix_serials_product (tenant_id, product_id),
  KEY ix_serials_loc (tenant_id, location_id, status),
  CONSTRAINT fk_ser_tenant   FOREIGN KEY (tenant_id) REFERENCES tenants(id),
  CONSTRAINT fk_ser_branch   FOREIGN KEY (branch_id) REFERENCES branches(id),
  CONSTRAINT fk_ser_location FOREIGN KEY (location_id) REFERENCES locations(id),
  CONSTRAINT fk_ser_product  FOREIGN KEY (product_id) REFERENCES products(id)
);

CREATE TABLE inventory_adjustments (
  id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tenant_id    BIGINT UNSIGNED NOT NULL,
  branch_id    BIGINT UNSIGNED NOT NULL,
  public_id    VARCHAR(30)      NOT NULL,
  status       VARCHAR(15)      NOT NULL DEFAULT 'pending', -- pending|approved|posted|rejected
  reason       VARCHAR(40)      NOT NULL,
  note         VARCHAR(255)     NULL,
  created_by   BIGINT UNSIGNED  NOT NULL,
  approved_by  BIGINT UNSIGNED  NULL,
  posted_at    DATETIME(3)      NULL,
  created_at   DATETIME(3)      NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at   DATETIME(3)      NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uq_adjustments_pid (tenant_id, public_id),
  CONSTRAINT fk_adj_tenant FOREIGN KEY (tenant_id) REFERENCES tenants(id),
  CONSTRAINT fk_adj_branch FOREIGN KEY (branch_id) REFERENCES branches(id)
);

CREATE TABLE inventory_adjustment_items (
  id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  adjustment_id BIGINT UNSIGNED NOT NULL,
  location_id   BIGINT UNSIGNED NOT NULL,
  product_id    BIGINT UNSIGNED NOT NULL,
  variant_id    BIGINT UNSIGNED NOT NULL DEFAULT 0,
  batch_id      BIGINT UNSIGNED NOT NULL DEFAULT 0,
  qty           DECIMAL(16,4)   NOT NULL,                 -- signed delta
  CONSTRAINT fk_adjitem_adj FOREIGN KEY (adjustment_id) REFERENCES inventory_adjustments(id) ON DELETE CASCADE
);

-- Transfers follow request → approve → dispatch → in_transit → receive,
-- with discrepancy flagging when received qty ≠ sent qty.
CREATE TABLE inventory_transfers (
  id             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tenant_id      BIGINT UNSIGNED NOT NULL,
  public_id      VARCHAR(30)     NOT NULL,
  from_branch_id BIGINT UNSIGNED NOT NULL,
  to_branch_id   BIGINT UNSIGNED NOT NULL,
  status         VARCHAR(15)     NOT NULL DEFAULT 'requested', -- requested|approved|in_transit|received|disputed|cancelled
  note           VARCHAR(255)    NULL,
  discrepancy_note VARCHAR(255)  NULL,
  created_by     BIGINT UNSIGNED NOT NULL,
  approved_by    BIGINT UNSIGNED NULL,
  requested_at   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  approved_at    DATETIME(3)     NULL,
  dispatched_at  DATETIME(3)     NULL,
  sent_at        DATETIME(3)     NULL,
  received_at    DATETIME(3)     NULL,
  created_at     DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at     DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uq_transfers_pid (tenant_id, public_id),
  CONSTRAINT fk_tr_tenant FOREIGN KEY (tenant_id) REFERENCES tenants(id),
  CONSTRAINT fk_tr_from   FOREIGN KEY (from_branch_id) REFERENCES branches(id),
  CONSTRAINT fk_tr_to     FOREIGN KEY (to_branch_id) REFERENCES branches(id)
);

CREATE TABLE inventory_transfer_items (
  id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  public_id    VARCHAR(30)     NOT NULL,
  transfer_id  BIGINT UNSIGNED NOT NULL,
  product_id   BIGINT UNSIGNED NOT NULL,
  variant_id   BIGINT UNSIGNED NOT NULL DEFAULT 0,
  qty_sent     DECIMAL(16,4)   NOT NULL,
  qty_received DECIMAL(16,4)   NULL,
  CONSTRAINT fk_tritem_tr FOREIGN KEY (transfer_id) REFERENCES inventory_transfers(id) ON DELETE CASCADE
);

CREATE TABLE inventory_counts (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  tenant_id   BIGINT UNSIGNED NOT NULL,
  branch_id   BIGINT UNSIGNED NOT NULL,
  public_id   VARCHAR(30)     NOT NULL,
  status      VARCHAR(15)     NOT NULL DEFAULT 'open',     -- open|posted|cancelled
  location_id BIGINT UNSIGNED NULL,                        -- NULL = whole branch
  note        VARCHAR(255)    NULL,
  created_by  BIGINT UNSIGNED NOT NULL,
  posted_at   DATETIME(3)     NULL,
  created_at  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  UNIQUE KEY uq_counts_pid (tenant_id, public_id),
  CONSTRAINT fk_cnt_tenant FOREIGN KEY (tenant_id) REFERENCES tenants(id),
  CONSTRAINT fk_cnt_branch FOREIGN KEY (branch_id) REFERENCES branches(id)
);

CREATE TABLE inventory_count_items (
  id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  public_id    VARCHAR(30)     NOT NULL,
  count_id     BIGINT UNSIGNED NOT NULL,
  location_id  BIGINT UNSIGNED NOT NULL,
  product_id   BIGINT UNSIGNED NOT NULL,
  variant_id   BIGINT UNSIGNED NOT NULL DEFAULT 0,
  batch_id     BIGINT UNSIGNED NOT NULL DEFAULT 0,
  expected_qty DECIMAL(16,4)   NOT NULL,
  counted_qty  DECIMAL(16,4)   NULL,                       -- NULL = not yet counted
  CONSTRAINT fk_cntitem_cnt FOREIGN KEY (count_id) REFERENCES inventory_counts(id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE inventory_count_items;
DROP TABLE inventory_counts;
DROP TABLE inventory_transfer_items;
DROP TABLE inventory_transfers;
DROP TABLE inventory_adjustment_items;
DROP TABLE inventory_adjustments;
DROP TABLE inventory_serials;
DROP TABLE inventory_balances;
DROP TABLE inventory_movements;
DROP TABLE product_batches;
