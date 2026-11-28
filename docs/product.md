# Mauzo Retail — Product Specification

**Status:** Final (v1.0, 2026-11-28) · **Owner:** Product · **Engineering detail:** [guide.md](guide.md) · **Plan:** [progress.md](../progress.md)

Mauzo Retail is an **enterprise, multi-tenant retail management platform** for
Kenyan clothing, hardware and electronics businesses — from a single shop to a
multi-branch chain. It joins back-office operations (catalogue, inventory,
purchasing, finance, reporting) with point of sale. The POS is delivered on
**two surfaces with one UI**: a **POS entry in the back-office navigation**
(browser, online) and a **Windows desktop application, `MauzoRetailPOS.exe`**
(fully offline-capable).

---

## 1. Target market

### 1.1 Geography

| Phase | Market | Notes |
|---|---|---|
| Launch | **Kenya** | Nairobi (CBD, Westlands, Eastleigh, Industrial Area, Gikomba, Luthuli Ave.), Mombasa, Kisumu, Nakuru, Eldoret, Thika and county towns |
| Expansion (post-v1) | Uganda, Tanzania, Rwanda | Enabled by "nothing Kenyan is hardcoded": currency, tax, mobile money, counties/regions and fiscal integration are data + adapters |

### 1.2 Verticals

| Vertical | Typical business | What they need most |
|---|---|---|
| **Clothing & fashion** | Boutiques, school-uniform suppliers, shoe shops, mitumba (second-hand) wholesalers and retailers, fashion chains in malls | Size × colour variants, fast barcode checkout, collections/seasons, exchanges, bale management (later) |
| **Hardware & building materials** | Hardware shops, building-materials yards, plumbing/electrical suppliers, paint centres | Units of measure (piece/box/bag/metre/kg), fractional quantities, trade/contractor pricing, credit accounts, delivery notes, high SKU counts |
| **Electronics & phones** | Phone and accessory shops, appliance dealers, computer shops, electronics chains | Serial/IMEI tracking, warranties, service/repair records, high-value stock control, theft prevention |

### 1.3 Customer segments

| Segment | Size | Profile | Plan |
|---|---|---|---|
| **Small retailer** | 1 branch, 1–3 tills, ≤ 10 staff | Owner-operated, M-Pesa-heavy, unreliable connectivity, moving off exercise books / Excel | Starter |
| **Growing business** | 2–10 branches, ≤ 50 staff | Owner + managers, stock moving between branches, credit customers, needs eTIMS and branch-level control | Business |
| **Enterprise / chain** | 10+ branches, warehouses, 50+ staff | Regional managers, accountants and auditors, separation of duties, SSO, integrations with ERP/accounting, SLA | Enterprise |

### 1.4 Market realities the product is designed around

- **M-Pesa is the primary payment rail.** STK Push and Till/Paybill (C2B)
  payments are first-class, reconciled automatically, and kept separate from
  physical cash in every session and report.
- **Connectivity is unreliable.** Power and internet outages are normal; the
  `.exe` keeps selling offline and syncs safely. The browser POS is for
  locations with stable internet.
- **KRA compliance is mandatory.** VAT (standard, zero-rated, exempt), KRA PINs
  and eTIMS electronic tax invoices are built in as an integration boundary.
- **Credit trading is common**, especially in hardware (contractors, fundis,
  institutions) — controlled credit limits, statements and collections.
- **Low-cost Windows hardware.** POS runs on modest Windows 10/11 PCs with
  58/80 mm thermal printers, USB barcode scanners and cash drawers.
- **Staff turnover and shrinkage.** PIN-based cashier login, supervisor
  overrides, blind cash counts, audit trails and stock-variance reports.
- **Phone numbers are identity.** Every person record stores a normalised
  `+254…` phone; receipts and notifications go by SMS/WhatsApp.

---

## 2. Applications

