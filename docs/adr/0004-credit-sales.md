# 0004 — Credit sales require an approved customer limit

**Status:** Accepted · 2026-11-28

## Context
Credit trading is common (hardware contractors, institutions) and a major
source of loss when uncontrolled.

## Decision
- The `credit` payment method is seeded, but **a customer can buy on credit
  only after a credit limit > 0 is assigned**.
- Assigning or raising a limit requires `customers.credit.approve`; the
  requester cannot approve their own change when separation of duties is on.
- At checkout, `sales.credit.create` is required; exceeding the available
  limit needs a supervisor override (`sales.credit.override`, audited).
- Overdue accounts (configurable days) are blocked from new credit by default.

## Consequences
- No silent credit exposure; receivables always trace to sales and payments.
