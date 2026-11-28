// HttpRuntime — the browser POS runtime (guide.md §10, ADR 0002). Online-first:
// checkout is refused when the API is unreachable and no sales are queued
// locally. Real endpoints arrive in Phase 7.
import type { ApiError } from '@mauzoretail/api-client';
import type { Client } from '@mauzoretail/api-client';
import type {
  PaymentRequest,
  PaymentResult,
  PosCapabilities,
  PosRuntime,
  PrintJob,
  ScanResult,
} from '@mauzoretail/pos-ui';

const capabilities: PosCapabilities = {
  offline_sales: false,
  direct_escpos: false,
  cash_drawer: false,
  local_cache: false,
};

export function createHttpRuntime(api: Client): PosRuntime {
  return {
    surface: 'browser',
    capabilities,
    async scan(code: string): Promise<ScanResult | null> {
      // Phase 7: GET /api/v1/pos/products/scan/{code}
      void api;
      void code;
      return null;
    },
    async pay(req: PaymentRequest): Promise<PaymentResult> {
      void req;
      return { status: 'failed', message: 'Checkout arrives in Phase 7' };
    },
    async print(job: PrintJob): Promise<void> {
      void job;
      window.print(); // browser print dialog — the only surface channel
    },
  };
}

export function isOfflineErr(err: unknown): boolean {
  return (err as ApiError)?.isNetwork === true;
}
