# Mauzo Retail

Enterprise, multi-tenant retail business-management platform for the Kenyan
market: clothing & fashion, hardware & building materials, electronics & phones
— from a single shop to a multi-branch chain.

One codebase, three applications, one backend:

| App | Path | Users | Tech |
|---|---|---|---|
| **Platform Admin** | `frontend/apps/platform` | SaaS operators | Svelte 5 + TS (SvelteKit, static SPA) |
| **Business Back-office** | `frontend/apps/web` | Tenant owners, managers, accountants, storekeepers, auditors | Svelte 5 + TS (SvelteKit, static SPA) |
| **POS — nav module** | `frontend/apps/web` route `/pos` | Cashiers, supervisors | Shared `pos-ui`, `HttpRuntime`, online-first |
| **POS — desktop** | `pos/` + `frontend/apps/pos` → `MauzoRetailPOS.exe` | Cashiers, supervisors | Shared `pos-ui`, Wails v2, local SQLite, full offline |
| **API + workers** | `backend/` | All of the above | Go, chi, MySQL 8, REST/JSON, SSE |

## Docs

- [docs/product.md](docs/product.md) — target market, editions, enterprise scope
- [docs/guide.md](docs/guide.md) — engineering rules, architecture, conventions
- [docs/permissions.md](docs/permissions.md) — permission catalogue + role matrix
- [docs/adr/](docs/adr/) — architecture decision records (all decisions closed)
- [progress.md](progress.md) — ⬜🟡✅ phase / feature tick-list

## Release build

`deploy/build.ps1` produces one self-contained `MauzoRetail` binary: it builds
the back-office SPA, stages it into `backend/internal/webui/static`, and
compiles it in via `go:embed`. The binary serves `/api/*` **and** the web UI on
one port — deploy to a VPS as a single file (+ env vars; see
`deploy/mauzoretail.service` for systemd). `-Target linux` cross-compiles from
Windows; `-SkipWeb` rebuilds Go only.

Running right now
Back-office (web)	http://localhost:5173	The tenant UI — wizard, branches, settings, staff, POS
Platform admin	http://localhost:5174	Mauzo ops console — tenants, plans, profiles, support access
API	http://localhost:8080	/readyz is green
Demo logins
Platform admin (http://localhost:5174/login)

Email:    admin@mauzoretail.local
Password: ChangeMe123!
Tenant owner — "Demo Shop" (http://localhost:5173/login)

Company code: demo
Email:        owner@demo.local
Password:     ChangeMe123!
Note: the demo tenant was already onboarded in testing, so logging in lands on the dashboard. To see the wizard live, create a fresh tenant in the platform app (Tenants → create), then log in to it on the web app — you'll be routed straight into /onboarding.

Boot commands (for next time)
# 1. API  (from repo root)
cd backend
go run ./cmd/migrate up        # schema
go run ./cmd/migrate seed      # dev data (admin + demo tenant + counties/plans/profiles)
go run ./cmd/api               # serves :8080

cd C:\projects\mauzoRetail\backend
.\bin\MauzoRetail.exe
 
 http://localhost:8080 
 
# 2. UIs  (separate terminals)
cd frontend
pnpm dev:web        # back office → :5173
pnpm dev:platform   # platform   → :5174
pnpm dev:pos        # POS-only   → :5175 (online-first till UI)
If :8080 seems dead or stale, a previous api.exe is probably holding it: tasklist | grep api.exe then taskkill //PID <pid> //F, and restart.