# Mauzo Retail — Progress Tracker

**Legend:** ⬜ Not started · 🟡 In progress · ✅ Done · ⛔ Blocked · ➖ Not applicable

**Columns:** **DB** = schema + migration + seed · **API** = repo, service, handler, routes,
permissions, validation · **UI** = working Svelte screen(s) wired to the API · **Tests** =
automated unit/integration tests · **Status** = overall (✅ only when every applicable
column is ✅ and docs are updated).

> Rule: a feature that only has a visual interface is **not done**. Money, payment,
> inventory, tax and authorization features must work end to end before you tick them.

---

## Summary

| # | Phase | Status |
|---|---|---|
| 0 | Project foundation & tooling | ✅ |
| 1 | Platform foundation, tenants & authentication | ✅ |
| 2 | Business profiles & onboarding | ✅ |
| 3 | Module registry & permissions | ✅ |
| 4 | Catalogue: products, variants, units & barcodes | ✅ |
| 5 | Inventory engine | ✅ |
| 6 | Purchasing & suppliers | ✅ |
| 7 | Sales, payments & POS operations | ⬜ |
| 8 | Customers & credit accounts | ⬜ |
| 9 | Returns, exchanges & refunds | ⬜ |
| 10 | Integrated finance & cash sessions | ⬜ |
| 11 | Industry extensions (clothing / hardware / electronics) | ⬜ |
| 12 | Reports & analytics | ⬜ |
| 13 | Windows POS terminal & offline synchronisation | ⬜ |
| 14 | Kenyan integrations (M-Pesa, eTIMS, notifications) | ⬜ |
| 15 | Production hardening & deployment | ⬜ |
| 16 | Enterprise capabilities (SSO, API/webhooks, DPA, HA) | ⬜ |

---

## Phase 0 — Project foundation & tooling

| Feature | Status |
|---|---|
| Repo structure (`backend/`, `frontend/`, `pos/`, `docs/`) | ✅ |
| README.md, docs/guide.md, progress.md | ✅ |
| docs/product.md (target market, editions, enterprise scope) | ✅ |
| docs/permissions.md, docs/adr/ (ADRs 0001–0009, all open decisions closed) | ✅ |
| `backend/go.mod`, `cmd/api`, `cmd/worker`, `cmd/migrate` | ✅ |
| `internal/config` (env vars + `.env` in dev) | ✅ |
| `internal/app` container wiring + graceful shutdown | ✅ |
| `internal/routes/app.go` master router (`/platform`, `/t`, `/pos`, `/hooks`) | ✅ |
| `core/db` pool, `WithTx`, tenant-scoped querier (+ integration tests) | ✅ |
| `core/httpx` JSON responses, error envelope, strict decode, pagination | ✅ |
| Middleware: request ID, slog, recover, CORS, rate limit | ✅ |
| `/healthz` and `/readyz` | ✅ |
| goose migrations (embedded) + `migrate up/down/status/seed/create` | ✅ |
| `audit_logs` table + audit writer | ✅ |
| Background worker runner (`internal/worker`, panic-safe) | ✅ |
| `pkg/money` decimal helpers, rounding, allocation (+ tests) | ✅ |
| `pkg/names` first/middle/last + display names + `+254` phone normalisation (+ tests) | ✅ |
| Integration-test harness (`internal/testutil`) | ✅ |
| Frontend pnpm workspace (`packages/ui`, `api-client`, `types`, `utils`) | ✅ |
| Design tokens + base components (Button, TextField, DataTable, Modal, Toaster, Spinner) | ✅ |
| Scaffold `apps/platform`, `apps/web`, `apps/pos` (Svelte 5 + TS strict) | ✅ |
| `pos/` module: own `go.mod`, Wails shell, `replace → ../backend` for `pkg/*` | ✅ |
| Lint/format: `gofmt`, `golangci-lint`, ESLint, Prettier, `svelte-check` | ✅ |
| `.gitignore`, `.gitattributes`, CI workflow | ✅ |

## Phase 1 — Platform foundation, tenants & authentication

