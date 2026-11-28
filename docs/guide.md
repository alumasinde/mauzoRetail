# Mauzo Retail — Engineering Guide

**Status:** Final (v1.0, 2026-11-28)

Enterprise-grade, multi-tenant retail business-management platform for the
**Kenyan market** — clothing & fashion, hardware & building materials, and
electronics & phone businesses, from a single shop to a multi-branch chain
(target market and editions: [product.md](product.md)). One codebase, three
applications, one backend. The POS is one operational module inside the
platform, not the product itself, and ships on **two surfaces with one UI**:
a **"POS" entry in the back-office navigation** and the Windows desktop app
**`MauzoRetailPOS.exe`**.

| App | Path | Users | Tech |
|---|---|---|---|
| **Platform Admin** | `frontend/apps/platform` | SaaS operators | Svelte 5 + TS (SvelteKit, static SPA) |
| **Business Back-office** | `frontend/apps/web` | Tenant owners, managers, accountants, storekeepers, auditors | Svelte 5 + TS (SvelteKit, static SPA) |
| **POS — nav module** | `frontend/apps/web` route `/pos` (sidebar entry "POS") | Cashiers, supervisors | Shared `pos-ui` screens, `HttpRuntime`, online-first |
| **POS — desktop exe** | `pos/` + `frontend/apps/pos` → `MauzoRetailPOS.exe` | Cashiers, supervisors | Shared `pos-ui` screens, Wails v2, local SQLite, **full offline** |
| **API + workers** | `backend/` | All of the above | Go, chi, MySQL 8, REST/JSON, SSE |

### Documentation map

| Document | Purpose |
|---|---|
| [product.md](product.md) | Target market, applications, editions, enterprise capabilities, scope, NFRs |
| guide.md (this file) | Engineering rules, architecture, conventions |
| [permissions.md](permissions.md) | Permission catalogue + default role matrix |
| [adr/](adr/) | Architecture decision records (all §17 decisions are closed there) |
| [progress.md](../progress.md) | Phase / feature tick-list |

---

## 1. Guiding principles

1. **Configuration over conditionals.** Business profiles, modules, taxes, units,
   payment methods, receipt layouts and categories come from data (profiles +
   module registry + tenant settings + seed tables). Never write
   `if businessType == "electronics"` in feature code. Ask the registry instead:
   `modules.Enabled(ctx, "serialized_items")`.
2. **Business logic lives in Go.** Svelte renders data and collects input. Money,
   tax, pricing, permissions and stock rules run in Go. The POS reuses the **same
   Go packages** (`backend/pkg/...`) offline, so the logic is never rewritten in
   TypeScript.
3. **No god files.** Files are split per entity. Soft limit is ~300 lines. When a
   `repo.go` / `service.go` / `handler.go` grows past that, split it per entity:
   `product_repo.go`, `variant_repo.go`, `transfer_service.go` …
4. **A switched-off module must never break the platform.** Modules are loosely
   coupled: they communicate through service interfaces and the outbox, declare
   dependencies in the registry, and are gated by `RequireModule`. Disabling one
   hides its nav, gates its routes and drops its dependents — the rest keeps
   working (see §4).
5. **The backend checks everything.** Tenant scope, branch scope, module
   enablement and permissions are enforced in middleware and services. The UI
   hides controls for usability only.
6. **Financial records are append-only.** Completed sales, payments, stock
   movements and fiscal invoices are never edited or deleted. Corrections go
   through reversals, returns, credit notes and adjustments — each audited.
7. **Idempotency everywhere money or stock moves.** Sale completion, payments,
   M-Pesa callbacks and sync uploads carry idempotency keys and unique
   constraints.
8. **People's names are normalised.** Every person record stores `first_name`,
   `middle_name` (nullable), `last_name` — never a single `name` blob. Display
   names are computed. Phone numbers are stored normalised to `+254…`.
9. **Nothing Kenyan is hardcoded.** Currency, VAT rates, counties, M-Pesa
   credentials, receipt text and tax rules live in settings, seed tables and
   integration records — not in source.
10. **Docker-ready, not Docker-dependent.** All config comes from env vars, apps
    are stateless, logs go to stdout, migrations run as a separate command.

---

## 2. Repository layout

