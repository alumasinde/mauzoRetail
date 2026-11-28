# Mauzo Retail — Permissions & Default Roles

**Status:** Final (v1.0, 2026-11-28) · Rules: [guide.md §12](guide.md#12-authorization)

Format `module.resource.action`. Each module declares its permissions in
`permissions.go` (`authz.Define`); they are synced to the DB at boot and an
unknown string panics. **S** = sensitive: always audited; at the POS a user
without it needs a supervisor PIN. **A** = may route through `approvals`
when the tenant sets a threshold.

## 1. Permission catalogue (tenant)

| Module | Permission | Flags | Grants |
|---|---|---|---|
| dashboard | `dashboard.owner.view` | | Owner/finance KPIs |
| dashboard | `dashboard.branch.view` | | Branch KPIs |
| settings | `settings.tenant.manage` | S | Business settings, taxes, receipts |
| registry | `registry.module.manage` | S | Enable/disable modules |
| branches | `branches.branch.manage` | S | Branches, branch groups |
| locations | `locations.location.manage` | | Inventory locations |
| users | `users.user.view` / `users.user.manage` | S | Staff accounts, invitations |
| roles | `roles.role.manage` | S | Roles and assignments (no escalation) |
| terminals | `terminals.terminal.view` / `terminals.terminal.manage` | S | Register, pair, revoke devices; download POS installer |
| catalog | `catalog.product.view` / `catalog.product.manage` | | Products, variants, barcodes, categories, brands, UoM |
| catalog | `catalog.import.run` | | Bulk import/export |
| pricing | `pricing.price.manage` | S | Price lists, promotions |
| pricing | `pricing.branch_override.manage` | | Branch price overrides |
| inventory | `inventory.stock.view` | | Balances, movements |
| inventory | `inventory.adjust.create` | S A | Stock adjustments |
| inventory | `inventory.adjust.approve` | S | Approve adjustments |
| inventory | `inventory.transfer.create` / `.dispatch` / `.receive` | A | Transfers |
| inventory | `inventory.count.manage` / `inventory.count.post` | S | Stock counts, variance posting |
| inventory | `inventory.allocation.manage` | | Terminal stock allocations |
| suppliers | `suppliers.supplier.manage` | | Supplier records |
| purchasing | `purchasing.po.create` / `purchasing.po.approve` | A | Purchase orders |
| purchasing | `purchasing.grn.create` | | Goods receipts |
| purchasing | `purchasing.invoice.manage` | | Supplier invoices |
| purchasing | `purchasing.payment.create` | S A | Supplier payments |
| pos | `pos.use` | | Open POS (nav `/pos` and exe) |
| pos | `pos.session.open` / `pos.session.close` | | Cash sessions |
| pos | `pos.session.review` | S | Review variances, force-close |
| pos | `pos.drawer.open_no_sale` | S | Open drawer without sale |
| sales | `sales.sale.view` | | Sales history |
| sales | `sales.discount.apply` | S A | Discounts above cashier limit |
| sales | `sales.price.override` | S | Change price at till |
| sales | `sales.void.create` | S | Void a line or uncompleted sale |
| sales | `sales.credit.create` / `sales.credit.override` | S | Credit sale / exceed limit |
| sales | `sales.quote.manage` | | Quotations, sales orders |
| returns | `returns.return.create` | S A | Returns and exchanges |
| returns | `returns.refund.approve` | S | Approve refunds |
| customers | `customers.customer.view` / `.manage` | | Customer records |
| customers | `customers.credit.approve` | S | Assign/raise credit limits |
| finance | `finance.account.view` / `.manage` | S | Financial accounts |
| finance | `finance.expense.create` / `finance.expense.approve` | S A | Expenses |
| finance | `finance.transfer.create` | S A | Account transfers, deposits |
| reports | `reports.sales.view` / `.inventory.view` / `.purchasing.view` / `.finance.view` | | Reports |
| reports | `reports.export.run` | | Exports |
| mpesa | `mpesa.config.manage` | S | Daraja credentials, tills, paybills |
| mpesa | `mpesa.reconcile.manage` | S | Manual reconciliation |
| etims | `etims.config.manage` / `etims.queue.manage` | S | eTIMS setup, resubmission |
| sync | `sync.conflict.resolve` | S | Offline conflict queue |
| audit | `audit.log.view` / `audit.log.export` | S | Audit trail |
| approvals | `approvals.policy.manage` | S | Thresholds, levels |
| sso | `sso.provider.manage` | S | Identity providers (Enterprise) |
| integrations | `integrations.apikey.manage` / `integrations.webhook.manage` | S | API keys, webhooks (Enterprise) |
| accountingexport | `accountingexport.export.run` | | Accounting export (Enterprise) |
| privacy | `privacy.request.manage` | S | Data-subject export/erasure |
| electronics | `electronics.warranty.manage` / `electronics.service.manage` | | Warranties, service records |

## 2. Default tenant roles

Role templates are seeded per tenant and fully editable. ● = granted,
◐ = own branch / branch group only, — = not granted.

| Area | Owner | Admin | Branch Manager | Supervisor | Cashier | Storekeeper | Purchasing Officer | Accountant | Auditor |
|---|---|---|---|---|---|---|---|---|---|
| Settings, modules, roles, SSO, API keys | ● | ● | — | — | — | — | — | — | — |
| Branches, terminals | ● | ● | ◐ terminals | — | — | — | — | — | view |
| Staff | ● | ● | ◐ | — | — | — | — | — | view |
| Catalogue | ● | ● | ◐ view | view | view | view | view | view | view |
| Pricing | ● | ● | ◐ overrides | — | — | — | — | — | view |
| Inventory view | ● | ● | ◐ | ◐ | ◐ | ◐ | ◐ | ● | view |
| Adjust / count (create) | ● | ● | ◐ | — | — | ◐ | — | — | — |
| Adjust / count (approve, post) | ● | ● | ◐ | — | — | — | — | — | — |
| Transfers | ● | ● | ◐ | — | — | ◐ | — | — | view |
| Purchasing (PO create) | ● | ● | ◐ | — | — | — | ● | — | view |
| Purchasing (PO approve, supplier pay) | ● | ● | — | — | — | — | — | ● pay | view |
| Goods receipts | ● | ● | ◐ | — | — | ◐ | ● | — | view |
| POS use + sessions | ● | ● | ◐ | ◐ | ◐ | — | — | — | — |
| Discounts / price override / voids | ● | ● | ◐ | ◐ | — | — | — | — | — |
| Session review | ● | ● | ◐ | ◐ | — | — | — | ● | view |
| Returns (create) | ● | ● | ◐ | ◐ | — | — | — | — | — |
| Refund approve | ● | ● | ◐ | — | — | — | — | — | — |
| Customers | ● | ● | ◐ | ◐ | ◐ create | — | — | ● | view |
| Credit limits | ● | — | — | — | — | — | — | ● | — |
| Finance accounts, expenses approve | ● | — | — | — | — | — | — | ● | view |
| Expenses create | ● | ● | ◐ | — | — | — | — | ● | — |
| Reports | ● | ● | ◐ | ◐ sales | — | ◐ inventory | ◐ purchasing | ● | ● |
| M-Pesa / eTIMS config | ● | ● | — | — | — | — | — | — | — |
| M-Pesa reconcile, eTIMS queue | ● | ● | ◐ | — | — | — | — | ● | view |
| Sync conflicts | ● | ● | ◐ | — | — | — | — | — | — |
| Audit log | ● | ● | — | — | — | — | — | — | ● |

Notes:

- **Owner** is the only role that cannot be removed from the last owner; it is
  the SSO break-glass account (ADR 0008).
- **Cashier** holds `pos.use` only (plus sessions and customer create): after
  login they land on `/pos` and never see the back-office.
- **Auditor** is read-only across the tenant, including audit export.
- Separation of duties: when enabled, the same user can never both create and
  approve the same adjustment, PO, expense, refund, supplier payment or credit
  limit change.

## 3. Platform roles (Platform Admin app)

| Permission | Super Admin | Support | Billing |
|---|---|---|---|
| `platform.tenant.manage` (create, suspend) | ● | view | view |
| `platform.plan.manage`, `platform.subscription.manage` | ● | — | ● |
| `platform.module.killswitch` | ● | — | — |
| `platform.support_access.request` (time-boxed, audited, tenant-visible) | ● | ● | — |
| `platform.terminal.view` (fleet health) | ● | ● | — |
| `platform.audit.view` | ● | ● | — |
| `platform.staff.manage` | ● | — | — |

Platform staff have **no implicit tenant data access**.