| Application | Delivered as | Users | Purpose |
|---|---|---|---|
| **Platform Admin** | Web (SPA) | Mauzo operators: super admin, support, billing | Tenants, plans, subscriptions, module kill-switches, support access, platform health |
| **Business Back-office** | Web (SPA) | Owners, admins, branch managers, accountants, storekeepers, purchasing, auditors | Everything to run the business; includes the **POS nav module** |
| **POS — web module** | Back-office navigation entry **"POS"** → `/pos` (full-screen) | Cashiers, supervisors | Online selling from any browser; registers as a `browser` terminal |
| **POS — desktop** | **`MauzoRetailPOS.exe`** (Windows 10/11, signed installer, auto-update) | Cashiers, supervisors | Offline-first selling, direct ESC/POS printing, cash drawer, scanner, local SQLite, sync |
| **API + workers** | Go services (containers) | All of the above | Single source of truth, background jobs, integrations |

### 2.1 POS: one UI, two surfaces

| | POS nav (web) | POS desktop (.exe) |
|---|---|---|
| Access | Back-office sidebar → **POS** (shown when the `pos` module is on and the user holds `pos.use`) | Desktop shortcut; terminal registered to tenant + branch |
| Connectivity | Online-first; checkout blocked when API unreachable | **Full offline** with terminal stock allocation |
| Login | Back-office session (+ cashier PIN for till lock) | Cashier PIN; supervisor PIN for overrides |
| Printing | Browser print dialog or network receipt job | Direct ESC/POS (USB, network :9100, Windows spooler), 58/80 mm, cash drawer kick |
| Hardware | Keyboard-wedge scanners | Scanners, printers, drawers, customer display (later) |
| Receipts | Fiscal receipt after server confirmation | Offline receipts marked **PROVISIONAL** until synced |
| Typical use | Managers selling on a laptop, small stable-internet shops, pop-ups, back-office counters | Every high-volume till, branches with unreliable internet |

Both surfaces run the same checkout screens (`frontend/packages/pos-ui`) and
the same Go business rules; only the runtime adapter differs.

---

## 3. Editions

Plans gate **modules and limits**, never code paths (see guide §4). A downgrade
hides modules without deleting data.

| Capability | Starter | Business | Enterprise |
|---|---|---|---|
| Branches | 1 | up to 10 | Unlimited + branch groups/regions |
| POS terminals (exe + browser) | 3 | 30 | Unlimited |
| Users | 10 | 75 | Unlimited |
| Catalogue, inventory, POS, customers, returns, M-Pesa | ✅ | ✅ | ✅ |
| Purchasing, suppliers, transfers, stock counts | Basic | ✅ | ✅ |
| Finance (accounts, expenses, receivables/payables) | Basic | ✅ | ✅ |
| Industry packs (clothing / hardware / electronics) | 1 | All | All |
| eTIMS integration | ✅ | ✅ | ✅ |
| Approval workflows & separation of duties | — | ✅ | ✅ (multi-level) |
| Advanced reports, scheduled exports | — | ✅ | ✅ |
| Public API keys, webhooks, accounting export | — | — | ✅ |
| SSO (OIDC/SAML), enforced MFA, IP allow-list | — | MFA | ✅ |
| Audit-log export, extended retention | 1 year | 3 years | 7 years (configurable) |
| Support | Email | Email + phone, business hours | Dedicated account manager, 24/7 P1, **99.9 % API SLA** |

Exact limits and KES pricing are commercial settings in the `subscriptions`
module, not code.

---

## 4. Enterprise capabilities

