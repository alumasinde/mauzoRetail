// Phase 7 — sales, payments, customers & POS types (mirror backend DTOs).

// ─── Payment methods & payments ──────────────────────────────────────────────

export type MethodKind = 'cash' | 'mobile_money' | 'card' | 'bank' | 'other';

export interface PaymentMethod {
  code: string;
  kind: MethodKind;
  label: string;
  requires_reference: boolean;
  enabled: boolean;
  sort_order: number;
}

export interface SaleAllocation {
  sale_public_id: string;
  sale_no: string;
  amount: string;
  voided_at?: string;
}

export type PaymentStatus = 'posted' | 'pending' | 'voided' | 'failed';

export interface Payment {
  id: string;
  method_code: string;
  method_kind: MethodKind;
  method_label: string;
  amount: string;
  currency: string;
  reference?: string;
  status: PaymentStatus;
  paid_at: string;
  note?: string;
  allocated: string;
  unallocated: string;
  allocations: SaleAllocation[];
}

export interface CollectRequest {
  customer_id: string;
  method_code: string;
  amount: string;
  reference?: string;
  note?: string;
  allocations?: { sale_id: string; amount: string }[];
}

// ─── Sales ───────────────────────────────────────────────────────────────────

export type SaleStatus =
  'draft' | 'held' | 'pending_payment' | 'partially_paid' | 'completed' | 'voided' | 'cancelled';

export interface SaleItem {
  product_id: string;
  variant_id?: string;
  description: string;
  variant_name?: string;
  sku: string;
  qty: string;
  unit_price: string;
  price_overridden: boolean;
  discount_pct: string;
  discount_amount: string;
  tax_rate: string;
  tax_amount: string;
  line_total: string;
  serials?: string[];
}

export interface TenderResult {
  payment_id: string;
  method_code: string;
  kind: MethodKind;
  label: string;
  amount: string;
  reference?: string;
}

export interface Sale {
  id: string;
  sale_no: string;
  status: SaleStatus;
  branch_id: string;
  branch: string;
  customer_id?: string;
  customer?: string;
  seller: string;
  currency: string;
  subtotal: string;
  discount_total: string;
  tax_total: string;
  total: string;
  amount_paid: string;
  balance: string;
  on_credit: string;
  sale_discount_pct: string;
  note?: string;
  completed_at?: string;
  voided_at?: string;
  void_reason?: string;
  created_at: string;
  items?: SaleItem[];
  tenders?: TenderResult[];
  change?: string;
}

// ─── Sale inputs (checkout / drafts) ─────────────────────────────────────────

export interface SaleItemInput {
  product_id: string;
  variant_id?: string;
  qty: string;
  unit_price?: string;
  discount_pct?: string;
  serials?: string[];
}

export interface TenderInput {
  method_code: string;
  amount: string;
  reference?: string;
}

export interface SaleInput {
  branch_id: string;
  customer_id?: string;
  terminal_id?: string;
  session_id?: string;
  sale_discount_pct?: string;
  note?: string;
  credit?: string;
  items: SaleItemInput[];
  tenders?: TenderInput[];
}

// ─── Quotes ──────────────────────────────────────────────────────────────────

export type QuoteStatus = 'draft' | 'sent' | 'accepted' | 'converted' | 'expired' | 'cancelled';

export interface Quote {
  id: string;
  quote_no: string;
  status: QuoteStatus;
  branch_id: string;
  branch: string;
  customer_id?: string;
  customer?: string;
  valid_until?: string;
  currency: string;
  subtotal: string;
  discount_total: string;
  tax_total: string;
  total: string;
  note?: string;
  converted_sale_id?: string;
  created_at: string;
  items?: SaleItem[];
}

export interface QuoteInput {
  branch_id: string;
  customer_id?: string;
  valid_until?: string;
  note?: string;
  items: SaleItemInput[];
}

// ─── Customers ───────────────────────────────────────────────────────────────

export interface Customer {
  id: string;
  name: string;
  first_name: string;
  middle_name?: string;
  last_name: string;
  business_name?: string;
  group_id?: string;
  group_name?: string;
  phone: string;
  email?: string;
  kra_pin?: string;
  credit_limit: string;
  status: 'active' | 'archived';
  notes?: string;
  outstanding?: string;
  created_at: string;
}

export interface CustomerUpsert {
  first_name: string;
  middle_name?: string;
  last_name: string;
  business_name?: string;
  group_id?: string;
  phone: string;
  email?: string;
  kra_pin?: string;
  credit_limit?: string;
  notes?: string;
}

export interface CustomerGroup {
  id: string;
  name: string;
  description?: string;
  discount_pct: string;
  members?: number;
  status: 'active' | 'archived';
}

export interface GroupPriceRow {
  product_id: string;
  variant_id?: string;
  price: string;
  product_name?: string;
  sku?: string;
}

export interface CustomerAdjustment {
  id?: string;
  public_id?: string;
  kind: 'debit' | 'credit';
  amount: string;
  reason: string;
  actor_name?: string;
  created_at?: string;
}

export interface StatementEntry {
  at: string;
  kind: 'sale' | 'payment' | 'adjustment';
  ref: string;
  detail: string;
  debit: string;
  credit: string;
  balance: string;
}

export interface Statement {
  from?: string;
  to?: string;
  opening: string;
  entries: StatementEntry[];
  closing: string;
}

export interface Receivable {
  /** customer_id is the customer's public id. */
  customer_id: string;
  name: string;
  phone: string;
  credit_limit: string;
  d0_30: string;
  d31_60: string;
  d61_90: string;
  d90_plus: string;
  adjustments: string;
  balance: string;
  oldest_sale_at?: string;
}

export interface CustomerHistoryRow {
  product_id: string;
  description: string;
  sku: string;
  times_bought: number;
  qty_total: string;
  spend_total: string;
  last_bought: string;
}

// ─── POS ─────────────────────────────────────────────────────────────────────

export interface PosTerminal {
  id: string;
  branch_id?: string;
  branch?: string;
  name: string;
  status: string;
  device_name?: string;
}

export type SessionStatus = 'open' | 'closed' | 'reviewed';

export interface CashSession {
  id: string;
  branch: string;
  terminal_id?: string;
  terminal: string;
  user: string;
  status: SessionStatus;
  float: string;
  counted_cash?: string;
  expected_cash?: string;
  variance?: string;
  opened_at: string;
  closed_at?: string;
  review_note?: string;
}

export type MovementKind = 'pay_in' | 'pay_out' | 'pickup';

export interface CashMovement {
  kind: MovementKind;
  amount: string;
  reason: string;
  created_at: string;
}

export interface SessionTotals {
  cash: string;
  mpesa: string;
  card: string;
  bank: string;
  other: string;
  total: string;
  movements_in: string;
  movements_out: string;
  expected_cash: string;
}

// Scan resolution (catalog.LookupResult shape).
export interface ScanResult {
  source: 'barcode' | 'scale' | 'sku';
  product: {
    id: string;
    sku: string;
    name: string;
    price: string;
    tracking_mode?: string;
  };
  variant?: { id: string; sku?: string; name: string; price?: string };
  quantity: string;
  price: string;
  scale?: { item_code: string; embedded: string; value: string };
}

export interface ReceiptResponse {
  width: number;
  text: string;
  receipt: unknown;
}