```
mauzoRetail/
├── README.md
├── progress.md                  # ⬜🟡✅ tick-list of phases / modules / features
├── docs/
│   ├── product.md               # target market, editions, enterprise scope
│   ├── guide.md                 # this file
│   ├── permissions.md           # permission catalogue + default role matrix
│   ├── adr/                     # architecture decision records (NNNN-title.md)
│   ├── api/                     # OpenAPI specs per module
│   └── reference/               # UI + receipt reference images
├── backend/                     # ALL server-side Go (one go.mod)
│   ├── cmd/
│   │   ├── api/main.go          # tiny: load config → app.New() → serve
│   │   ├── worker/main.go       # background jobs (eTIMS retries, M-Pesa, reports)
│   │   └── migrate/main.go      # migrations up/down/status + seed
│   ├── internal/
│   │   ├── app/                 # bootstrap & dependency wiring (container.go, server.go)
│   │   ├── config/              # env parsing → typed Config
│   │   ├── routes/app.go        # MASTER router: mounts every module's routes
│   │   ├── worker/              # background job runner
│   │   ├── testutil/            # integration-test DB helper (skips if DB unavailable)
│   │   ├── core/                # shared infrastructure (no business rules)
│   │   │   ├── db/              # pool, tx helper, tenant-scoped querier, migration runner
│   │   │   ├── logger/          # slog setup
│   │   │   ├── httpx/           # JSON responses, error envelope, pagination
│   │   │   ├── middleware/      # auth, tenant, branch, permission, module, ratelimit, requestid
│   │   │   ├── authz/           # permission registry + checker
│   │   │   ├── tenancy/         # tenant context, resolver
│   │   │   ├── idempotency/     # idempotency-key store
│   │   │   ├── audit/           # audit log writer
│   │   │   ├── events/          # in-process event bus + outbox
│   │   │   ├── security/        # argon2id, tokens, MFA (TOTP)
│   │   │   └── validate/        # request validation
│   │   └── modules/             # ONE folder per business module (see §3, §8)
│   │       ├── tenants/  subscriptions/  businesstypes/  registry/
│   │       ├── auth/     users/          roles/          onboarding/
│   │       ├── branches/ locations/      terminals/      settings/
│   │       ├── catalog/  pricing/        inventory/      purchasing/
│   │       ├── suppliers/ sales/         pos/            payments/
│   │       ├── customers/ returns/       finance/        reports/
│   │       ├── notifications/ mpesa/     etims/          sync/
│   │       ├── clothing/ hardware/       electronics/    audit/
│   │       ├── dashboard/ system/        registerall/
│   ├── pkg/                     # PURE, dependency-free domain libs shared by API + POS
│   │   ├── money/               # decimal money, rounding rules
│   │   ├── taxcalc/             # inclusive/exclusive VAT, breakdowns
│   │   ├── pricecalc/           # price lists, bulk pricing, promotions evaluation
│   │   ├── unitconv/            # units of measure + conversion factors
│   │   ├── barcode/             # EAN/UPC validation, weighted-barcode parsing
│   │   ├── names/               # first/middle/last normalisation, display names, +254 phones
│   │   └── receiptfmt/          # template JSON → render tree (ESC/POS, HTML, PDF)
│   ├── migrations/              # SQL migrations (goose), NNNNN_module_change.sql
│   ├── seeds/                   # profiles, modules, permissions, units, counties, tax defaults
│   ├── .env.example
│   └── go.mod
├── frontend/                    # ALL Svelte code (pnpm workspace)
│   ├── package.json
│   ├── pnpm-workspace.yaml
│   ├── packages/
│   │   ├── ui/                  # design tokens + reusable Svelte 5 components
│   │   ├── pos-ui/              # shared POS checkout screens + posRuntime interface
│   │   ├── api-client/          # typed fetch client, error handling, auth refresh
│   │   ├── types/               # shared TS types
│   │   └── utils/               # formatting (KSh, dates, +254 phones), keyboard helpers
│   └── apps/
│       ├── platform/            # Platform Admin dashboard
│       ├── web/                 # Tenant back-office — screens grouped PER MODULE
│       └── pos/                 # POS UI (built into the pos/ Wails .exe)
├── pos/                         # The Windows terminal — its own project folder
│   ├── go.mod                   # separate module; imports backend/pkg/* via `replace`
│   ├── main.go
│   ├── wails.json               # frontend dir → ../frontend/apps/pos
│   ├── bindings/                # Go methods exposed to Svelte (cart, scan, print…), per concern
│   ├── localdb/                 # SQLite schema + repos (modernc.org/sqlite, no CGO)
│   ├── syncagent/               # outbox uploader + catalogue downloader
│   ├── printing/                # ESC/POS driver (USB / network / Windows spooler)
│   └── settings/                # terminal-local config
└── deploy/                      # (later) Dockerfiles, compose, nginx
```

`pos/` keeps its own `go.mod` so the API never links Wails/SQLite drivers.
`backend/pkg/*` stays dependency-free precisely so `pos/` can import the same
money, tax, unit-conversion and receipt code the server uses.

---

## 3. Backend module convention