| Area | Capability |
|---|---|
| **Organisation** | Tenant → branch groups (regions) → branches → locations (shop floor, back store, warehouse, damaged, quarantine). Users scoped to branches or groups |
| **Identity & access** | RBAC with role templates, branch scope, no-escalation rule, supervisor PIN, enforced MFA, SSO via OIDC/SAML (Enterprise), session and idle policies, IP allow-lists |
| **Controls** | Approval workflows with thresholds (adjustments, discounts, refunds, expenses, supplier payments, credit limits); initiator ≠ approver; voids/returns never edit history |
| **Audit** | Append-only audit log for every sensitive action (who, what, when, where, before/after); export; platform support access explicit, time-boxed and audited |
| **Data protection** | Kenya **Data Protection Act, 2019** compliant: tenant = data controller, Mauzo = data processor; DPA template, consent and retention settings, data-subject export/erasure for customer records (financial records retained per law), encryption in transit and at rest, secrets encrypted per tenant |
| **Availability** | 99.9 % API target; RPO ≤ 15 min, RTO ≤ 4 h; automated backups with tested restores; offline `.exe` keeps tills selling during outages |
| **Performance** | POS product lookup p95 < 150 ms, sale completion p95 < 500 ms, 100k+ SKUs per tenant, 200+ concurrent terminals per tenant |
| **Integration** | Versioned REST API (`/api/v1`), API keys with scopes, outbound webhooks (`sale.completed`, `stock.low`, …), CSV/XLSX import/export, accounting export (QuickBooks, Sage, Xero formats) |
| **Deployment** | Multi-tenant SaaS (default). Dedicated database or private deployment available for Enterprise; containerised, Docker-ready |
| **Device fleet** | Terminal registration, heartbeat, remote revocation, version reporting, staged auto-update channel, signed installer |

---

## 5. Functional scope (v1)

| Module group | Scope |
|---|---|
| Onboarding | Wizard: business info, profile (clothing/hardware/electronics), branches, taxes, payment methods, terminals, first admin |
| Catalogue | Categories, brands, products, variants, multiple barcodes, units of measure + conversions, tax categories, images, import/export, label printing |
| Inventory | Append-only movement ledger, balances, transfers, stock counts, adjustments with approval, batches/expiry, serials/IMEI, reorder alerts, WAC valuation |
| Purchasing | Suppliers, requisitions, POs, goods receipts (stock moves on receipt only), supplier invoices, payments, returns |
| Sales & POS | Scanner-first checkout, held sales, discounts with approval, split tender, credit sales, cash sessions with blind count, receipts, quotations |
| Customers | Profiles, groups and price tiers, credit accounts, statements, collections |
| Returns | Against original sale, condition classes, serial matching, refunds or store credit, exchanges |
| Finance | Accounts (cash, bank, M-Pesa, petty cash), expenses, transfers, receivables/payables, cash flow, gross profit |
| Industry packs | Clothing (collections, size/colour matrix), Hardware (UoM pricing, specs, fractional sales), Electronics (IMEI, warranties, service records) |
| Reports | Owner/manager/cashier dashboards, sales, inventory, purchasing, finance; scheduled and async exports |
| Integrations | M-Pesa Daraja (STK, C2B, reconciliation), KRA eTIMS, SMS/e-mail/WhatsApp notifications |

**Out of scope for v1:** e-commerce storefront, loyalty programme, payroll,
full double-entry general ledger (accounting export covers it), bale/mitumba
grading, customer-facing display, Android POS.

---

## 6. Non-functional requirements

| Requirement | Target |
|---|---|
| Browser support | Latest Chrome, Edge, Firefox; back-office usable from 1366×768 |
| Desktop POS | Windows 10 (22H2) / 11, 4 GB RAM, x64; installer < 100 MB |
| Offline | `.exe` sells for ≥ 72 h offline within its allocation; no op is ever lost |
| Security | OWASP ASVS L2 baseline, argon2id, tenant/branch isolation tests in CI, annual penetration test |
| Accessibility | Keyboard-only POS operation; WCAG 2.1 AA for back-office |
| Localisation | English at launch; strings structured for Swahili next |
| Observability | Structured logs, metrics, tracing, error monitoring, terminal fleet dashboard |
