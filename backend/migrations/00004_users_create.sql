-- +goose Up
-- Users are GLOBAL identities: one person can be a member of several tenants
-- (a supplier's auditor, an owner of two shops). tenant_memberships carries
-- the per-tenant role and branch scope; the role is a template code until the
-- roles tables land in Phase 3 (memberships then gain role_id).
CREATE TABLE users (
    id             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    public_id      CHAR(26)        NOT NULL,
    first_name     VARCHAR(60)     NOT NULL,
    middle_name    VARCHAR(60)     NULL,
    last_name      VARCHAR(60)     NOT NULL,
    email          VARCHAR(190)    NOT NULL,
    phone          VARCHAR(40)     NULL,                        -- +254… normalised (pkg/names)
    password_hash  VARCHAR(255)    NULL,                        -- NULL until invite accepted / reset
    status         VARCHAR(20)     NOT NULL DEFAULT 'active',   -- active | disabled
    totp_secret    VARCHAR(64)     NULL,
    totp_enabled   TINYINT(1)      NOT NULL DEFAULT 0,
    recovery_codes JSON            NULL,
    last_login_at  DATETIME(3)     NULL,
    created_at     DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at     DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_users_public_id (public_id),
    UNIQUE KEY uq_users_email (email),
    KEY idx_users_name (last_name, first_name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- The user ↔ tenant link. role is an authz template code (owner, admin, …)
-- until Phase 3 replaces it with a roles row; is_owner marks the founding
-- membership that can never be removed.
CREATE TABLE tenant_memberships (
    id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id    BIGINT UNSIGNED NOT NULL,
    user_id      BIGINT UNSIGNED NOT NULL,
    role         VARCHAR(40)     NOT NULL,
    is_owner     TINYINT(1)      NOT NULL DEFAULT 0,
    all_branches TINYINT(1)      NOT NULL DEFAULT 1,
    status       VARCHAR(20)     NOT NULL DEFAULT 'active',     -- active | disabled
    invited_by   BIGINT UNSIGNED NULL,                          -- users.id who invited
    joined_at    DATETIME(3)     NULL,
    created_at   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_memberships_tenant_user (tenant_id, user_id),
    KEY idx_memberships_user (user_id),
    CONSTRAINT fk_memberships_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_memberships_user FOREIGN KEY (user_id) REFERENCES users (id),
    CONSTRAINT fk_memberships_inviter FOREIGN KEY (invited_by) REFERENCES users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Staff invitations: emailed links that create the user (or attach an existing
-- one) plus their membership on acceptance. Only the token hash is stored.
CREATE TABLE tenant_invitations (
    id               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id        BIGINT UNSIGNED NOT NULL,
    public_id        CHAR(26)        NOT NULL,
    email            VARCHAR(190)    NOT NULL,
    first_name       VARCHAR(60)     NOT NULL,
    middle_name      VARCHAR(60)     NULL,
    last_name        VARCHAR(60)     NOT NULL,
    role             VARCHAR(40)     NOT NULL,
    token_hash       CHAR(64)        NOT NULL,
    invited_by       BIGINT UNSIGNED NOT NULL,
    expires_at       DATETIME(3)     NOT NULL,
    accepted_at      DATETIME(3)     NULL,
    accepted_user_id BIGINT UNSIGNED NULL,
    revoked_at       DATETIME(3)     NULL,
    created_at       DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_invitations_public_id (public_id),
    UNIQUE KEY uq_invitations_token_hash (token_hash),
    KEY idx_invitations_tenant (tenant_id, email),
    CONSTRAINT fk_invitations_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_invitations_inviter FOREIGN KEY (invited_by) REFERENCES users (id),
    CONSTRAINT fk_invitations_user FOREIGN KEY (accepted_user_id) REFERENCES users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- +goose Down
DROP TABLE tenant_invitations;
DROP TABLE tenant_memberships;
DROP TABLE users;