Every module in `backend/internal/modules/<name>/` has the same shape. Files are
split **per entity**, never one `service.go` holding everything:

```
inventory/
├── module.go                  # descriptor: ID, deps, permissions, Register(container)
├── routes.go                  # func Routes(r chi.Router, h *Handlers) — route wiring ONLY
├── permissions.go             # const PermStockAdjust = "inventory.adjust.create" … + Register()
├── errors.go                  # module sentinel errors
├── movement_model.go          # StockMovement struct + domain methods
├── movement_repo.go           # SQL for movements (always tenant-scoped)
├── movement_service.go        # business rules, transactions, events
├── movement_handler.go        # HTTP: decode → service → encode
├── balance_model.go
├── balance_repo.go
├── balance_service.go
├── transfer_model.go
├── transfer_repo.go
├── transfer_service.go
├── transfer_handler.go
├── count_model.go / count_repo.go / count_service.go / count_handler.go
├── movement_service_test.go
└── inventory_integration_test.go
```

Rules:

- `routes.go` only wires routes and attaches permission/module guards. No logic.
- Handlers stay thin: decode → call one service method → encode.
- Services own transactions (`db.WithTx(ctx, func(tx) error {…})`), audit calls
  and outbox events.
- Repos take a tenant-scoped querier. **`tenant_id` comes from the authenticated
  context, never from the request.**
- Modules talk to each other through **service interfaces the consumer defines**
  — never through another module's repos or tables.
- `main.go` stays under ~30 lines. Wiring lives in `internal/app`. Mounting lives
  in `internal/routes/app.go`:

```go
func New(c *app.Container) http.Handler {
    r := chi.NewRouter()            // + global middleware
    system.Routes(r, c.System)      // /healthz, /readyz
    r.Route("/api/v1", func(r chi.Router) {
        r.Mount("/platform", platformRouter(c)) // platform-admin auth context
        r.Mount("/t", tenantRouter(c))          // tenant user auth context
        r.Mount("/pos", posRouter(c))           // terminal + cashier auth context
        r.Mount("/hooks", webhookRouter(c))     // M-Pesa / eTIMS callbacks (verified, no session)
    })
    return r
}
```

Route guard example:

```go
// modules/inventory/routes.go
func Routes(r chi.Router, h *Handlers) {
    r.Route("/transfers", func(r chi.Router) {
        r.Use(mw.RequireModule("inventory"))
        r.With(mw.Can(PermTransferCreate)).Post("/", h.Transfer.Create)
        r.With(mw.Can(PermTransferApprove)).Post("/{id}/dispatch", h.Transfer.Dispatch)
        r.With(mw.Can(PermTransferReceive)).Post("/{id}/receive", h.Transfer.Receive)
    })
}
```

---

## 4. Modules that survive being switched off

The registry design is what lets clothing, hardware and electronics share one
codebase — and lets any tenant run with a partial feature set.

- **Definitions live in code** (`core/modules/catalogue.go`): code, `Depends`,
  `Core` flag, config JSON-schema, `Nav` entries and dashboard `Widgets`.
  The graph is validated at boot — unknown deps or cycles panic.
- **`modules` table** is only the platform-wide kill switch (synced at boot).
  **`tenant_modules`** holds the tenant's switch, `source` and JSON config.
- **Effective modules are computed, never stored:**
  `core ∪ {enabled ∧ platform-active ∧ in-plan}`, then repeatedly drop any module
  whose dependency is off. A plan downgrade therefore *hides* modules without
  deleting data or configuration.
- **Dependencies are explicit.** Enabling pulls the dependency closure in.
  Disabling a module others need fails with `module_has_dependents` unless
  `cascade` is set — dependents come down together, cleanly.
- **A disabled module returns `module_disabled` (403)**, a distinct error from
  `forbidden`, so the UI can render "module off" instead of a generic error.
- **The UI degrades instead of crashing.** Sidebar entries for disabled or
  unbuilt modules show as "Soon"; dashboard widgets render a placeholder card;
  feature code that needs another module asks its interface and gets a
  well-defined "unavailable" — never a nil-pointer or a broken page.
- **Cross-module effects go through the outbox**, not direct calls inside
  someone else's transaction. `sale.completed` is an event; whether the
  notifications module is enabled decides if a receipt SMS is sent, not whether
  the sale commits.
- **No sideways table access.** Module A may read module B only through B's
  public service interface. Any module may be removed from `registerall` and the
  rest still compiles and boots.

### Adding a feature module (checklist)

1. Add it to `core/modules/catalogue.go`: deps, config schema, `Nav` (with
   `Section`), `Widgets`.
2. Create `internal/modules/<name>/` with `permissions.go` (`authz.Define`) and
   the per-entity files above.
