// WailsRuntime — the .exe POS runtime: calls Go bindings (window.go.*) which
// own localdb, ESC/POS printing and the sync agent (guide.md §10). Bindings are
// generated into src/wailsjs by `wails build`/`wails dev`; until Phase 13 this
// is a stub with the right shape.
import type {
  PaymentRequest,
  PaymentResult,
  PosCapabilities,
  PosRuntime,
  PrintJob,
  ScanResult,
} from '@mauzoretail/pos-ui';

const capabilities: PosCapabilities = {
  offline_sales: true,
  direct_escpos: true,
  cash_drawer: true,
  local_cache: true,
};

export function createWailsRuntime(): PosRuntime {
  return {
    surface: 'exe',
    capabilities,
    async scan(code: string): Promise<ScanResult | null> {
      // Phase 13: window.go.bindings.App.Scan(code) → localdb barcode lookup
      void code;
      return null;
    },
    async pay(req: PaymentRequest): Promise<PaymentResult> {
      // Phase 13: bindings record the payment in localdb + sync queue
      void req;
      return { status: 'queued', message: 'Recorded offline — uploads on sync' };
    },
    async print(job: PrintJob): Promise<void> {
      void job;
      // Phase 13: bindings ESC/POS spool
    },
    async openDrawer(): Promise<void> {
      // Phase 13: bindings drawer kick
    },
  };
}
