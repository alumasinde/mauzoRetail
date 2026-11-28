# Mauzo Retail

Enterprise, multi-tenant retail management platform for **Kenyan clothing,
hardware and electronics businesses** — from a single shop to a multi-branch
chain. Back-office operations (catalogue, inventory, purchasing, finance,
reports) plus point of sale, with M-Pesa, KRA eTIMS and offline selling built in.

## Applications

| App | Delivered as | For |
|---|---|---|
| Platform Admin | Web | Mauzo operators |
| Business Back-office | Web | Owners, managers, accountants, storekeepers, auditors |
| **POS — nav module** | Back-office sidebar → **POS** (`/pos`), online | Cashiers, supervisors |
| **POS — desktop** | **`MauzoRetailPOS.exe`** for Windows, full offline | Cashiers, supervisors |
| API + workers | Go services | Everything above |

Both POS surfaces share one UI and the same Go business rules.

## Stack

Go (chi, MySQL 8) · Svelte 5 + TypeScript (SvelteKit SPA) · Wails v2 + SQLite for the exe.

## Documentation

- [docs/product.md](docs/product.md) — target market, editions, enterprise capabilities, scope
- [docs/guide.md](docs/guide.md) — engineering guide and conventions
- [docs/permissions.md](docs/permissions.md) — permission catalogue and default roles
- [docs/adr/](docs/adr/) — architecture decisions
- [progress.md](progress.md) — delivery tracker

## Getting started

See [guide §15](docs/guide.md#15-getting-started-local-development).
