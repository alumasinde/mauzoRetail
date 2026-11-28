-- +goose Up
-- Stock locations inside a branch: shop floor, store, warehouse, damaged.
CREATE TABLE locations (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id  BIGINT UNSIGNED NOT NULL,
    branch_id  BIGINT UNSIGNED NOT NULL,
    public_id  CHAR(26)        NOT NULL,
    code       VARCHAR(20)     NOT NULL,
    name       VARCHAR(120)    NOT NULL,
    type       VARCHAR(20)     NOT NULL DEFAULT 'store', -- shop_floor | store | warehouse | damaged
    is_default TINYINT(1)      NOT NULL DEFAULT 0,
    status     VARCHAR(20)     NOT NULL DEFAULT 'active', -- active | closed
    created_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_locations_public_id (public_id),
    UNIQUE KEY uq_locations_branch_code (branch_id, code),
    CONSTRAINT fk_locations_tenant_branch FOREIGN KEY (tenant_id, branch_id)
        REFERENCES branches (tenant_id, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- POS terminals (browser + exe). Activation codes land with device pairing.
CREATE TABLE pos_terminals (
    id                        BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id                 BIGINT UNSIGNED NOT NULL,
    branch_id                 BIGINT UNSIGNED NOT NULL,
    public_id                 CHAR(26)        NOT NULL,
    name                      VARCHAR(120)    NOT NULL,
    device_type               VARCHAR(20)     NOT NULL DEFAULT 'browser', -- browser | desktop
    status                    VARCHAR(20)     NOT NULL DEFAULT 'pending', -- pending | active | disabled
    device_name               VARCHAR(120)    NULL,
    activated_at              DATETIME(3)     NULL,
    last_seen_at              DATETIME(3)     NULL,
    activation_code_hash      VARCHAR(128)    NULL,
    activation_code_expires_at DATETIME(3)    NULL,
    created_at                DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at                DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_pos_terminals_public_id (public_id),
    CONSTRAINT fk_pos_terminals_tenant_branch FOREIGN KEY (tenant_id, branch_id)
        REFERENCES branches (tenant_id, id),
    KEY idx_pos_terminals_tenant (tenant_id, branch_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- +goose Down
DROP TABLE pos_terminals;
DROP TABLE locations;
