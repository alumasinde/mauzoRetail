// HttpRuntime — the browser POS runtime (guide.md §10, ADR 0002). Online-first:
// checkout is refused when the API is unreachable and no sales are queued
// locally (offline selling is exe-only).
import type { Client } from '@mauzoretail/api-client';
import { ApiError } from '@mauzoretail/api-client';
import type {
  CashMovement,
  CashSession,
  CatalogBrowse,
  Customer,
  MovementKind,
  PaymentMethod,
  PosCapabilities,
  PosRuntime,
  PosTerminal,
  PrintJob,
  ReceiptResponse,
  Sale,
  SaleInput,
  ScanResult,
  SessionTotals,
} from '@mauzoretail/pos-ui';

const capabilities: PosCapabilities = {
  offline_sales: false,
  direct_escpos: false,
  cash_drawer: false,
  local_cache: false,
};

interface ProductRow {
  id: string;
  sku: string;
  name: string;
  price: string;
  tracking_mode?: string;
  category_id?: string | null;
  category_name?: string | null;
}

interface CategoryRow {
  id: string;
  name: string;
  sort: number;
  product_count?: number;
}

/** getBranchId resolves the till's current branch public id (top-bar picker). */
export function createHttpRuntime(api: Client, getBranchId: () => string | undefined): PosRuntime {
  const pos = '/api/v1/pos';
  const t = '/api/v1/t';

  return {
    surface: 'browser',
    capabilities,

    async registerTerminal(deviceKey: string, name: string): Promise<PosTerminal> {
      const branchId = getBranchId();
      if (!branchId) throw new ApiError(0, { code: 'no_branch', message: 'Pick a branch first.' });
      return api.post<PosTerminal>(`${pos}/terminals/register`, {
        branch_id: branchId,
        device_key: deviceKey,
        name,
      });
    },

    async currentSession(terminalId: string): Promise<CashSession | null> {
      try {
        return await api.get<CashSession>(`${pos}/sessions/current`, {
          query: { terminal_id: terminalId },
        });
      } catch (e) {
        if ((e as ApiError).status === 404) return null;
        throw e;
      }
    },

    openSession: (terminalId: string, float: string) =>
      api.post<CashSession>(`${pos}/sessions/open`, { terminal_id: terminalId, float }),

    closeSession: (sessionId: string, counted: string) =>
      api.post<CashSession>(`${pos}/sessions/${sessionId}/close`, { counted_cash: counted }),

    sessionTotals: (sessionId: string) => api.get<SessionTotals>(`${pos}/sessions/${sessionId}/totals`),

    addMovement: (sessionId: string, kind: MovementKind, amount: string, reason: string) =>
      api.post(`${pos}/sessions/${sessionId}/movements`, { kind, amount, reason }),

    movements: (sessionId: string) => api.get<CashMovement[]>(`${pos}/sessions/${sessionId}/movements`),

    methods: () => api.get<PaymentMethod[]>(`${t}/payments/methods`),

    async scan(code: string): Promise<ScanResult | null> {
      try {
        return await api.get<ScanResult>(`${pos}/scan`, { query: { code } });
      } catch (e) {
        if ((e as ApiError).status === 404) return null;
        throw e;
      }
    },

    searchProducts: (q: string) =>
      api
        .get<ProductRow[]>(`${t}/catalog/products`, { query: { q, status: 'active', per_page: 20 } })
        .then((rows) =>
          rows.map((p) => ({
            id: p.id,
            sku: p.sku,
            name: p.name,
            price: p.price,
            tracking_mode: p.tracking_mode,
            category_id: p.category_id,
            category_name: p.category_name,
          })),
        ),

    async browseCatalog(): Promise<CatalogBrowse> {
      const [cats, rows] = await Promise.all([
        api.get<CategoryRow[]>(`${t}/catalog/categories`),
        api.get<ProductRow[]>(`${t}/catalog/products`, {
          query: { status: 'active', per_page: 200 },
        }),
      ]);
      return {
        categories: cats.map((c) => ({
          id: c.id,
          name: c.name,
          sort: c.sort,
          product_count: c.product_count,
        })),
        products: rows.map((p) => ({
          id: p.id,
          sku: p.sku,
          name: p.name,
          price: p.price,
          tracking_mode: p.tracking_mode,
          category_id: p.category_id,
          category_name: p.category_name,
        })),
      };
    },

    searchCustomers: (q: string) => api.get<Customer[]>(`${t}/customers`, { query: { q, per_page: 10 } }),

    held: () => api.get<Sale[]>(`${t}/sales`, { query: { status: 'held', per_page: 50 } }),

    async hold(input: SaleInput): Promise<Sale> {
      const draft = await api.post<Sale>(`${t}/sales`, input);
      return api.post<Sale>(`${t}/sales/${draft.id}/hold`, {});
    },

    resumeDraft: (id: string) => api.get<Sale>(`${t}/sales/${id}`),

    discardDraft: (id: string) => api.post(`${t}/sales/${id}/cancel`, {}),

    checkout: (input: SaleInput, idempotencyKey: string, draftId?: string) =>
      draftId
        ? api.post<Sale>(`${t}/sales/${draftId}/complete`, input, {
            idempotencyKey,
          })
        : api.post<Sale>(`${pos}/checkout`, input, { idempotencyKey }),

    receipt: (saleId: string) => api.get<ReceiptResponse>(`${t}/sales/${saleId}/receipt`),

    async print(job: PrintJob): Promise<void> {
      void job;
      window.print(); // browser print dialog — the only surface channel
    },

    async openDrawer(sessionId: string, reason?: string): Promise<void> {
      await api.post(`${pos}/sessions/${sessionId}/drawer`, { reason: reason ?? 'no_sale' });
    },
  };
}

export function isOfflineErr(err: unknown): boolean {
  return (err as ApiError)?.isNetwork === true;
}
