-- +goose Up
-- Onboarding + business-profile fields on tenants.
ALTER TABLE tenants
    ADD COLUMN business_type   VARCHAR(30)     NULL,
    ADD COLUMN county_id       BIGINT UNSIGNED NULL,
    ADD COLUMN kra_pin         VARCHAR(20)     NULL,
    ADD COLUMN vat_registered  TINYINT(1)      NOT NULL DEFAULT 0,
    ADD COLUMN address         VARCHAR(255)    NULL,
    ADD COLUMN onboarding_step INT             NOT NULL DEFAULT 0,
    ADD COLUMN onboarded_at    DATETIME(3)     NULL,
    ADD CONSTRAINT fk_tenants_county FOREIGN KEY (county_id) REFERENCES counties (id);

-- Arbitrary key/value configuration, validated against registered JSON schemas.
CREATE TABLE tenant_settings (
    tenant_id  BIGINT UNSIGNED NOT NULL,
    `key`      VARCHAR(120)    NOT NULL,
    `value`    JSON            NOT NULL,
    updated_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (tenant_id, `key`),
    CONSTRAINT fk_tenant_settings_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Enabled modules per tenant. Module codes come from profile templates, plans
-- and (Phase 3) the module registry.
CREATE TABLE tenant_modules (
    tenant_id BIGINT UNSIGNED NOT NULL,
    module    VARCHAR(60)     NOT NULL,
    enabled   TINYINT(1)      NOT NULL DEFAULT 1,
    config    JSON            NULL,
    PRIMARY KEY (tenant_id, module),
    CONSTRAINT fk_tenant_modules_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Branches are the tenant's physical sites. The first is flagged main.
CREATE TABLE branches (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id  BIGINT UNSIGNED NOT NULL,
    public_id  CHAR(26)        NOT NULL,
    code       VARCHAR(20)     NOT NULL,
    name       VARCHAR(120)    NOT NULL,
    phone      VARCHAR(40)     NULL,
    location   VARCHAR(190)    NULL,
    county_id  BIGINT UNSIGNED NULL,
    is_main    TINYINT(1)      NOT NULL DEFAULT 0,
    status     VARCHAR(20)     NOT NULL DEFAULT 'active', -- active | closed
    created_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_branches_public_id (public_id),
    UNIQUE KEY uq_branches_tenant_id (tenant_id, id),
    UNIQUE KEY uq_branches_tenant_code (tenant_id, code),
    CONSTRAINT fk_branches_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_branches_county FOREIGN KEY (county_id) REFERENCES counties (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

