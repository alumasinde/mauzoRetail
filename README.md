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
