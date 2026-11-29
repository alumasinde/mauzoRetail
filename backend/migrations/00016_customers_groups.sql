-- +goose Up
-- Phase 8 — customer groups, price tiers, credit ledger.
-- Groups carry a default discount percent; customer_group_prices is the
-- per-product tier list that wins over the tenant default price at checkout
-- (ADR 0006 resolution order). customer_adjustments is the append-only ledger
-- of manual balance moves (corrections, goodwill write-offs, opening
-- balances) — the payments outstanding read folds them in.

CREATE TABLE customer_groups (
    id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id    BIGINT UNSIGNED NOT NULL,
    public_id    CHAR(26)        NOT NULL,
    name         VARCHAR(60)     NOT NULL,
    description  VARCHAR(255)    NULL,
    discount_pct DECIMAL(5,2)    NOT NULL DEFAULT 0,   -- applied when no price-list row matches
    status       VARCHAR(10)     NOT NULL DEFAULT 'active', -- active|archived
    created_at   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_cgroups_public_id (public_id),
    UNIQUE KEY uq_cgroups_name (tenant_id, name),
    CONSTRAINT fk_cgroups_tenant FOREIGN KEY (tenant_id) REFERENCES tenants(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

ALTER TABLE customers
    ADD COLUMN group_id BIGINT UNSIGNED NULL AFTER business_name,
    ADD KEY ix_customers_group (tenant_id, group_id),
    ADD CONSTRAINT fk_customers_group FOREIGN KEY (group_id) REFERENCES customer_groups(id);

-- Per-group price list: a row wins the unit price for that product (variant_id
-- 0 = every variant of the product). variant_id is denormalised with 0 rather
-- than NULL so the unique key dedupes; integrity enforced by the service.
CREATE TABLE customer_group_prices (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id  BIGINT UNSIGNED NOT NULL,
    group_id   BIGINT UNSIGNED NOT NULL,
    product_id BIGINT UNSIGNED NOT NULL,
    variant_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
    price      DECIMAL(14,2)   NOT NULL,
    created_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_cgprices_row (group_id, product_id, variant_id),
    KEY ix_cgprices_product (tenant_id, product_id),
    CONSTRAINT fk_cgprices_tenant FOREIGN KEY (tenant_id) REFERENCES tenants(id),
    CONSTRAINT fk_cgprices_group FOREIGN KEY (group_id) REFERENCES customer_groups(id),
    CONSTRAINT fk_cgprices_product FOREIGN KEY (product_id) REFERENCES products(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Manual credit-account moves. kind 'debit' raises what the customer owes,
-- 'credit' lowers it. Append-only — a wrong adjustment is corrected by a
-- counter-entry, never edited or deleted.
CREATE TABLE customer_adjustments (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id   BIGINT UNSIGNED NOT NULL,
    public_id   CHAR(26)        NOT NULL,
    customer_id BIGINT UNSIGNED NOT NULL,
    kind        VARCHAR(10)     NOT NULL,             -- debit|credit
    amount      DECIMAL(14,2)   NOT NULL,
    reason      VARCHAR(255)    NOT NULL,
    created_by  BIGINT UNSIGNED NOT NULL,
    created_at  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_cadj_public_id (public_id),
    KEY ix_cadj_customer (tenant_id, customer_id),
    CONSTRAINT fk_cadj_tenant FOREIGN KEY (tenant_id) REFERENCES tenants(id),
    CONSTRAINT fk_cadj_customer FOREIGN KEY (customer_id) REFERENCES customers(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- +goose Down
DROP TABLE customer_adjustments;
DROP TABLE customer_group_prices;
ALTER TABLE customers
    DROP FOREIGN KEY fk_customers_group,
    DROP KEY ix_customers_group,
    DROP COLUMN group_id;
DROP TABLE customer_groups;
