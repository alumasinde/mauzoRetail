-- +goose Up
-- Phase 3b: branch groups (regions) and the approvals engine.

-- Named collections of branches (regions, formats). Members scoped to a group
-- reach every branch in it; group membership changes re-scope automatically.
CREATE TABLE branch_groups (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id  BIGINT UNSIGNED NOT NULL,
    public_id  CHAR(26)        NOT NULL,
    name       VARCHAR(80)     NOT NULL,
    created_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_branch_groups_public_id (public_id),
    UNIQUE KEY uq_branch_groups_tenant_id (tenant_id, id),
    UNIQUE KEY uq_branch_groups_tenant_name (tenant_id, name),
    CONSTRAINT fk_branch_groups_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE branch_group_branches (
    tenant_id BIGINT UNSIGNED NOT NULL,
    group_id  BIGINT UNSIGNED NOT NULL,
    branch_id BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (group_id, branch_id),
    KEY idx_bgb_tenant_branch (tenant_id, branch_id),
    CONSTRAINT fk_bgb_group FOREIGN KEY (tenant_id, group_id)
        REFERENCES branch_groups (tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT fk_bgb_branch FOREIGN KEY (tenant_id, branch_id)
        REFERENCES branches (tenant_id, id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Members may be scoped to whole groups in addition to single branches.
CREATE TABLE member_groups (
    tenant_id BIGINT UNSIGNED NOT NULL,
    user_id   BIGINT UNSIGNED NOT NULL,
    group_id  BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (user_id, group_id),
    KEY idx_member_groups_tenant_user (tenant_id, user_id),
    CONSTRAINT fk_member_groups_membership FOREIGN KEY (tenant_id, user_id)
        REFERENCES tenant_memberships (tenant_id, user_id) ON DELETE CASCADE,
    CONSTRAINT fk_member_groups_group FOREIGN KEY (tenant_id, group_id)
        REFERENCES branch_groups (tenant_id, id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Approval policies: which action needs sign-off, at what threshold, and who
-- may approve (a permission the approver must hold). NULL threshold = always.
CREATE TABLE approval_policies (
    id                 BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id          BIGINT UNSIGNED NOT NULL,
    action             VARCHAR(100)    NOT NULL,   -- e.g. sales.discount.apply
    threshold_amount   DECIMAL(15,2)   NULL,       -- approve above this money amount
    threshold_percent  DECIMAL(5,2)    NULL,       -- approve above this percent
    approver_permission VARCHAR(100)   NOT NULL,   -- permission approvers must hold
    created_at         DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at         DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_approval_policies_action (tenant_id, action),
    CONSTRAINT fk_approval_policies_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Requests are immutable once decided; separation of duties means the
-- requester can never be the decider.
CREATE TABLE approval_requests (
    id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id    BIGINT UNSIGNED NOT NULL,
    public_id    CHAR(26)        NOT NULL,
    policy_id    BIGINT UNSIGNED NULL,
    action       VARCHAR(100)    NOT NULL,
    entity_type  VARCHAR(40)     NOT NULL DEFAULT '',
    entity_id    VARCHAR(40)     NOT NULL DEFAULT '',
    payload      JSON            NULL,
    status       VARCHAR(20)     NOT NULL DEFAULT 'pending',  -- pending | approved | rejected | cancelled
    requested_by BIGINT UNSIGNED NOT NULL,
    decided_by   BIGINT UNSIGNED NULL,
    decided_at   DATETIME(3)     NULL,
    decision_note VARCHAR(255)   NULL,
    created_at   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_approval_requests_public_id (public_id),
    KEY idx_approval_requests_tenant_status (tenant_id, status),
    KEY idx_approval_requests_requester (tenant_id, requested_by),
    CONSTRAINT fk_approval_requests_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_approval_requests_policy FOREIGN KEY (policy_id) REFERENCES approval_policies (id) ON DELETE SET NULL,
    CONSTRAINT fk_approval_requests_requester FOREIGN KEY (requested_by) REFERENCES users (id),
    CONSTRAINT fk_approval_requests_decider FOREIGN KEY (decided_by) REFERENCES users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- +goose Down
DROP TABLE approval_requests;
DROP TABLE approval_policies;
DROP TABLE member_groups;
DROP TABLE branch_group_branches;
DROP TABLE branch_groups;
