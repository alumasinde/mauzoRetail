# 0001 — Modular monolith in Go + MySQL 8

**Status:** Accepted · 2026-11-28

## Context
One team must ship an enterprise multi-tenant platform with strong
transactional guarantees (sale = stock + payment + audit in one transaction)
for three verticals, plus an offline Windows POS that reuses the same rules.

## Decision
- One Go API binary (`cmd/api`), one worker (`cmd/worker`), one migrator
  (`cmd/migrate`), sharing `backend/internal/modules/*`.
- Modules are isolated by package, service interfaces and the outbox; the
  registry gates them at runtime. No microservices in v1.
- MySQL 8 single schema with `tenant_id` on every tenant table and composite FKs.
- Pure domain libraries in `backend/pkg/*` are shared with the `pos/` module.

## Consequences
- Cross-module ACID transactions are simple; deployment is one artefact.
- Any module can later be extracted because modules never touch another
  module's tables.
- Enterprise tenants needing isolation get a dedicated database (ADR 0009),
  not a different codebase.