| Feature | DB | API | UI | Tests | Status |
|---|---|---|---|---|---|
| `core/security`: argon2id hashing, token generation | ➖ | ✅ | ➖ | ✅ | ✅ |
| Users: normalised names (`first_name`, `middle_name`, `last_name` — no name blob) | ✅ | ✅ | ✅ | ✅ | ✅ |
| Phone normalisation to `+254…` on every person record | ✅ | ✅ | 🟡 | ✅ | 🟡 |
| Platform login / logout / sessions (hashed opaque tokens) | ✅ | ✅ | ✅ | ✅ | ✅ |
| Password recovery (email/SMS token) | ✅ | ✅ | ✅ | 🟡 | 🟡 |
| Optional MFA (TOTP) | ✅ | ✅ | ✅ | 🟡 | 🟡 |
| Login history, session revocation, device tracking | ✅ | ✅ | ✅ | ✅ | ✅ |
| Tenants: create / activate / suspend / view | ✅ | ✅ | ✅ | ✅ | ✅ |
| `tenant_memberships` (user ↔ tenant, owner flag) | ✅ | ✅ | ➖ | ✅ | ✅ |
| Tenant context middleware (from membership + switch, **never** a request param) | ➖ | ✅ | ➖ | ✅ | ✅ |
| Tenant invitations + staff onboarding | ✅ | ✅ | ✅ | ✅ | ✅ |
| Login rate limiting / lockout | ✅ | ✅ | ➖ | ✅ | ✅ |
| Audit log writer + platform audit viewer | ✅ | ✅ | ✅ | ✅ | ✅ |
| Platform support access: explicit, time-boxed, audited (no implicit tenant data) | ✅ | ✅ | ✅ | ✅ | ✅ |
| Platform shell + back-office shell (layout, nav, auth guard) | ➖ | ➖ | ✅ | ➖ | ✅ |

## Phase 2 — Business profiles & onboarding

| Feature | DB | API | UI | Tests | Status |
|---|---|---|---|---|---|
| Business profiles: clothing, hardware, electronics (+ custom) | ✅ | ✅ | ✅ | ✅ | ✅ |
| Profile templates: default modules, units, categories, settings, receipt | ✅ | ✅ | ✅ | ✅ | ✅ |
| Profile Engine: apply profile to tenant (idempotent) | ✅ | ✅ | ➖ | ✅ | ✅ |
| Profiles are defaults, not cages (any module enableable after) | ➖ | ✅ | ✅ | ✅ | ✅ |
| Subscription plans & tenant subscriptions | ✅ | ✅ | ✅ | ✅ | ✅ |
| Onboarding wizard: business info → profile → branches/locations | ✅ | ✅ | ✅ | ✅ | ✅ |
| Wizard: tax defaults, payment methods, terminals, first admin | ✅ | ✅ | ✅ | ✅ | ✅ |
| Default setup per tenant: main branch, main location, cash + M-Pesa accounts, owner role | ✅ | ✅ | ➖ | ✅ | ✅ |
| Tenant settings (key/value + JSON-schema validation) | ✅ | ✅ | ✅ | ✅ | ✅ |
| Counties reference table (47, seeded) — branches/customers reference it | ✅ | ✅ | ➖ | ✅ | ✅ |

## Phase 3 — Module registry & permissions

| Feature | DB | API | UI | Tests | Status |
|---|---|---|---|---|---|
| Module registry (code, deps, config schema, nav, widgets, `RecommendedFor`) | ✅ | ✅ | ✅ | ✅ | ✅ |
| Effective modules computed: core ∪ enabled ∧ platform-active ∧ in-plan | ➖ | ✅ | ➖ | ✅ | ✅ |
| Dependency resolution on enable/disable (`cascade`, `module_has_dependents`) | ➖ | ✅ | ✅ | ✅ | ✅ |
| **Graceful degradation:** disabled module → `module_disabled` 403, nav "Soon", widget placeholder — nothing else breaks | ➖ | ✅ | ✅ | ✅ | ✅ |
| `RequireModule` middleware | ➖ | ✅ | ➖ | ✅ | ✅ |
| Permission registry (`permissions.go` per module → DB sync, boot validation) | ✅ | ✅ | ➖ | ✅ | ✅ |
| Roles CRUD + role templates per tenant (`authz.RoleTemplates`) | ✅ | ✅ | ✅ | ✅ | ✅ |
| `Can(perm)` middleware + branch-scope check (`X-Branch-Id`) | ➖ | ✅ | ➖ | ✅ | ✅ |
| No-escalation rule (grant/assign only what you hold) | ➖ | ✅ | ➖ | ✅ | ✅ |
| Staff: CRUD, roles, branch assignment (names normalised) | ✅ | ✅ | ✅ | ✅ | ✅ |
| Dynamic navigation API (modules × permissions) | ➖ | ✅ | ✅ | ✅ | ✅ |
| Sensitive permissions → audit + supervisor PIN at POS | ➖ | ✅ | ✅ | ➖ | 🟡 PIN lands with POS (Phase 7) |
| Separation of duties config (thresholds, initiator ≠ approver) | ✅ | ✅ | ✅ | ➖ | ✅ |
| `approvals` module: multi-level approval engine + policies | ✅ | ✅ | ✅ | ➖ | ✅ |
| Branch groups / regions; role scope to branch or group | ✅ | ✅ | ✅ | ➖ | ✅ |
| Default role templates per [permissions.md](docs/permissions.md) | ✅ | ✅ | ➖ | ✅ | ✅ |

