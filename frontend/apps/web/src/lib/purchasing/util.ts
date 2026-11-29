// Shared helpers for purchasing panels.

export const fmtDate = (s?: string | null): string => (s ? new Date(s).toLocaleDateString() : '—');

export const fmtMoney = (s?: string | null, currency = 'KES'): string =>
  s === undefined || s === null || s === ''
    ? '—'
    : `${currency} ${Number(s).toLocaleString('en-KE', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;

export const num = (s?: string | null): number => (s ? Number(s) : 0);

/** Badge tone per document status. */
export function tone(status: string): 'success' | 'danger' | 'warning' | 'info' {
  switch (status) {
    case 'received':
    case 'paid':
    case 'posted':
    case 'applied':
    case 'approved':
    case 'completed':
    case 'accepted':
    case 'active':
    case 'reviewed':
      return 'success';
    case 'void':
    case 'voided':
    case 'cancelled':
    case 'rejected':
    case 'declined':
    case 'expired':
    case 'failed':
      return 'danger';
    case 'partial':
    case 'part_paid':
    case 'partially_paid':
    case 'pending_payment':
    case 'held':
    case 'submitted':
    case 'in_transit':
    case 'sent':
    case 'pending':
      return 'warning';
    default:
      return 'info'; // draft, open, closed, converted
  }
}

/** One-line item summary for tables. */
export const itemsSummary = (
  items: { product_name: string; qty?: string; qty_ordered?: string }[] | undefined,
): string => (items ?? []).map((i) => `${i.product_name} ×${i.qty ?? i.qty_ordered ?? ''}`).join(', ');
