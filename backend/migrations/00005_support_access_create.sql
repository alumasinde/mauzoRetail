-- +goose Up
-- Platform support access: explicit, time-boxed, audited (guide.md §12,
-- permissions.md §3). A grant lets a platform operator open a read-only
-- support session inside one tenant — never implicit access.
CREATE TABLE support_access_grants (
    id               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    public_id        CHAR(26)        NOT NULL,
    tenant_id        BIGINT UNSIGNED NOT NULL,
    platform_user_id BIGINT UNSIGNED NOT NULL,
    reason           VARCHAR(255)    NOT NULL,
    granted_at       DATETIME(3)     NOT NULL,
    expires_at       DATETIME(3)     NOT NULL,
    revoked_at       DATETIME(3)     NULL,
    created_at       DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_support_grants_public_id (public_id),
    KEY idx_support_grants_tenant (tenant_id, expires_at),
    KEY idx_support_grants_user (platform_user_id),
    CONSTRAINT fk_support_grants_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_support_grants_user FOREIGN KEY (platform_user_id) REFERENCES platform_users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- +goose Down
DROP TABLE support_access_grants;