## Phase 4 — Catalogue: products, variants, units & barcodes

| Feature | DB | API | UI | Tests | Status |
|---|---|---|---|---|---|
| Categories (tree) / brands |✅|✅|✅|✅|✅|
| Units of measure + per-product conversions (`pkg/unitconv`) |✅|✅|✅|✅|✅|
| Products: physical, service; `tracking_mode` per product (quantity/variant/serialized/batch/weighted/length/composite) |✅|✅|✅|✅|✅|
| Product variants + normalised attributes (size, colour…) |✅|✅|✅|✅|✅|
| Multiple barcodes per product/variant, unique per tenant |✅|✅|✅|✅|✅|
| `pkg/barcode`: EAN/UPC validation, weighted-barcode rules | ➖ |✅|✅|✅|✅|
| Supplier product codes (`product_suppliers`) |✅|✅|✅|✅|✅|
| Tax categories on products (inclusive/exclusive per tenant setting) |✅|✅|✅|✅|✅|
| Reorder levels, product status, archive-instead-of-delete |✅|✅|✅|✅|✅|
| Product images / attachments (storage interface) |✅|✅|✅|✅|✅|
| Import / export (CSV/XLSX) | ➖ |✅|✅|✅|✅|
| Barcode label printing | ➖ |✅|✅|✅|✅|
| No industry columns on `products` — extension tables only |✅|✅| ➖ |✅|✅|

## Phase 5 — Inventory engine

| Feature | DB | API | UI | Tests | Status |
|---|---|---|---|---|---|
| Inventory locations per branch (shop_floor/back_store/warehouse/damaged/quarantine) | ✅ | ✅ | ✅ | ✅ | ✅ |
| Stock movement ledger — append-only, the ONLY way stock changes | ✅ | ✅ | ✅ | ✅ | ✅ |
| `inventory_balances` projection, updated in the same tx (null-variant-safe unique key) | ✅ | ✅ | ✅ | ✅ | ✅ |
| Serialised items table (serial + dual IMEI, per-tenant unique) | ✅ | ✅ | ✅ | ✅ | ✅ |
| Product batches (expiry, FEFO rotation policy) | ✅ | ✅ | ✅ | ✅ | ✅ |
| Stock adjustments (reason codes, approval workflow) | ✅ | ✅ | ✅ | ✅ | ✅ |
| Transfers: request → approve → dispatch → in-transit → receive → discrepancies | ✅ | ✅ | ✅ | ✅ | ✅ |
| Stocktaking / cycle counts + variance posting | ✅ | ✅ | ✅ | ✅ | ✅ |
| Reserved / damaged / lost stock states | ✅ | ✅ | ✅ | ✅ | ✅ |
| Negative stock: blocked by default, explicit tenant policy + reporting if allowed | ✅ | ✅ | ✅ | ✅ | ✅ |
| Valuation: weighted-average cost per branch; serial actual cost ([ADR 0003](docs/adr/0003-inventory-costing-wac.md)) | ✅ | ✅ | ✅ | ✅ | ✅ |
| Reorder alerts + low-stock report | ✅ | ✅ | ✅ | ✅ | ✅ |
| `SELECT … FOR UPDATE` locking, consistent order, deadlock retry | ➖ | ✅ | ➖ | ✅ | ✅ |

## Phase 6 — Purchasing & suppliers

| Feature | DB | API | UI | Tests | Status |
|---|---|---|---|---|---|
| Suppliers (KRA PIN, terms, credit limit; contact person normalised) | ✅ | ✅ | ✅ | ✅ | ✅ |
| Purchase requisitions (optional): draft → submitted → approved → converted | ✅ | ✅ | ✅ | ✅ | ✅ |
| Purchase orders: draft → approve → partial → received/closed | ✅ | ✅ | ✅ | ✅ | ✅ |
| Goods receipts — stock moves ONLY on receipt, never on PO | ✅ | ✅ | ✅ | ✅ | ✅ |
| Partial receipts + discrepancy recording (rejected qty + reason, never enters stock) | ✅ | ✅ | ✅ | ✅ | ✅ |
| Supplier invoices (separate document from GRN, dup `invoice_no` per supplier blocked) | ✅ | ✅ | ✅ | ✅ | ✅ |
| Supplier payments + allocations + credit notes | ✅ | ✅ | ✅ | ✅ | ✅ |
| Supplier balances / payables derived from documents | ✅ | ✅ | ✅ | ✅ | ✅ |
| Supplier price comparison + purchase history | ✅ | ✅ | ✅ | ✅ | ✅ |
| Supplier returns (outbound movements + auto credit note) | ✅ | ✅ | ✅ | ✅ | ✅ |

