# 0009 — Data protection (Kenya DPA 2019) and hosting model

**Status:** Accepted · 2026-11-28

## Decision
- **Roles:** each tenant is the data controller for its customers and staff;
  Mauzo is the data processor. Mauzo registers with the Office of the Data
  Protection Commissioner (ODPC) and offers a standard Data Processing
  Agreement.
- **Data-subject rights:** the `privacy` module exports and erases
  (anonymises) customer personal data; financial and tax records are kept for
  the statutory period with anonymised references only.
- **Security:** TLS 1.2+, encryption at rest for database and backups,
  envelope-encrypted tenant secrets (Daraja, eTIMS, SMS credentials), audited
  support access.
- **Hosting:** multi-tenant SaaS by default, in a region that satisfies the
  DPA cross-border transfer rules; Enterprise may take a **dedicated
  database** or a **private deployment** of the same containers.
- **Retention:** audit-log retention per plan (1 / 3 / 7 years); marketing
  consent recorded per customer.
