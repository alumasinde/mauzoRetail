// WailsRuntime — the .exe POS runtime: calls Go bindings (window.go.*) which
// own localdb, ESC/POS printing and the sync agent (guide.md §10). Bindings are
// generated into src/wailsjs by `wails build`/`wails dev`; until Phase 13 this
// is a stub with the right shape — every method resolves to "not wired".
import type {
  CashMovement,
  CashSession,
  Customer,
  PaymentMethod,
  PosCapabilities,
  PosRuntime,
  PosTerminal,
  PrintJob,
  ProductLite,
  ReceiptResponse,
  Sale,
  ScanResult,
  SessionTotals,
} from '@mauzoretail/pos-ui';

const capabilities: PosCapabilities = {
  offline_sales: true,
  direct_escpos: true,
  cash_drawer: true,
  local_cache: true,
};

function unwired(name: string): Error {
  return new Error(`${name}: Wails bindings land in Phase 13`);
}

export function createWailsRuntime(): PosRuntime {
  return {
    surface: 'exe',
    capabilities,

    registerTerminal: (): Promise<PosTerminal> => Promise.reject(unwired('registerTerminal')),
    currentSession: (): Promise<CashSession | null> => Promise.reject(unwired('currentSession')),
    openSession: (): Promise<CashSession> => Promise.reject(unwired('openSession')),
    closeSession: (): Promise<CashSession> => Promise.reject(unwired('closeSession')),
    sessionTotals: (): Promise<SessionTotals> => Promise.reject(unwired('sessionTotals')),
    addMovement: (): Promise<void> => Promise.reject(unwired('addMovement')),
    movements: (): Promise<CashMovement[]> => Promise.reject(unwired('movements')),
    methods: (): Promise<PaymentMethod[]> => Promise.reject(unwired('methods')),
    scan: (): Promise<ScanResult | null> => Promise.reject(unwired('scan')),
    searchProducts: (): Promise<ProductLite[]> => Promise.reject(unwired('searchProducts')),
    searchCustomers: (): Promise<Customer[]> => Promise.reject(unwired('searchCustomers')),
    held: (): Promise<Sale[]> => Promise.reject(unwired('held')),
    hold: (): Promise<Sale> => Promise.reject(unwired('hold')),
    resumeDraft: (): Promise<Sale> => Promise.reject(unwired('resumeDraft')),
    discardDraft: (): Promise<void> => Promise.reject(unwired('discardDraft')),
    checkout: (): Promise<Sale> => Promise.reject(unwired('checkout')),
    receipt: (): Promise<ReceiptResponse> => Promise.reject(unwired('receipt')),
    print: (job: PrintJob): Promise<void> => {
      void job;
      return Promise.reject(unwired('print'));
    },
    openDrawer: (): Promise<void> => Promise.reject(unwired('openDrawer')),
  };
}