## Phase 7 — Sales, payments & POS operations

| Feature | DB | API | UI | Tests | Status |
|---|---|---|---|---|---|
| Sale lifecycle (draft → pending_payment → completed → cancelled/partially_paid/refunded) | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Sale completion in ONE tx (sale + items + movements + balances + payments + allocations + audit + outbox) | ⬜ | ⬜ | ➖ | ⬜ | ⬜ |
| Idempotency keys / duplicate-completion prevention | ⬜ | ⬜ | ➖ | ⬜ | ⬜ |
| Sale-item snapshots (description, SKU, unit price, unit cost survive later edits) | ⬜ | ⬜ | ➖ | ⬜ | ⬜ |
| Payment methods registry (cash, M-Pesa, card, bank, credit — seeded, configurable) | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| `payments` + `payment_allocations` (split tender, many-to-many) | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Quotations / sales orders (non-POS flow) | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| POS screen: scanner-first, barcode lookup, search, variant pick, keyboard shortcuts | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |
| POS as a back-office nav entry (`/pos`, same UI as exe, `HttpRuntime`, online-first; cashier-only users land on `/pos`) | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |
| Browser sessions register as terminals (`device_type = browser`), own cash sessions | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Held/suspended sales | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Item & sale discounts (permission + approval thresholds) | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Cash sessions: open float → movements → blind count → variance → review | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Physical cash vs M-Pesa kept separate in session totals | ⬜ | ⬜ | ➖ | ⬜ | ⬜ |
| Credit sales (permission + customer credit limit) | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Voids (controlled, audited — completed sales never edited) | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Serialised sale: lock + mark the exact unit sold | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Receipts: tenant template engine (`pkg/receiptfmt`), tax + M-Pesa breakdown | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Concurrent checkout tests (two terminals, last unit, duplicate requests) | ➖ | ➖ | ➖ | ⬜ | ⬜ |

## Phase 8 — Customers & credit accounts

| Feature | DB | API | UI | Tests | Status |
|---|---|---|---|---|---|
| Customers (normalised names + optional `business_name`, `+254` phones) | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Customer groups + pricing tiers | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Purchase history | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |
| Credit accounts: limits, transactions traceable to sale/payment/adjustment | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Outstanding balances + statements | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Credit-limit changes gated by permission (cashier creates ≠ approves) | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |
| Credit collections (allocate payments to open documents) | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |

## Phase 9 — Returns, exchanges & refunds

| Feature | DB | API | UI | Tests | Status |
|---|---|---|---|---|---|
| Returns reference original sale; returnable-quantity validation | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Condition classification: sellable / damaged / defective / inspect / supplier-return | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Serialised return: match original serial/IMEI + ownership status | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Stock reversal via compensating movements (no deletes) | ⬜ | ⬜ | ➖ | ⬜ | ⬜ |
| Refunds: payment record or customer credit — never cash-out-of-thin-air | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Exchanges (difference settlement) | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Financial reversal + audit + return receipt | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |

## Phase 10 — Integrated finance & cash sessions

| Feature | DB | API | UI | Tests | Status |
|---|---|---|---|---|---|
| `financial_accounts` (cash, bank, M-Pesa till, petty cash) per tenant/branch | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| `financial_transactions` (in/out, referenced to source docs) | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Expenses: categories, submit → approve → pay (unpaid ≠ cash out) | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Internal account transfers + deposits/withdrawals | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Receivables / payables derived from documents + allocations | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Cash-flow + branch financial reports | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |
| Gross profit: net sales − COGS (historical unit cost), VAT-as-liability handled | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |
| Payment reconciliation (accounts vs documents) | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Terminology enforced: revenue ≠ payments received ≠ cash balance | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |

## Phase 11 — Industry extensions

