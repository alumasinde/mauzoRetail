-- +goose Up
-- Phase 7 — sales, payments, POS operations.
-- Documents are append-only: completed sales are never edited (voids reverse
-- through compensating rows); stock changes only via inventory_movements.

-- Terminal device identity: browser surfaces register with a caller-declared
-- device_key; exe pairing adds device_token_hash (issued_at already written by
-- the repo — the column arrives here).
ALTER TABLE pos_terminals
    ADD COLUMN device_key                 VARCHAR(64)  NULL,
    ADD COLUMN device_token_hash          VARCHAR(128) NULL,
    ADD COLUMN activation_code_issued_at  DATETIME(3)  NULL,
    ADD UNIQUE KEY uq_terminals_device_key (tenant_id, device_key),
    ADD KEY idx_terminals_type (tenant_id, device_type, status);

-- Per-tenant document numbering (sale_no, quote_no, …). Written with
-- LAST_INSERT_ID arithmetic inside the document's transaction.
CREATE TABLE tenant_counters (
    tenant_id   BIGINT UNSIGNED NOT NULL,
    name        VARCHAR(30)     NOT NULL,
    value       BIGINT UNSIGNED NOT NULL DEFAULT 0,
    PRIMARY KEY (tenant_id, name),
    CONSTRAINT fk_counters_tenant FOREIGN KEY (tenant_id) REFERENCES tenants(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Tender registry per tenant. `kind` drives behaviour (cash sessions split
-- physical cash from M-Pesa on kind); `code` is the registry key so a store
-- can run e.g. two M-Pesa tills. Seeded on first read (cash, mpesa, card,
-- bank); 'credit' is a sale flag, not a tender.
CREATE TABLE payment_methods (
    id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id           BIGINT UNSIGNED NOT NULL,
    code                VARCHAR(40)     NOT NULL,
    kind                VARCHAR(20)     NOT NULL,        -- cash|mobile_money|card|bank|other
    label               VARCHAR(60)     NOT NULL,
    requires_reference  TINYINT(1)      NOT NULL DEFAULT 0,
    enabled             TINYINT(1)      NOT NULL DEFAULT 1,
    sort_order          INT             NOT NULL DEFAULT 0,
    created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_pmethods_code (tenant_id, code),
    CONSTRAINT fk_pmethods_tenant FOREIGN KEY (tenant_id) REFERENCES tenants(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Customers (Phase 8 adds groups, tiers, statements; Phase 7 needs records +
-- credit limits for credit sales). Names stay normalised (no name blob).
CREATE TABLE customers (
    id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id     BIGINT UNSIGNED NOT NULL,
    public_id     CHAR(26)        NOT NULL,
    first_name    VARCHAR(60)     NOT NULL,
    middle_name   VARCHAR(60)     NULL,
    last_name     VARCHAR(60)     NOT NULL,
    business_name VARCHAR(120)    NULL,
    phone         VARCHAR(20)     NOT NULL,               -- +254 normalised
    email         VARCHAR(160)    NULL,
    kra_pin       VARCHAR(20)     NULL,
    credit_limit  DECIMAL(14,2)   NOT NULL DEFAULT 0,
    status        VARCHAR(15)     NOT NULL DEFAULT 'active', -- active|archived
    notes         VARCHAR(255)    NULL,
    created_at    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_customers_public_id (public_id),
    KEY ix_customers_phone (tenant_id, phone),
    KEY ix_customers_status (tenant_id, status),
    CONSTRAINT fk_customers_tenant FOREIGN KEY (tenant_id) REFERENCES tenants(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Sales. Draft/held rows are mutable working documents; completed rows are
-- append-only — voids post compensating movements and void the payments.
CREATE TABLE sales (
    id               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id        BIGINT UNSIGNED NOT NULL,
    branch_id        BIGINT UNSIGNED NOT NULL,
    public_id        CHAR(26)        NOT NULL,
    sale_no          VARCHAR(20)     NOT NULL,              -- S-000042
    status           VARCHAR(15)     NOT NULL DEFAULT 'draft',
                     -- draft|held|pending_payment|completed|partially_paid|cancelled|voided|refunded
    customer_id      BIGINT UNSIGNED NULL,
    terminal_id      BIGINT UNSIGNED NULL,
    session_id       BIGINT UNSIGNED NULL,                  -- cash session for till sales
    user_id          BIGINT UNSIGNED NOT NULL,              -- cashier/seller
    currency         CHAR(3)         NOT NULL DEFAULT 'KES',
    subtotal         DECIMAL(14,2)   NOT NULL DEFAULT 0,
    discount_total   DECIMAL(14,2)   NOT NULL DEFAULT 0,
    tax_total        DECIMAL(14,2)   NOT NULL DEFAULT 0,
    total            DECIMAL(14,2)   NOT NULL DEFAULT 0,
    sale_discount_pct DECIMAL(5,2)   NOT NULL DEFAULT 0,    -- whole-sale discount
    on_credit        DECIMAL(14,2)   NOT NULL DEFAULT 0,    -- amount left on customer's account
    amount_paid      DECIMAL(14,2)   NOT NULL DEFAULT 0,    -- cache; recomputed from allocations
    note             VARCHAR(255)    NULL,
    idempotency_key  VARCHAR(64)     NULL,
    completed_at     DATETIME(3)     NULL,
    voided_at        DATETIME(3)     NULL,
    voided_by        BIGINT UNSIGNED NULL,
    void_reason      VARCHAR(255)    NULL,
    created_by       BIGINT UNSIGNED NOT NULL,
    created_at       DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at       DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_sales_public_id (public_id),
    UNIQUE KEY uq_sales_no (tenant_id, sale_no),
    UNIQUE KEY uq_sales_idem (tenant_id, idempotency_key),
    KEY ix_sales_branch (tenant_id, branch_id, status, created_at),
    KEY ix_sales_customer (tenant_id, customer_id),
    KEY ix_sales_session (session_id),
    CONSTRAINT fk_sales_tenant FOREIGN KEY (tenant_id) REFERENCES tenants(id),
    CONSTRAINT fk_sales_branch FOREIGN KEY (branch_id) REFERENCES branches(id),
    CONSTRAINT fk_sales_customer FOREIGN KEY (customer_id) REFERENCES customers(id),
    CONSTRAINT fk_sales_terminal FOREIGN KEY (terminal_id) REFERENCES pos_terminals(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Sale lines. description/sku/unit_price/unit_cost are snapshots — later
-- product edits never rewrite a sold line.
CREATE TABLE sale_items (
    id               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id        BIGINT UNSIGNED NOT NULL,
    sale_id          BIGINT UNSIGNED NOT NULL,
    product_id       BIGINT UNSIGNED NOT NULL,
    variant_id       BIGINT UNSIGNED NOT NULL DEFAULT 0,
    description      VARCHAR(200)    NOT NULL,              -- product name snapshot
    sku              VARCHAR(60)     NOT NULL,
    qty              DECIMAL(14,3)   NOT NULL,
    unit_price       DECIMAL(14,2)   NOT NULL,
    price_overridden TINYINT(1)      NOT NULL DEFAULT 0,
    discount_pct     DECIMAL(5,2)    NOT NULL DEFAULT 0,
    discount_amount  DECIMAL(14,2)   NOT NULL DEFAULT 0,
    tax_rate         DECIMAL(5,2)    NOT NULL DEFAULT 0,
    tax_amount       DECIMAL(14,2)   NOT NULL DEFAULT 0,
    unit_cost        DECIMAL(14,2)   NULL,                  -- cost snapshot for GP
    line_total       DECIMAL(14,2)   NOT NULL,              -- qty*price - discount (net)
    PRIMARY KEY (id),
    KEY ix_sitems_sale (sale_id),
    KEY ix_sitems_product (tenant_id, product_id),
    CONSTRAINT fk_sitems_sale FOREIGN KEY (sale_id) REFERENCES sales(id),
    CONSTRAINT fk_sitems_product FOREIGN KEY (product_id) REFERENCES products(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Exact physical units sold (serialised products). A unit sells once.
CREATE TABLE sale_item_serials (
    id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    sale_item_id BIGINT UNSIGNED NOT NULL,
    serial_id    BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_sitem_serial (sale_item_id, serial_id),  -- a voided sale's link must not block resale
    KEY ix_sis_serial (serial_id),
    CONSTRAINT fk_sis_item FOREIGN KEY (sale_item_id) REFERENCES sale_items(id),
    CONSTRAINT fk_sis_serial FOREIGN KEY (serial_id) REFERENCES inventory_serials(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Quotations / sales orders (non-POS flow). Convert → draft sale.
CREATE TABLE sales_quotes (
    id              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id       BIGINT UNSIGNED NOT NULL,
    branch_id       BIGINT UNSIGNED NOT NULL,
    public_id       CHAR(26)        NOT NULL,
    quote_no        VARCHAR(20)     NOT NULL,               -- Q-000042
    status          VARCHAR(15)     NOT NULL DEFAULT 'draft', -- draft|sent|accepted|converted|expired|cancelled
    customer_id     BIGINT UNSIGNED NULL,
    valid_until     DATE            NULL,
    currency        CHAR(3)         NOT NULL DEFAULT 'KES',
    subtotal        DECIMAL(14,2)   NOT NULL DEFAULT 0,
    discount_total  DECIMAL(14,2)   NOT NULL DEFAULT 0,
    tax_total       DECIMAL(14,2)   NOT NULL DEFAULT 0,
    total           DECIMAL(14,2)   NOT NULL DEFAULT 0,
    note            VARCHAR(255)    NULL,
    converted_sale_id BIGINT UNSIGNED NULL,
    created_by      BIGINT UNSIGNED NOT NULL,
    created_at      DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at      DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_quotes_public_id (public_id),
    UNIQUE KEY uq_quotes_no (tenant_id, quote_no),
    KEY ix_quotes_branch (tenant_id, branch_id, status),
    CONSTRAINT fk_quotes_tenant FOREIGN KEY (tenant_id) REFERENCES tenants(id),
    CONSTRAINT fk_quotes_branch FOREIGN KEY (branch_id) REFERENCES branches(id),
    CONSTRAINT fk_quotes_customer FOREIGN KEY (customer_id) REFERENCES customers(id),
    CONSTRAINT fk_quotes_sale FOREIGN KEY (converted_sale_id) REFERENCES sales(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE sales_quote_items (
    id              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    quote_id        BIGINT UNSIGNED NOT NULL,
    product_id      BIGINT UNSIGNED NOT NULL,
    variant_id      BIGINT UNSIGNED NOT NULL DEFAULT 0,
    description     VARCHAR(200)    NOT NULL,
    sku             VARCHAR(60)     NOT NULL,
    qty             DECIMAL(14,3)   NOT NULL,
    unit_price      DECIMAL(14,2)   NOT NULL,
    discount_pct    DECIMAL(5,2)    NOT NULL DEFAULT 0,
    tax_rate        DECIMAL(5,2)    NOT NULL DEFAULT 0,
    tax_amount      DECIMAL(14,2)   NOT NULL DEFAULT 0,
    line_total      DECIMAL(14,2)   NOT NULL,
    PRIMARY KEY (id),
    KEY ix_qitems_quote (quote_id),
    CONSTRAINT fk_qitems_quote FOREIGN KEY (quote_id) REFERENCES sales_quotes(id),
    CONSTRAINT fk_qitems_product FOREIGN KEY (product_id) REFERENCES products(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Customer payments (supplier side lives in supplier_payments). One payment
-- can settle several sales; one sale can take several payments (split tender).
CREATE TABLE payments (
    id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id    BIGINT UNSIGNED NOT NULL,
    public_id    CHAR(26)        NOT NULL,
    method_id    BIGINT UNSIGNED NOT NULL,
    customer_id  BIGINT UNSIGNED NULL,
    session_id   BIGINT UNSIGNED NULL,                      -- cash session when taken at a till
    amount       DECIMAL(14,2)   NOT NULL,
    currency     CHAR(3)         NOT NULL DEFAULT 'KES',
    reference    VARCHAR(80)     NULL,                      -- M-Pesa code, card auth, cheque no
    status       VARCHAR(15)     NOT NULL DEFAULT 'posted', -- posted|pending|voided|failed
    received_by  BIGINT UNSIGNED NOT NULL,
    paid_at      DATETIME(3)     NOT NULL,
    note         VARCHAR(255)    NULL,
    created_at   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_payments_public_id (public_id),
    KEY ix_payments_session (session_id),
    KEY ix_payments_customer (tenant_id, customer_id),
    KEY ix_payments_method (tenant_id, method_id),
    CONSTRAINT fk_payments_tenant FOREIGN KEY (tenant_id) REFERENCES tenants(id),
    CONSTRAINT fk_payments_method FOREIGN KEY (method_id) REFERENCES payment_methods(id),
    CONSTRAINT fk_payments_customer FOREIGN KEY (customer_id) REFERENCES customers(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE payment_allocations (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id  BIGINT UNSIGNED NOT NULL,
    payment_id BIGINT UNSIGNED NOT NULL,
    sale_id    BIGINT UNSIGNED NOT NULL,
    amount     DECIMAL(14,2)   NOT NULL,
    voided_at  DATETIME(3)     NULL,   -- set when the linked sale is voided
    created_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_alloc_payment_sale (payment_id, sale_id),
    KEY ix_alloc_sale (sale_id),
    CONSTRAINT fk_alloc_tenant FOREIGN KEY (tenant_id) REFERENCES tenants(id),
    CONSTRAINT fk_alloc_payment FOREIGN KEY (payment_id) REFERENCES payments(id),
    CONSTRAINT fk_alloc_sale FOREIGN KEY (sale_id) REFERENCES sales(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Cash sessions: one open session per terminal (enforced by locking the
-- terminal row in the open transaction). expected_cash/variance are frozen at
-- close; "blind" = the cashier only submits the counted amount.
CREATE TABLE cash_sessions (
    id             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id      BIGINT UNSIGNED NOT NULL,
    branch_id      BIGINT UNSIGNED NOT NULL,
    terminal_id    BIGINT UNSIGNED NOT NULL,
    user_id        BIGINT UNSIGNED NOT NULL,
    public_id      CHAR(26)        NOT NULL,
    status         VARCHAR(15)     NOT NULL DEFAULT 'open',  -- open|closed|reviewed
    float_amount   DECIMAL(14,2)   NOT NULL,
    counted_cash   DECIMAL(14,2)   NULL,
    expected_cash  DECIMAL(14,2)   NULL,
    variance       DECIMAL(14,2)   NULL,                     -- counted - expected
    opened_at      DATETIME(3)     NOT NULL,
    closed_at      DATETIME(3)     NULL,
    reviewed_by    BIGINT UNSIGNED NULL,
    reviewed_at    DATETIME(3)     NULL,
    review_note    VARCHAR(255)    NULL,
    created_at     DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_csessions_public_id (public_id),
    KEY ix_csessions_terminal (terminal_id, status),
    KEY ix_csessions_branch (tenant_id, branch_id, status),
    CONSTRAINT fk_csessions_tenant FOREIGN KEY (tenant_id) REFERENCES tenants(id),
    CONSTRAINT fk_csessions_terminal FOREIGN KEY (terminal_id) REFERENCES pos_terminals(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Manual cash movements (paid-in, paid-out, manager pickup). Sale receipts
-- are derived from payments — never hand-maintained totals.
CREATE TABLE cash_session_movements (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    session_id BIGINT UNSIGNED NOT NULL,
    kind       VARCHAR(15)     NOT NULL,                      -- pay_in|pay_out|pickup
    amount     DECIMAL(14,2)   NOT NULL,
    reason     VARCHAR(120)    NOT NULL,
    actor_id   BIGINT UNSIGNED NOT NULL,
    created_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY ix_csm_session (session_id),
    CONSTRAINT fk_csm_session FOREIGN KEY (session_id) REFERENCES cash_sessions(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Durable outbox: written inside the business transaction; the notifications
-- worker (Phase 14) drains it.
CREATE TABLE outbox_events (
    id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id     BIGINT UNSIGNED NOT NULL,
    kind          VARCHAR(40)     NOT NULL,                    -- sale.completed, …
    payload       JSON            NOT NULL,
    status        VARCHAR(15)     NOT NULL DEFAULT 'pending',  -- pending|sent|failed
    attempts      INT             NOT NULL DEFAULT 0,
    next_retry_at DATETIME(3)     NULL,
    created_at    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    sent_at       DATETIME(3)     NULL,
    PRIMARY KEY (id),
    KEY ix_outbox_pending (status, next_retry_at),
    CONSTRAINT fk_outbox_tenant FOREIGN KEY (tenant_id) REFERENCES tenants(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- +goose Down
DROP TABLE outbox_events;
DROP TABLE cash_session_movements;
DROP TABLE cash_sessions;
DROP TABLE payment_allocations;
DROP TABLE payments;
DROP TABLE sales_quote_items;
DROP TABLE sales_quotes;
DROP TABLE sale_item_serials;
DROP TABLE sale_items;
DROP TABLE sales;
DROP TABLE customers;
DROP TABLE payment_methods;
DROP TABLE tenant_counters;
ALTER TABLE pos_terminals
    DROP KEY uq_terminals_device_key,
    DROP KEY idx_terminals_type,
    DROP COLUMN device_key,
    DROP COLUMN device_token_hash,
    DROP COLUMN activation_code_issued_at;