3. Import it in `internal/modules/registerall` — a test fails if a nav or widget
   permission is undefined.
4. Guard routes with `mw.Can(Perm…)` (which also enforces the module).
5. Web: add the route to the shell's route map, components under
   `lib/<module>/`, widgets in the dashboard registry.

---

## 5. Multi-tenancy & data rules

- Single MySQL schema; `tenant_id` on every tenant-owned table. Every unique and
  lookup index starts with `tenant_id`. Composite FKs
  (`FOREIGN KEY (tenant_id, product_id) REFERENCES products (tenant_id, id)`)
  make cross-tenant references impossible at the DB level.
- The repo layer only accepts a `TenantQuerier` that injects `tenant_id`.
- Tenant context comes from authenticated membership + explicit tenant switch —
  never a `?tenant_id=` parameter.
- IDs: `BIGINT UNSIGNED` PKs internally, `public_id` ULID (`CHAR(26)`) in APIs.
  Offline-created records also carry a client UUID → sync is idempotent.
- Money `DECIMAL(19,4)`, quantity `DECIMAL(20,6)`, rates `DECIMAL(9,6)`.
  `shopspring/decimal` via `pkg/money`. **Never float64 for money.**
- `DATETIME(3)` in UTC; `Africa/Nairobi` is the default *display* timezone, kept
  in tenant settings.
- JSON columns only for real configuration (module config, variant attributes,
  receipt templates) — never a substitute for relational tables.
- MySQL 8 with MariaDB-compatible SQL subset: plain `JSON`, CTEs, window
  functions; no functional/multi-valued JSON indexes.
- **Soft-delete only where appropriate.** Transactional records are immutable —
  reverse them, don't delete them.

### People & phones — normalised, everywhere

Applies to `users`, `customers`, supplier contacts, platform staff:

```
first_name    VARCHAR(100) NOT NULL
middle_name   VARCHAR(100) NULL
last_name     VARCHAR(100) NOT NULL
phone         VARCHAR(15)  -- stored as +2547XXXXXXXX / +2541XXXXXXXX
email         VARCHAR(190) NULL
```

- Display names are **computed** (`first middle last`, middle dropped when
  null) by `pkg/names` — never concatenated and stored again.
- `pkg/names` normalises Kenyan phone input (`0712…`, `712…`, `254712…`,
  `+254 712…`) to `+254XXXXXXXXX`; invalid numbers are rejected at validation,
  not at the provider.
- Customers may also carry `business_name` — kept separate from the person's
  names.

---

## 6. Kenyan market rules

Nothing below is hardcoded; these are the *defaults and sources of truth*.

| Concern | Rule |
|---|---|
| Currency | `KES` seeded as the default; currency code lives on the tenant + every money record |
| Timezone | `Africa/Nairobi` default in tenant settings; stored times always UTC |
| Phones | `+254` normalisation in `pkg/names`; `07…`/`01…` input accepted |
| Taxes | Tax categories + effective-dated rates in tables (standard-rated, zero-rated, exempt seeded). VAT-inclusive/exclusive pricing is a tenant setting. No `0.16` in code |
| KRA PIN | `tax_pin` on tenants, suppliers, customers — optional column, validated format |
| Counties | `counties` reference table seeded with the 47 counties; branches/customers reference it |
| M-Pesa | `mpesa` module: per-tenant Daraja credentials (encrypted, server-only), STK Push, C2B callbacks, reconciliation. Paybill/Till per branch via integration accounts |
| eTIMS | `etims` module is an integration boundary: tax invoices, submission queue, retries, KRA references. **Compliance is not claimed until the chosen KRA route is implemented and verified** |
| Notifications | `notifications` module behind a provider interface (SMS/e-mail/WhatsApp); provider creds per tenant. SMS sender IDs are config |
| Receipts | Tenant-configurable templates (`pkg/receiptfmt`): business name, branch, PIN, invoice no., tax breakdown, M-Pesa details, return policy, eTIMS fields when integrated |
| Language | UI strings are literal English now; keep them in components such that an i18n pass later doesn't require surgery |

---

## 7. Business profiles & industry extensions

Profiles (`clothing`, `hardware`, `electronics`) are **defaults, not cages**:
a profile seeds modules, units, categories and settings. Any tenant can enable
any module afterwards.

| | Clothing | Hardware | Electronics |
|---|---|---|---|
| Size/colour variants | default on | optional | optional |
| Units of measure + conversions | optional | essential | optional |
| Fractional quantities | optional | essential | optional |
| Serial/IMEI tracking | optional | optional | essential |
| Warranties | optional | optional | essential |
| Batch tracking | optional | useful | optional |

- **Tracking mode is per product**, not per business:
  `quantity | variant | serialized | batch | weighted | length | composite(later)`.