| Feature | DB | API | UI | Tests | Status |
|---|---|---|---|---|---|
| Clothing: fashion collections, size/colour profiles | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Clothing: variant performance report (size × colour) | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |
| Hardware: per-unit pricing (bag/pallet/piece), fractional sales | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Hardware: product specifications table | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Electronics: `product_electronics_details` (model, specs) | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Electronics: warranties (start/end, provider, linked to sale + serial) | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Electronics: warranty claims + device service records | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Electronics: serial history report, warranty-expiry reminders | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |
| Extensions off ⇒ core sales/inventory unaffected (module test) | ➖ | ➖ | ➖ | ⬜ | ⬜ |
| Bale/mitumba management (later) | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |

## Phase 12 — Reports & analytics

| Feature | DB | API | UI | Tests | Status |
|---|---|---|---|---|---|
| Dashboard widget registry (module × permission; placeholders when off) | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |
| Owner dashboard: sales, gross profit, expenses, balances, valuation, top products | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |
| Cashier dashboard: session, today's sales, pending payments, sync status | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |
| Sales reports (date, branch, cashier, product, category, method, returns) | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |
| Inventory reports (valuation, movement, ageing, dead stock, reorder) | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |
| Purchasing reports (by supplier, history, outstanding invoices) | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |
| Finance reports (income/expense, cash flow, balances, profit) | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |
| Metrics always derived from transactions — no hand-maintained totals | ➖ | ⬜ | ➖ | ⬜ | ⬜ |
| Export CSV/XLSX (async for large ranges) | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |
| Notifications (bell + delivery status) | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |

## Phase 13 — Windows POS terminal & offline synchronisation

| Feature | DB | API | UI | Tests | Status |
|---|---|---|---|---|---|
| `pos/` Wails shell building `MauzoRetailPOS.exe` | ➖ | ➖ | ⬜ | ➖ | ⬜ |
| Shared `packages/pos-ui` checkout UI + `posRuntime` adapter (Wails ⇄ Http) | ➖ | ➖ | ⬜ | ⬜ | ⬜ |
| Local SQLite schema (`pos/localdb`) + migrations | ➖ | ➖ | ➖ | ⬜ | ⬜ |
| Terminal registration + device identity + revocation | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Terminal heartbeat → online/offline status | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Delta catalogue/price/tax/staff download (version cursor) | ⬜ | ⬜ | ➖ | ⬜ | ⬜ |
| **Terminal stock allocation** for offline selling (never oversell) | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Offline sales: client UUIDs, sequence, idempotency → sync queue | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Upload endpoint: idempotent, acknowledged before queue clear | ⬜ | ⬜ | ➖ | ⬜ | ⬜ |
| Conflict detection (oversell, price change) + manager review queue | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Queue survives restart; ops never silently dropped | ➖ | ➖ | ➖ | ⬜ | ⬜ |
| Cashier PIN login, supervisor PIN, auto-lock | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| ESC/POS printing 58/80mm (USB / :9100 / spooler); PROVISIONAL banner offline | ➖ | ➖ | ⬜ | ⬜ | ⬜ |
| Credentials in Windows Credential Manager; no secrets in the .exe | ➖ | ➖ | ➖ | ⬜ | ⬜ |
| Sync status indicator on POS + monitoring in back-office | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |
| Pairing code flow + device key pair; encrypted local SQLite (DPAPI) | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Signed installer, update channels (`stable`/`pilot`), minimum-version enforcement | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |
| "Download POS for Windows" in the POS nav entry | ➖ | ⬜ | ⬜ | ➖ | ⬜ |

## Phase 14 — Kenyan integrations

| Feature | DB | API | UI | Tests | Status |
|---|---|---|---|---|---|
| Per-tenant Daraja credentials (encrypted, server-only) | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| STK Push: initiate → pending → verified callback → reconcile → complete sale | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| C2B confirmation/validation callbacks (dedupe by txn code) | ⬜ | ⬜ | ➖ | ⬜ | ⬜ |
| Provider transaction records + raw responses (redacted, retained per policy) | ⬜ | ⬜ | ➖ | ⬜ | ⬜ |
| Status-query fallback for missing callbacks; manual reconciliation | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| M-Pesa feed to POS (SSE) + branch scoping | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |
| Never treat "STK accepted" as paid; never hold a DB tx open for it | ➖ | ⬜ | ➖ | ⬜ | ⬜ |
| eTIMS route decided: OSCU per branch via adapter ([ADR 0007](docs/adr/0007-etims-route.md)) — **verify current KRA spec + integrator certification before building** | ➖ | ➖ | ➖ | ➖ | ⬜ |
| Tax engine: categories, effective-dated rates, inclusive/exclusive (`pkg/taxcalc`) | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Tax snapshot per sale line; VAT-as-liability | ⬜ | ⬜ | ➖ | ⬜ | ⬜ |
| eTIMS boundary: invoice records, submission queue, retries, reconciliation | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Notifications: outbox → SMS/email/WhatsApp provider interface | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Events: receipt, payment confirm, credit reminder, warranty expiry, low stock, invites | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |

## Phase 15 — Production hardening & deployment

| Feature | Status |
|---|---|
| `deploy/` Dockerfiles (api, worker) + compose + nginx | ⬜ |
| TLS, static `web`/`platform` hosting, `/api` proxy, SSE settings | ⬜ |
| Secrets via env/vault; none in images or the .exe | ⬜ |
| Structured logs, metrics, uptime + error monitoring | ⬜ |
| Automated DB backups + **tested restore** | ⬜ |
| Load/concurrency tests vs targets (POS lookup p95 <150 ms, sale p95 <500 ms) | ⬜ |
| Security pass: tenant/branch isolation tests, CSRF, rate limits, uploads | ⬜ |
| POS .exe code signing + installer + update channel | ⬜ |
| CI/CD pipeline | ⬜ |
| Environments dev/test/staging/prod; no prod data in dev | ⬜ |
| Pilot rollout + feedback loop | ⬜ |

## Phase 16 — Enterprise capabilities

| Feature | DB | API | UI | Tests | Status |
|---|---|---|---|---|---|
| Enforced MFA policy, session/idle policies, IP allow-list | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| SSO: OIDC + SAML 2.0, IdP group → role mapping, JIT, break-glass owner | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Scoped API keys + per-key rate limits | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Signed outbound webhooks + retries + delivery log | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| OpenAPI specs per module (`docs/api/`) | ➖ | ⬜ | ➖ | ⬜ | ⬜ |
| Accounting export (QuickBooks / Sage / Xero formats) | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |
| Audit-log export + plan-based retention | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Kenya DPA 2019: `privacy` module (export, erasure, consent), DPA template, ODPC registration | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Envelope encryption of tenant secrets | ⬜ | ⬜ | ➖ | ⬜ | ⬜ |
| Dedicated-database / private deployment option | ➖ | ⬜ | ➖ | ⬜ | ⬜ |
| HA: ≥ 2 API instances, MySQL replica, RPO ≤ 15 min / RTO ≤ 4 h drill | ➖ | ⬜ | ➖ | ⬜ | ⬜ |
| Observability: metrics, traces, terminal fleet dashboard | ➖ | ⬜ | ⬜ | ⬜ | ⬜ |
| Third-party penetration test | ➖ | ➖ | ➖ | ⬜ | ⬜ |

---

## Change log

