# 0007 — KRA eTIMS via OSCU behind an adapter

**Status:** Accepted · 2026-11-28

## Context
KRA requires electronic tax invoices through eTIMS. Routes include the manual
eTIMS Lite/Client portals, OSCU (online, system-to-system) and VSCU (virtual
unit for high-volume or bulk submission). A multi-tenant SaaS needs a
system-to-system route.

## Decision
- **OSCU system-to-system integration from the server**, one eTIMS device
  registration per tenant branch, operated through Mauzo as a third-party
  integrator. All calls sit behind `etims.Adapter`, so VSCU or a future route
  can be swapped in per tenant.
- Online sales (nav POS and online exe) are submitted via the outbox right
  after completion; the receipt shows the KRA invoice number and QR once
  returned.
- Offline exe sales print **PROVISIONAL** receipts and are fiscalised on sync;
  the fiscal receipt can be reprinted or sent by SMS.
- Failed submissions retry with backoff and surface in an eTIMS queue screen.

## Consequences
- **Compliance is not claimed** until KRA integrator certification and the
  current technical specification are verified in Phase 14 (tracked in
  progress.md). Specification changes affect only the adapter.