- Industry data lives in **extension tables** (`product_electronics_details`,
  `warranties`, `fashion_collections`, `product_unit_pricing`…) — never extra
  columns on `products` for one industry.
- The three industry packages (`modules/clothing`, `modules/hardware`,
  `modules/electronics`) are normal modules with deps on `catalog` +
  `inventory`. A hardware shop never loads an IMEI table join.

---

## 8. Module catalogue

| Module | Package | Depends on | Notes |
|---|---|---|---|
| `system` | `system` | — | healthz/readyz (core, always on) |
| `tenants` | `tenants` | — | tenant lifecycle (core) |
| `subscriptions` | `subscriptions` | `tenants` | plans & gating |
| `businesstypes` | `businesstypes` | `tenants` | profile templates |
| `onboarding` | `onboarding` | `businesstypes` | wizard → default branch, location, accounts |
| `auth` | `auth` | — | sessions, MFA, resets (core) |
| `users` | `users` | `auth` | first/middle/last normalised (core) |
| `roles` | `roles` | `users` | RBAC + branch scope (core) |
| `registry` | `registry` | — | module enablement, nav (core) |
| `branches` | `branches` | — | branches + branch groups/regions (core) |
| `locations` | `locations` | `branches` | shop floor, store, warehouse, damaged |
| `terminals` | `terminals` | `branches` | device identity, heartbeat, revocation |
| `settings` | `settings` | `tenants` | key/value + JSON-schema validation |
| `catalog` | `catalog` | `branches` | products, variants, categories, brands, barcodes, UoM |
| `pricing` | `pricing` | `catalog` | price lists, promos, discount rules |
| `inventory` | `inventory` | `catalog`, `locations` | ledger + balances, transfers, counts, batches |
| `serialized` *(fold into `inventory` if small)* | `inventory` | `catalog` | serial/IMEI per-unit table |
| `purchasing` | `purchasing` | `inventory`, `suppliers` | requisitions → PO → GRN |
| `suppliers` | `suppliers` | `catalog` | profiles, supplier products, payables |
| `sales` | `sales` | `inventory`, `pricing`, `customers` | orders, lifecycle, invoicing |
| `pos` | `pos` | `sales`, `payments`, `terminals` | checkout ops, shifts/cash sessions |
| `payments` | `payments` | — | methods, records, allocations, split tender |
| `customers` | `customers` | — | profiles, groups, credit limits |
| `returns` | `returns` | `sales`, `inventory`, `payments` | returns, exchanges, refunds |
| `finance` | `finance` | `payments`, `sales`, `purchasing` | accounts, expenses, receivables/payables, cash flow |
| `reports` | `reports` | `sales`, `inventory`, `finance` | cross-module read models only |
| `notifications` | `notifications` | — | outbox consumers → SMS/email/WhatsApp |
| `mpesa` | `mpesa` | `payments`, `notifications` | Daraja STK/C2B, reconciliation |
| `etims` | `etims` | `sales` | tax invoices, submission queue |
| `sync` | `sync` | — | device ops upload/download, conflicts |
| `audit` | `audit` | — | audit log (core) |
| `dashboard` | `dashboard` | `registry` | widget registry, KPI read models |
| `clothing` | `clothing` | `catalog`, `inventory` | collections, size/colour profiles |
| `hardware` | `hardware` | `catalog`, `inventory` | UoM pricing, specs |
| `electronics` | `electronics` | `inventory` | IMEI, warranties, service records |
| `approvals` | `approvals` | `roles` | generic multi-level approval engine + thresholds |
| `sso` | `sso` | `auth` | OIDC / SAML identity providers per tenant (Enterprise) |
| `integrations` | `integrations` | — | API keys (scoped), outbound webhooks, delivery log (Enterprise) |
| `accountingexport` | `accountingexport` | `finance` | QuickBooks / Sage / Xero export formats (Enterprise) |
| `privacy` | `privacy` | `customers` | Data Protection Act requests: export, erasure, consent, retention |
| — | `registerall` | all | import-all guard for permission sync |

`reports` and `dashboard` read across modules **through services**, so a
disabled upstream module simply yields an empty/placeholder widget.

---

## 9. Frontend conventions

- pnpm workspace. Shared code in `packages/` (`ui`, `api-client`, `types`,
  `utils`); apps consume them as source.
- Svelte 5 runes, TS strict, SvelteKit + `adapter-static` for `platform`/`web`,
  plain Vite+Svelte for `pos`. Import alias `#lib/*` (not `$lib`).
- **Group by module, not by file type.** Inside `apps/web/src`:

```
src/
├── lib/
│   ├── catalog/          # ProductForm.svelte, VariantsTable.svelte, rows.ts…
│   ├── inventory/        # TransferForm.svelte, BalanceTable.svelte…
│   ├── sales/            # SaleList.svelte, SaleDetail.svelte, ReturnModal.svelte
│   ├── purchasing/       # PoForm.svelte, GrnTable.svelte…
│   ├── finance/          # AccountCard.svelte, ExpenseForm.svelte…
│   ├── customers/  mpesa/  reports/  roles/  terminals/  settings/  …
│   ├── shell/            # layout, sidebar, routes map, user menu
│   ├── dashboard/        # widget registry + cards
│   ├── auth.svelte.ts    # session + effective permissions/modules
│   ├── branch.svelte.ts  # branch context + X-Branch-Id
│   └── api.ts
└── routes/
    └── (app)/            # one folder per module, mirroring lib/
        ├── catalog/  inventory/  sales/  purchasing/  finance/  …
        ├── dashboard/
        └── settings/
```

- State separation: server data (API client), ephemeral UI state (components),
  auth/tenant context, POS cart, offline state. **The server is authoritative**
  for stock, prices, payment status and permissions — the UI never caches
  business truth.
- Permission-aware nav: `/me` returns effective permissions + modules; unbuilt
  or disabled modules render "Soon".

---

## 10. POS — one UI, two runtimes

Checkout screens live in `frontend/packages/pos-ui` behind a `posRuntime`
interface. Feature code never asks "am I in an exe" — configuration over
conditionals applies here too:

| Runtime | Surface | Capabilities |
|---|---|---|
| `WailsRuntime` | `MauzoRetailPOS.exe` | bindings → localdb, ESC/POS, sync agent — **full offline** |
| `HttpRuntime` | back-office `/pos` module (and optionally a standalone build at `pos.<domain>`) | HTTPS API — **online-first**, never promises offline |

### POS as a navigation module (web)

- The back-office sidebar shows **POS** (section *Sales*) only while the `pos`
  module is enabled and the user holds `pos.use`; disabled → "Soon"/hidden like
  any module. Clicking it opens `/pos`, which renders the shared `pos-ui`
  checkout full-screen (sidebar collapsed, `Esc`-safe — exit needs an explicit
  "Close till" action).
- Users who hold **only** `pos.use` (pure cashiers) land on `/pos` after login
  and never see the back-office.
- The same nav entry offers **"Download POS for Windows"** (latest signed
  `MauzoRetailPOS.exe` installer from the update channel) to users holding
  `terminals.terminal.manage`.

Web POS rules:
- A browser session registers as a terminal with `device_type = browser` —
  its own cash sessions, heartbeat and revocation, like any other device.
- Browser printing goes through the browser print dialog or a networked receipt
  job via the backend — never pretend it's direct ESC/POS.
- Offline selling is exe-only. The browser module refuses checkout when the API
  is unreachable; it does not queue sales locally.

### The .exe (`pos/`)

- Wails v2 host + `frontend/apps/pos` UI + local SQLite
  (`modernc.org/sqlite`, pure Go, no CGO).
- Local tables: `local_products`, `local_variants`, `local_barcodes`,
  `local_customers`, `local_inventory_allocations`, `local_sales`,
  `local_sale_items`, `local_payments`, `local_cash_sessions`, `sync_queue`,
  `sync_checkpoints`, `sync_conflicts`, `local_receipts`, `local_settings`.
- **Offline stock policy: terminal allocation.** The server allocates sellable
  quantities to authorised terminals; the terminal decrements locally and can
  never sell beyond its allocation. Replenishment needs connectivity. Conflicts
  surface to a manager queue — never silently negative stock.
- Every offline op carries: public ID, tenant/branch/terminal/user/device IDs,
  local timestamp, sequence, idempotency key, sync status.
- Sync uploads business operations (not balance snapshots), idempotently.
  Server acknowledgements are required before queue entries are cleared, and
  the queue survives restarts.
- Printing: ESC/POS over USB / network :9100 / Windows spooler, 58mm & 80mm.
  Offline receipts print a **PROVISIONAL** banner; the fiscal receipt exists
  only after server confirmation.
- Device security: registered per tenant+branch, revocable, credentials in
  Windows Credential Manager, re-auth after configurable idle. **No API secrets
  in the .exe.**
- Distribution: signed MSI/NSIS installer (per-machine), Authenticode-signed
  binary, staged update channels (`stable`, `pilot`) with server-enforced
  minimum version; the terminal reports its version in every heartbeat.
- Pairing: an admin creates a terminal in the back-office → one-time pairing
  code (10 min TTL) → entered in the exe → device key pair generated locally,
  public key registered. Revocation invalidates the device key immediately.
