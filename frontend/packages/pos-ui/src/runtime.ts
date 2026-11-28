// posRuntime — the single seam between shared checkout screens and their host.
// Feature code never asks "am I in an exe"; capabilities come from this
// interface (guide.md §10, ADR 0002).

/** A payment request the till sends to its runtime. */
export interface PaymentRequest {
  method: 'cash' | 'mpesa' | 'card' | 'bank' | 'credit';
  amount: string; // MoneyString — arithmetic stays in Go
  reference?: string;
  phone?: string; // +254 normalised, for STK Push
}

export interface PaymentResult {
  status: 'confirmed' | 'pending' | 'failed' | 'queued';
  reference?: string;
  message?: string;
}

export interface ScanResult {
  barcode: string;
  sku?: string;
  description?: string;
  unit_price?: string;
}

export interface PrintJob {
  kind: 'receipt' | 'test' | 'z_report';
  /** For provisional offline receipts the banner is rendered by the runtime. */
  provisional?: boolean;
}

/** Capabilities differ per surface; screens check them, never the surface. */
export interface PosCapabilities {
  offline_sales: boolean;
  direct_escpos: boolean;
  cash_drawer: boolean;
  local_cache: boolean;
}

export interface PosRuntime {
  readonly surface: 'exe' | 'browser';
  readonly capabilities: PosCapabilities;

  /** Resolve a scanned/typed barcode to a sellable item. */
  scan(code: string): Promise<ScanResult | null>;
  /** Send a payment; may return 'pending'/'queued' depending on surface. */
  pay(req: PaymentRequest): Promise<PaymentResult>;
  /** Print through the surface's best channel. */
  print(job: PrintJob): Promise<void>;
  /** Kick the cash drawer if the surface has one. */
  openDrawer?(): Promise<void>;
}
