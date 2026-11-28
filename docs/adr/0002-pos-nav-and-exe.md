# 0002 — POS as a back-office nav module and a Windows .exe

**Status:** Accepted · 2026-11-28

## Context
Kenyan retailers range from managers selling on a laptop with good internet
to high-volume tills in branches with frequent power and internet outages. A
browser-only POS fails the second group; an exe-only POS adds friction for
the first.

## Decision
- The POS is one module (`pos`) with **two surfaces and one UI**
  (`frontend/packages/pos-ui`):
  1. **Nav module** — sidebar entry **POS** in the back-office → `/pos`,
     `HttpRuntime`, online-first, registers as `device_type = browser`.
  2. **Desktop** — `MauzoRetailPOS.exe` (Wails v2), `WailsRuntime`, local
     SQLite, full offline, direct ESC/POS printing, cash drawer.
- Both call the same server endpoints under `/api/v1/pos` and the same Go
  rules (`backend/pkg/*` runs in-process on the exe).
- The nav entry appears only when the `pos` module is enabled and the user has
  `pos.use`; cashier-only users land directly on `/pos`.
- Offline selling is exe-only; the browser surface refuses checkout offline.

## Consequences
- One set of checkout screens to build, test and train on.
- Feature code never branches on surface; capabilities come from `posRuntime`.
- The exe needs code signing, an installer, an update channel and fleet
  management (guide §10).
