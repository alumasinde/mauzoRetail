# 0005 — Offline selling within terminal stock allocation

**Status:** Accepted · 2026-11-28

## Context
The exe must sell during outages without overselling shared branch stock.

## Decision
- The server allocates sellable quantity per product/variant to each exe
  terminal (manual, rule-based or even split); allocations are reservations in
  the stock ledger.
- **All active products** are sellable offline within allocation by default;
  a tenant may restrict offline selling to a product set.
- Serialised items are allocated by specific serial/IMEI.
- Offline, the terminal cannot sell beyond its allocation; replenishment and
  reallocation need connectivity. Unused allocation is released on sync when
  the manager reallocates.
- Any conflict on upload (price change, revoked allocation) goes to a manager
  review queue — never silently negative stock.

## Consequences
- Oversell is impossible by construction; allocation management becomes a
  back-office screen and report.
