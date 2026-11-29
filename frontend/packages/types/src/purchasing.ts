// Phase 6 — purchasing & procure-to-pay types (mirror backend DTOs).

// ─── Shared line shape ───────────────────────────────────────────────────────

export interface PurchaseDocItem {
  id?: string; // public id (PO lines — receipt lines reference it)
  product_id: string;
  product_name: string;
  variant_id?: string;
  variant_name?: string;
  location_id?: string;
  location_name?: string;
  supplier_sku?: string;
  description?: string;
  qty?: string;
  qty_ordered?: string;
  qty_received?: string;
  qty_rejected?: string;
  rejection_reason?: string;
  unit_cost?: string;
  tax_rate?: string;
  line_total?: string;
  note?: string;
}

// ─── Requisitions ────────────────────────────────────────────────────────────

export type RequisitionStatus = 'draft' | 'submitted' | 'approved' | 'rejected' | 'converted' | 'cancelled';

export interface Requisition {
  id: string;
  branch_id: string;
  branch_name: string;
  status: RequisitionStatus;
  needed_by?: string;
  note?: string;
  items: PurchaseDocItem[];
  created_at: string;
}

// ─── Purchase orders ─────────────────────────────────────────────────────────

export type POStatus = 'draft' | 'approved' | 'partial' | 'received' | 'closed' | 'cancelled';

export interface PurchaseOrder {
  id: string;
  branch_id: string;
  branch_name: string;
  supplier_id: string;
  supplier_name: string;
  requisition_id?: string;
  reference?: string;
  status: POStatus;
  expected_date?: string;
  currency: string;
  subtotal: string;
  tax_total: string;
  total: string;
  note?: string;
  items: PurchaseDocItem[];
  approved_at?: string;
  closed_at?: string;
  created_at: string;
}

// ─── Goods receipts ──────────────────────────────────────────────────────────

export interface GoodsReceipt {
  id: string;
  branch_id: string;
  branch_name: string;
  po_id: string;
  supplier_id: string;
  supplier_name: string;
  delivery_note?: string;
  status: string;
  note?: string;
  items: PurchaseDocItem[];
  created_at: string;
}

// ─── Supplier invoices ───────────────────────────────────────────────────────

export type InvoiceStatus = 'open' | 'part_paid' | 'paid' | 'void';

export interface SupplierInvoice {
  id: string;
  branch_id?: string;
  branch_name?: string;
  supplier_id: string;
  supplier_name: string;
  po_id?: string;
  invoice_no: string;
  status: InvoiceStatus;
  invoice_date: string;
  due_date?: string;
  currency: string;
  subtotal: string;
  tax_total: string;
  total: string;
  amount_paid: string;
  balance: string;
  note?: string;
  items: PurchaseDocItem[];
  created_at: string;
}

// ─── Payments ────────────────────────────────────────────────────────────────

export interface PaymentAllocation {
  invoice_id: string;
  invoice_no: string;
  amount: string;
}

export interface SupplierPayment {
  id: string;
  supplier_id: string;
  supplier_name: string;
  method: string; // cash | mpesa | bank | cheque | card | other
  amount: string;
  allocated: string;
  unallocated: string;
  currency: string;
  reference?: string;
  paid_at: string;
  status: string; // posted | voided
  note?: string;
  allocations: PaymentAllocation[];
  created_at: string;
}

// ─── Credit notes ────────────────────────────────────────────────────────────

export interface SupplierCreditNote {
  id: string;
  supplier_id: string;
  supplier_name: string;
  return_id?: string;
  invoice_id?: string;
  amount: string;
  amount_used: string;
  status: string; // open | applied | void
  reason: string;
  note?: string;
  applied?: PaymentAllocation[];
  created_at: string;
}

// ─── Supplier returns ────────────────────────────────────────────────────────

export interface SupplierReturn {
  id: string;
  branch_id: string;
  branch_name: string;
  supplier_id: string;
  supplier_name: string;
  status: string;
  reason: string;
  total: string;
  credit_note_id?: string;
  note?: string;
  items: PurchaseDocItem[];
  created_at: string;
}

// ─── Derived reads ───────────────────────────────────────────────────────────

export interface Payable {
  supplier_id: string;
  supplier_name: string;
  invoiced: string;
  settled: string;
  unallocated: string;
  unused_credit: string;
  overdue: string;
  balance: string;
  credit_limit?: string;
}

export interface SupplierPrice {
  supplier_id: string;
  supplier_name: string;
  supplier_sku?: string;
  list_cost?: string;
  lead_time_days: number;
  is_preferred: boolean;
  last_cost?: string;
  last_received_at?: string;
}

export interface PurchaseHistoryRow {
  receipt_id: string;
  po_id: string;
  branch_name: string;
  supplier_id: string;
  supplier_name: string;
  product_id: string;
  product_name: string;
  variant_name?: string;
  qty: string;
  unit_cost: string;
  received_at: string;
}
