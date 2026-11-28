# 0003 — Weighted-average inventory costing

**Status:** Accepted · 2026-11-28

## Context
Target customers need reliable gross profit and stock valuation. FIFO cost
layers add complexity to every movement, return and transfer, and offline
terminals cannot maintain layers locally.

## Decision
- **Moving weighted-average cost (WAC)** per product/variant **per branch**,
  recalculated on every goods receipt and inbound transfer.
- Serialised items (electronics) carry their **actual unit cost** per serial;
  WAC is the fallback where no unit cost exists.
- Every sale line snapshots the unit cost at completion; COGS uses snapshots.
- FIFO is not offered in v1; the ledger stores enough data to add it later.

## Consequences
- Simple, explainable valuation; transfers move cost with stock.
- Back-dated receipts do not re-cost past sales (snapshots are immutable).
