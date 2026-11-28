# 0006 — Tenant-wide prices with branch overrides

**Status:** Accepted · 2026-11-28

## Decision
- One tenant-wide default price list; optional **branch overrides** and
  **customer-group price lists** (trade, contractor, wholesale).
- Resolution order (`pkg/pricecalc`): active promotion → customer-group list →
  branch override → tenant default. Quantity breaks apply within the winning
  list.
- Price changes are effective-dated and versioned, so exe terminals download
  deltas and sale lines snapshot the applied price.

## Consequences
- Chains keep central control; branches price locally only where allowed
  (`pricing.branch_override.manage`).
