// posRuntime — the single seam between shared checkout screens and their host.
// Feature code never asks "am I in an exe"; capabilities come from this
// interface (guide.md §10, ADR 0002).

import type {
  CashMovement,
  CashSession,
  Customer,
  MovementKind,
  PaymentMethod,
  PosTerminal,
  ReceiptResponse,
  Sale,
  SaleInput,
  ScanResult,
  SessionTotals,
  TenderInput,
} from '@mauzoretail/types';

export type {
  CashMovement,
  CashSession,
  MovementKind,
  PaymentMethod,
  PosTerminal,
  ReceiptResponse,
  Sale,
  SaleInput,
  ScanResult,
  SessionTotals,
  TenderInput,
};

export type { Customer };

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

/** A sellable product returned by text search (lighter than a full product). */
export interface ProductLite {
  id: string;
  sku: string;
  name: string;
  price: string;
  tracking_mode?: string;
  /** Category fields are populated by browseCatalog for the grouped grid. */
  category_id?: string | null;
  category_name?: string | null;
}

/** A catalogue category for the POS browse grid. */
export interface PosCategory {
  id: string;
  name: string;
  sort: number;
  product_count?: number;
}

/** Categories + active sellable products for the grouped browse grid. */
export interface CatalogBrowse {
  categories: PosCategory[];
  products: ProductLite[];
}

/**
 * The runtime surfaces every operation a till screen needs. The browser
 * runtime (HttpRuntime) implements it over /api/v1/pos + /api/v1/t; the exe
 * runtime (WailsRuntime) implements the same surface over localdb + bindings.
 */
export interface PosRuntime {
  readonly surface: 'exe' | 'browser';
  readonly capabilities: PosCapabilities;

  // ── Terminal & cash session ──────────────────────────────────────────────
  /** Find-or-create this install's terminal identity (browser registers per
   * device key; the exe resolves its bound terminal). */
  registerTerminal(deviceKey: string, name: string): Promise<PosTerminal>;
  /** The open session on a terminal, or null when the till must open one. */
  currentSession(terminalId: string): Promise<CashSession | null>;
  openSession(terminalId: string, float: string): Promise<CashSession>;
  closeSession(sessionId: string, counted: string): Promise<CashSession>;
  sessionTotals(sessionId: string): Promise<SessionTotals>;
  addMovement(sessionId: string, kind: MovementKind, amount: string, reason: string): Promise<void>;
  movements(sessionId: string): Promise<CashMovement[]>;

  // ── Tenders ──────────────────────────────────────────────────────────────
  /** Enabled payment methods for the tender pad. */
  methods(): Promise<PaymentMethod[]>;

  // ── Catalogue ────────────────────────────────────────────────────────────
  /** Resolve a scanned/typed code (barcode, scale label, SKU, serial). */
  scan(code: string): Promise<ScanResult | null>;
  /** Text search for the product grid. */
  searchProducts(q: string): Promise<ProductLite[]>;
  /** Categories + active products for the tap-to-add browse grid (optional —
   * surfaces without a catalogue browse omit it and the grid stays hidden). */
  browseCatalog?(): Promise<CatalogBrowse>;
  /** Customer lookup for credit sales (optional — exe may not have it). */
  searchCustomers?(q: string): Promise<Customer[]>;

  // ── Held carts ───────────────────────────────────────────────────────────
  /** Held (parked) carts the till can resume. */
  held(): Promise<Sale[]>;
  /** Park the working cart as a held sale. */
  hold(input: SaleInput): Promise<Sale>;
  /** Load a held/draft sale's lines back into the cart. */
  resumeDraft(id: string): Promise<Sale>;
  /** Discard a held cart. */
  discardDraft(id: string): Promise<void>;

  // ── Checkout & receipt ───────────────────────────────────────────────────
  /**
   * Complete the sale in one transaction. `draftId` completes a resumed
   * draft instead of creating a new sale; `idempotencyKey` makes retries safe.
   */
  checkout(input: SaleInput, idempotencyKey: string, draftId?: string): Promise<Sale>;
  /** The rendered text receipt of a completed sale. */
  receipt(saleId: string): Promise<ReceiptResponse>;

  // ── Hardware ─────────────────────────────────────────────────────────────
  /** Print through the surface's best channel. */
  print(job: PrintJob): Promise<void>;
  /** Kick the cash drawer if the surface has one (audited open-no-sale). */
  openDrawer?(sessionId: string, reason?: string): Promise<void>;
}