- Local SQLite is encrypted at rest (key sealed with Windows DPAPI) and holds
  only the terminal's branch data.

---

## 11. API conventions

- Base `/api/v1`, JSON in/out, `snake_case`, ISO-8601 times, explicit currency
  and unit fields on money/quantity values.
- Error envelope:
  `{"error": {"code": "insufficient_stock", "message": "…", "details": {…}, "request_id": "…"}}` —
  distinct codes for `module_disabled`, `forbidden`, `branch_forbidden`.
- Lists: `?page=&per_page=&sort=&q=` → `{data, meta:{page,per_page,total}}`;
  cursor pagination on long transactional histories.
- `Idempotency-Key` header required on money/stock mutations; same key + same
  payload returns the original result, same key + different payload is rejected.
- `/hooks` callbacks verify provider request identifiers, dedupe by provider
  transaction ID, log with secrets redacted.

---

## 12. Authorization

Check order: authenticated → tenant active → account active → **module
enabled** → **permission** → **branch access** → approval/ownership rules.

- Permission format `module.resource.action`, declared per module in
  `permissions.go`, mirrored to the DB at boot. Unknown strings panic at boot.
- **Sensitive** permissions always audit; at the POS a lacking cashier needs a
  supervisor PIN.
- Branch scope: `X-Branch-Id` scopes a request; repos always filter
  tenant ∧ branch.
- Separation of duties for high-risk ops (stock adjustments, expense approval,
  refunds, supplier payments, credit-limit changes): tenant-configured
  thresholds; initiator ≠ approver where configured.
- Platform staff get **no implicit tenant data access** — support access is
  explicit, time-boxed, audited.

---

## 13. Transactions, events & workers

Always one DB transaction: sale completion (sale + items + movements + balances
+ payments + allocations + audit + outbox), goods receipt, refund, payment
allocation, cash-session close, transfer dispatch/receive, account transfer.

- External calls (Daraja, eTIMS, SMS, printers) **never** run inside the
  transaction — the outbox carries them.
- `worker` consumes outbox jobs with retry, backoff, dead-letter and idempotent
  handlers: notifications, M-Pesa status queries/reconciliation, eTIMS queue,
  low-stock checks, warranty reminders, report generation, sync maintenance.
- Concurrency: `SELECT … FOR UPDATE` on balance/serial rows, consistent lock
  order, deadlock retry, unique constraints as the last line of defence.

---

## 14. Tech choices

| Concern | Choice |
|---|---|
| Router | `go-chi/chi/v5` |
| DB access | `database/sql` + `jmoiron/sqlx`, hand-written SQL in `*_repo.go` |
| Driver | `go-sql-driver/mysql` (`parseTime=true`) |
| Migrations | `pressly/goose/v3` (SQL files, embedded) |
| Validation | `go-playground/validator/v10` |
| Decimal | `shopspring/decimal` |
| Hashing | `golang.org/x/crypto/argon2` (passwords **and** supervisor PINs) |
| Logging | `log/slog` JSON to stdout |
| Sessions | Opaque hashed tokens in DB |
| Realtime | SSE (M-Pesa feed, sync status, notifications) |
| Desktop | Wails v2, `modernc.org/sqlite` |
| Tests | `testing` + `testify`; integration tests against a real MySQL test DB |
| Frontend | pnpm, Vite, Svelte 5 runes, TS strict, SvelteKit `adapter-static` |

---

## 15. Getting started (local development)

Prereqs: Go ≥ 1.24, Node ≥ 20 + pnpm, MySQL 8 (or MariaDB ≥ 10.11), Wails CLI
for the terminal.

```powershell
# database
CREATE DATABASE mauzo_retail CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE DATABASE mauzo_retail_test CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

# backend
cd backend
copy .env.example .env        # edit DB credentials
go run ./cmd/migrate up
go run ./cmd/migrate seed     # profiles, modules, permissions, units, counties, tax
go run ./cmd/api              # http://localhost:8080
go run ./cmd/worker           # separate terminal

# frontend
cd frontend
pnpm install
pnpm --filter web dev         # http://localhost:5173
pnpm --filter platform dev    # http://localhost:5174

# pos terminal
cd pos
wails dev                     # uses frontend/apps/pos
wails build                   # → build/bin/MauzoRetailPOS.exe
```

---

## 16. Testing strategy

Unit tests for `pkg/*` (money, taxcalc, unitconv, names, barcode, receiptfmt)
and module services. Integration tests against a real MySQL test DB for every
transactional flow. E2E for: onboarding → product → receipt → sale → M-Pesa →
return → session close → offline sale → sync → device revoke.