| Date | Change |
|---|---|
| 2026-11-28 | Spec analysed → `docs/guide.md` + `progress.md`. Layout (`backend/` Go, `frontend/` Svelte workspace, `pos/` exe), module catalogue, normalised-name rule (first/middle/last), Kenyan-market defaults (KES, +254, counties, M-Pesa, eTIMS boundary) and the 16-phase plan defined. |
| 2026-11-28 | **Final docs v1.0.** Added `docs/product.md` (Kenyan target market, verticals, segments, editions, enterprise capabilities, NFRs), `docs/permissions.md`, ADRs 0001–0009 closing every open decision. POS fixed as back-office nav entry `/pos` + `MauzoRetailPOS.exe`. Added Phase 16 (enterprise). |
| 2026-11-28 | **Phase 0 scaffold built & verified.** `backend/` Go module `mauzoretail` (chi, sqlx, goose, argon2id): `cmd/{api,worker,migrate}`, `internal/{app,config,routes,worker,testutil}`, `internal/core/{db,httpx,middleware,logger,audit,authz,identity,tenancy,security}`, `modules/system` health (`/healthz`,`/readyz`), embedded goose migration `00001_core_audit_logs`, seed registry, `pkg/money` + `pkg/names` (first/middle/last, +254 phones). `frontend/` pnpm workspace `@mauzoretail/*`: `ui` (tokens + ~20 base components), `api-client`, `types`, `utils`, `pos-ui` (`PosRuntime` seam + `Till`); apps `web`/`platform` (SvelteKit static, ports 5173/5174, `/api` proxy) + `pos` (Vite → `pos/frontend/dist`, port 5175). `pos/` Wails module `mauzoretail-pos` with `replace => ../backend` reusing `pkg/names`. Lint/format configs + GitHub Actions CI. Verified: `go test ./...` green incl. live-DB integration, goose applied to `mauzo_retail`, `golangci-lint` 0 issues, `pnpm check`/`lint`/`test`/`build` green, API+web dev servers smoke-tested. |
| 2026-11-28 | **Phase 1 built & verified.** Backend: migrations 00002–00005 (`tenants`, `platform_users`, `auth_sessions`/`auth_login_history`/`auth_password_resets`, global `users` + `tenant_memberships` + `tenant_invitations`, `support_access_grants`); `core/{mail,modules}` + `middleware` (`Authenticate`, `RequireActor(Any)`, `Can`, `RequireModule`, `BranchScope`); modules `auth` (platform+tenant login, MFA tickets/TOTP, password resets, hashed opaque sessions, lockout, login history, switch-tenant, support sessions), `tenants`, `users` (membership model: global users + memberships + invitations, platform operators), `audit`, `supportaccess` (time-boxed grants → read-only sessions, audited, revocable); `seeds/foundation` (super admin + demo tenant + owner). Frontend: auth stores + guards + shells on `web` (5173) and `platform` (5174); web pages login/forgot/reset/accept-invite/employees/audit/account (MFA, sessions, history, tenant switcher); platform pages login/forgot/reset/tenants/users/audit/support-access/account. Verified live: both login flows, member invite→accept→login, suspend kills sessions, support grant→read-only session→write 403→revoke kills session; `go test`, `golangci-lint` 0 issues, `pnpm check/lint/test/build` all green. |
| 2026-11-28 | **Phase 3 built & verified.** Backend: `core/modules` descriptor registry (deps, nav, widgets, config schema, `RecommendedFor`, `Sections`, `Closure`/`Dependents`/`MissingDeps`, cycle validation) + mauzoRetail catalogue; migrations 00010 (`permissions`, `modules`, `tenant_modules.source`, `roles`, `role_permissions`, `member_branches`) + 00011 (`branch_groups` + `branch_group_branches` + `member_groups`, `approval_policies` + `approval_requests`); `core/cache` TTL caches; modules `registry` (platform switch, tenant toggles w/ dep cascade `module_has_dependents`, plan gate `module_not_in_plan`, platform tenant overrides, `GET /t/navigation`), `roles` (9 system templates incl. limits, custom roles, no-escalation, customized/reset, `ProvisionTenant`/`ProvisionAll`/`SyncTemplates`/`SyncPermissions`, `AccessService` resolving role-code → perms + effective modules + branch scope w/ 30s caches), `approvals` (policies w/ amount/percent thresholds + approver permission, requests, atomic decide, initiator ≠ approver enforced in SQL), `branches` +groups CRUD; `users` member role validated against DB roles + `PATCH /t/users/{id}/access` (all_branches | branches | groups); boot `SyncReferenceData` = SyncRegistry + SyncPermissions + ProvisionAll + SyncTemplates, refused without `registerall` (`authz.MarkComplete`); auth `SetAccess` swaps template loader → real loader. Frontend: dynamic sidebar from `/t/navigation` (server-computed sections × permissions, "Soon" for unbuilt pages), `/roles` editor (permission groups, sensitive badges, limits, reset/delete), `/employees` + branch/group access modal + dynamic role lists, `/modules` toggles w/ reasons + plan gating, `/approvals` requests + policies tabs, `/branches` + groups tab. Verified live: pre-existing tenant roles provisioned at boot, login resolves real perms, dep cascade + plan gate + platform override, group-scoped member access, policies CRUD; `go test` green incl. RBAC integration (`testutil/rbactest`), `golangci-lint` 0 issues, `pnpm check/lint` clean. |
| 2026-11-28 | **Phase 2 built & verified.** Backend: migrations 00006–00009 (`counties` 47-seeded, `business_types`+`business_profiles`, `plans`+`tenant_subscriptions`, `tenant_settings`+`tenant_modules`, `branches`+`locations`+`pos_terminals`, tenants onboarding columns); `core/settings` JSON-schema-validated key/value store; `core/modules.Closure`; modules `settings`, `registry` (tenant_modules store; Phase 3 adds resolution), `businesstypes` (profile engine: apply = modules+settings in one tx, idempotent), `subscriptions` (plans + trialing assign), `branches` (+county FK, resolvers, `/t/counties`), `locations` (per-branch stock locations, auto "Main Store"), `terminals` (registration + activation codes), `onboarding` (8-step wizard state machine → business, profile, plan, modules, branch, team invite, preferences, terminal, complete); `seeds/catalogue` (counties, 4 types+profiles, Starter/Business/Enterprise). Frontend: dynamic wizard at `/onboarding` (stepper, type/plan cards, module chips, transitions; layout redirects un-onboarded tenants), `/branches` org page (branches/locations/terminals tabs + forms), `/settings` grouped editor, `/terminals` redirect; platform `/subscriptions` plan CRUD + `/modules` profile viewer. Verified live: full wizard walked end-to-end (profile applied 18 modules, plan trialing, branch+Main Store, terminal, done); `go test` green, `golangci-lint` 0 issues, `pnpm check/lint/test/build` green. |
| 2026-11-28 | **Phase 4 built & verified.** Backend: migration `00012_catalog_create` (categories, brands, units + seeded conversions, products + `tracking_mode`/`tax_category` + sell-by `length`, variants, barcodes, components, images, `suppliers`, `product_suppliers`, `reorder_levels`); `pkg/barcode` (EAN/UPC validation, scale-label parse, Code128 labels); `pkg/unitconv` (unit-kind conversion via factor-to-base); `catalog` module adapted from mauzoPOS — product CRUD with kind/tracking/tax consistency, per-variant barcodes unique per tenant, components, supplier links, per-branch reorder levels via `BranchResolver`, `StockSource` seam deferring stock data to Phase 5, archive-instead-of-delete, images on disk store, CSV/XLSX import/export (new columns), scale-barcode lookup (`pos.scale_barcode_prefix` setting), Code128 label patterns; perms `catalog.product.view`/`catalog.product.manage`/`catalog.import.run`/`suppliers.supplier.manage`. Frontend: `/catalog` (search, filters, stats, import/export, product drawer), `/catalog/taxonomy` (categories/brands/units/suppliers tabs), `/catalog/labels` (Code128 print sheet), ProductForm extended (tracking mode, tax category, sell-by length w/ kind-filtered units, supplier rows, reorder rows per branch); ui +Sparkline/AreaChart/DonutChart/PageHeader/StatCard/Select; types `catalog.ts`. Verified live: variants+EAN-13 create, barcode lookup, scale-label decode (price-embedded), supplier link, reorder set, length/weighted modes, CSV import (validation errors) + export, archive→archived list; `go test` green, `golangci-lint` 0 issues, `pnpm check/lint/build` green. |
| 2026-11-28 | **Phase 5 built & verified.** Backend: migration `00013_inventory_create` (mauzoPOS `stock_*` → `inventory_movements`/`inventory_balances(+reserved_qty)`/`inventory_adjustments(+_items)`/`inventory_transfers(+_items)`/`inventory_counts(+_items)`/`product_batches`/`reorder_levels`, FK→ existing `locations`, new `inventory_serials` w/ serial+imei+imei2 per-tenant unique, transfer timestamps `requested/approved/dispatched_at`); `inventory` module — append-only ledger (only stock write path), same-tx balance projection, WAC `avg_cost` per branch (ADR 0003), `checkNegative` enforcing `inventory.allow_negative_stock` policy uniformly across `post()` AND `postOne` (direct ops + documents), `resolveLines` serial enforcement (`len==qty` for serialized, forbidden otherwise) + `insertSerials`/`Serials`/`LookupSerial`, `Reserve`/`Release` → `AddReserved` guard, `WithTxRetry` (MySQL 1213+1205 retry) on posting paths, `PostStockInTx` seam for sales; transfers `requested→approved→in_transit→received|disputed` + cancel, self-approve rejected, branch-access checks; counts w/ variance posting; adjustments pending→approved→posted w/ initiator≠approver; `catalog/stock.go` `StockReader` seam implemented by `projection.go` (Totals/BranchTotals/DailyNet — catalog never imports inventory); perms `inventory.stock.view`/`inventory.adjust.create`/`inventory.adjust.approve`/`inventory.transfer.create`/`inventory.transfer.dispatch`/`inventory.transfer.receive`/`inventory.count.manage`/`inventory.count.post`/`inventory.allocation.manage`; `branches.OnCreated` hook → `CreateDefault` location (no import cycle). Frontend: `/inventory` tabs stock(+reserved col)/movements/**serials**(list+IMEI lookup)/reorders/valuation + expiring banner + Documents link; `/inventory/documents` tabs adjustments/transfers/counts; `StockOpModal` + serial capture (`serial,imei1,imei2` per unit for serialized products); `/settings` + inventory negative-stock toggle; types `inventory.ts`. Verified live: receive+WAC+batch, serial enforce + IMEI lookup, reserve/release + over-reserve reject, negative block→policy allow→block (uniform on wastage AND transfer dispatch), transfer request→approve→dispatch→receive w/ shortfall→disputed, adjustment approve+post by different role, count post w/ variance, valuation per branch, FEFO batches, reorders, catalog list stock via seam; `go test` green, `golangci-lint` 0 issues, `pnpm check/lint` green. |