| Scenario | Expected |
|---|---|
| Two cashiers sell the last unit | only the allocated terminal succeeds |
| Duplicate sale-completion request | one sale |
| Duplicate M-Pesa callback | one payment |
| Request with another tenant/branch ID | denied |
| Module disabled mid-session | `module_disabled`, other screens unaffected |
| PO created vs goods received | stock only moves on receipt |
| Credit sale → payment | receivable up, then down |
| Terminal offline → restart → sync | queued ops upload once, conflicts queued |
| Device revoked | further sync/auth rejected |

---

## 17. Architecture decisions (closed)

All previously open decisions are decided. Each is a tenant setting/workflow
rule where noted, with the default fixed below.

| # | Decision | Default | ADR |
|---|---|---|---|
| 1 | Architecture | Modular monolith (Go) + MySQL 8, separate worker, separate POS module | [0001](adr/0001-modular-monolith.md) |
| 2 | POS delivery | One UI, two surfaces: back-office nav `/pos` + `MauzoRetailPOS.exe` | [0002](adr/0002-pos-nav-and-exe.md) |
| 3 | Inventory costing | **Weighted-average cost**, per product/variant per branch; FIFO not offered in v1 | [0003](adr/0003-inventory-costing-wac.md) |
| 4 | Credit sales | **Off per customer until a limit is assigned**; assigning/raising limits needs `customers.credit.approve` | [0004](adr/0004-credit-sales.md) |
| 5 | Offline selling scope | **All active products, within terminal allocation**; tenant may restrict to a product set | [0005](adr/0005-offline-allocation.md) |
| 6 | Branch pricing | **Tenant-wide price lists + optional branch overrides** | [0006](adr/0006-branch-pricing.md) |
| 7 | eTIMS route | **OSCU (system-to-system) per branch from the server**, behind an `etims.Adapter`; offline sales fiscalised on sync | [0007](adr/0007-etims-route.md) |
| 8 | Enterprise identity | Local auth + MFA for all; OIDC/SAML SSO for Enterprise; SCIM later | [0008](adr/0008-enterprise-identity.md) |
| 9 | Data protection & hosting | Kenya DPA 2019 processor model; multi-tenant SaaS default, dedicated DB for Enterprise | [0009](adr/0009-data-protection-hosting.md) |

New significant decisions get the next ADR number before the feature is built.

## 18. Enterprise engineering requirements

These apply to every module; a feature is not done until it meets them.

| Area | Requirement |
|---|---|
| Organisation | `branch_groups` (regions) above branches; role assignments may scope to a branch **or** a group; reports roll up branch → group → tenant |
| Approvals | High-risk actions go through the `approvals` module (request → approve/reject → execute), tenant-configured thresholds and levels, initiator ≠ approver, full audit |
| Audit | Every mutation on money, stock, permissions, settings, integrations and devices writes `audit_logs` (actor, tenant, branch, terminal, IP, request ID, before/after JSON). Exportable; retention per plan; never editable |
| Identity | Enforce-MFA tenant policy; session lifetime + idle timeout settings; IP allow-list (Enterprise); SSO via OIDC/SAML maps IdP groups → roles; local break-glass owner account always kept |
| API & webhooks | Scoped API keys (hashed, prefix-visible, expiring), per-key rate limits; webhooks signed with HMAC-SHA256, retried with backoff, delivery log; OpenAPI spec per module in `docs/api/` |
| Data protection | Customer PII fields classified; data-subject export/erasure (anonymise person fields, keep financial records); consent flags for marketing SMS; secrets encrypted with per-tenant data keys (envelope encryption) |
| Availability | Stateless API behind a load balancer (≥ 2 instances), MySQL primary + replica, read models may use the replica; backups every 15 min (binlog) + daily full; restore drill each quarter |
| Performance | POS lookup p95 < 150 ms, sale completion p95 < 500 ms, back-office list p95 < 800 ms at 100k SKUs / 200 terminals per tenant — load-tested before each release |
| Observability | slog JSON + request ID, Prometheus metrics, OpenTelemetry traces, error tracking, terminal fleet dashboard (version, last heartbeat, queue depth) |
| Release | Semantic versioning; API backwards-compatible within `/v1`; POS minimum version enforced server-side; DB migrations expand → migrate → contract |
| Security | OWASP ASVS L2; tenant/branch isolation tests in CI; dependency scanning; annual third-party penetration test |

## 19. Contributing workflow

1. Pick the next unchecked item in [progress.md](../progress.md), mark it 🟡.
2. Build it end to end: migration → model/repo → service (+tests) →
   handler/routes → permissions → UI → docs.
3. Mark ✅ only when every applicable column is done. **A screen without a
   working backend is not done.**
4. Record significant decisions as an ADR in `docs/adr/`.
