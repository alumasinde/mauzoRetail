<script lang="ts" module>
  // Shared column/renderer pieces used by the passive purchasing tabs.
  // Each panel below is a thin DataTable wrapper with its own columns.
  import type {
    GoodsReceipt,
    Payable,
    SupplierCreditNote,
    SupplierInvoice,
    SupplierPayment,
    SupplierReturn,
  } from '@mauzoretail/types';
  import { Badge, Button, DataTable } from '@mauzoretail/ui';
  import { fmtDate, fmtMoney, itemsSummary, tone } from './util';
</script>

<script lang="ts">
  interface Props {
    tab: 'receipts' | 'invoices' | 'payments' | 'credits' | 'returns' | 'payables';
    loading: boolean;
    busy: string | null;
    receipts?: GoodsReceipt[];
    invoices?: SupplierInvoice[];
    payments?: SupplierPayment[];
    credits?: SupplierCreditNote[];
    returns_?: SupplierReturn[];
    payables?: Payable[];
    canInvoice?: boolean;
    canPay?: boolean;
    onviewDoc?: (title: string, d: GoodsReceipt | SupplierReturn) => void;
    onviewInvoice?: (inv: SupplierInvoice) => void;
    onpay?: (supplierId: string) => void;
    onapply?: (cn: SupplierCreditNote) => void;
    onact?: (path: string, done: string) => void;
  }
  let {
    tab,
    loading,
    busy,
    receipts = [],
    invoices = [],
    payments = [],
    credits = [],
    returns_ = [],
    payables = [],
    canInvoice = false,
    canPay = false,
    onviewDoc,
    onviewInvoice,
    onpay,
    onapply,
    onact,
  }: Props = $props();

  const receiptCols = [
    { key: 'created_at', label: 'Received', width: '105px' },
    { key: 'supplier_name', label: 'Supplier', width: '170px' },
    { key: 'po_id', label: 'Order', width: '90px' },
    { key: 'items', label: 'Items' },
    { key: 'delivery_note', label: 'Del. note', width: '100px' },
    { key: 'view', label: '', width: '60px', align: 'right' as const },
  ];
  const invoiceCols = [
    { key: 'invoice_no', label: 'Invoice', width: '120px' },
    { key: 'supplier_name', label: 'Supplier' },
    { key: 'due_date', label: 'Due', width: '100px' },
    { key: 'total', label: 'Total', width: '110px', align: 'right' as const },
    { key: 'balance', label: 'Balance', width: '110px', align: 'right' as const },
    { key: 'status', label: 'Status', width: '95px' },
    { key: 'actions', label: '', width: '120px', align: 'right' as const },
  ];
  const paymentCols = [
    { key: 'paid_at', label: 'Paid', width: '105px' },
    { key: 'supplier_name', label: 'Supplier' },
    { key: 'method', label: 'Method', width: '80px' },
    { key: 'reference', label: 'Reference', width: '120px' },
    { key: 'amount', label: 'Amount', width: '110px', align: 'right' as const },
    { key: 'unallocated', label: 'Advance', width: '100px', align: 'right' as const },
    { key: 'actions', label: '', width: '110px', align: 'right' as const },
  ];
  const creditCols = [
    { key: 'created_at', label: 'Created', width: '105px' },
    { key: 'supplier_name', label: 'Supplier' },
    { key: 'reason', label: 'Reason' },
    { key: 'amount', label: 'Amount', width: '110px', align: 'right' as const },
    { key: 'amount_used', label: 'Used', width: '100px', align: 'right' as const },
    { key: 'status', label: 'Status', width: '90px' },
    { key: 'actions', label: '', width: '130px', align: 'right' as const },
  ];
  const returnCols = [
    { key: 'created_at', label: 'Posted', width: '105px' },
    { key: 'supplier_name', label: 'Supplier', width: '170px' },
    { key: 'branch_name', label: 'Branch', width: '110px' },
    { key: 'reason', label: 'Reason', width: '120px' },
    { key: 'items', label: 'Items' },
    { key: 'total', label: 'Total', width: '100px', align: 'right' as const },
    { key: 'view', label: '', width: '60px', align: 'right' as const },
  ];
  const payableCols = [
    { key: 'supplier_name', label: 'Supplier' },
    { key: 'invoiced', label: 'Invoiced', width: '120px', align: 'right' as const },
    { key: 'settled', label: 'Settled', width: '120px', align: 'right' as const },
    { key: 'unallocated', label: 'Advances', width: '110px', align: 'right' as const },
    { key: 'unused_credit', label: 'Credit', width: '100px', align: 'right' as const },
    { key: 'overdue', label: 'Overdue', width: '110px', align: 'right' as const },
    { key: 'balance', label: 'Balance', width: '120px', align: 'right' as const },
  ];
</script>

{#if tab === 'receipts'}
  <DataTable
    columns={receiptCols}
    rows={receipts}
    rowKey={(r) => r.id}
    {loading}
    empty="No goods receipts yet."
  >
    {#snippet cell(row, col)}
      {#if col.key === 'created_at'}
        {fmtDate(row.created_at)}
      {:else if col.key === 'po_id'}
        {row.po_id.slice(-8)}
      {:else if col.key === 'items'}
        {itemsSummary(row.items)}
      {:else if col.key === 'delivery_note'}
        {row.delivery_note || '—'}
      {:else if col.key === 'view'}
        <Button size="sm" variant="ghost" onclick={() => onviewDoc?.(`Receipt · ${row.supplier_name}`, row)}>
          View
        </Button>
      {/if}
    {/snippet}
  </DataTable>
{:else if tab === 'invoices'}
  <DataTable columns={invoiceCols} rows={invoices} rowKey={(r) => r.id} {loading} empty="No invoices yet.">
    {#snippet cell(row, col)}
      {#if col.key === 'invoice_no'}
        <button class="link" onclick={() => onviewInvoice?.(row)}>{row.invoice_no}</button>
      {:else if col.key === 'due_date'}
        {fmtDate(row.due_date)}
      {:else if col.key === 'total'}
        {fmtMoney(row.total, row.currency)}
      {:else if col.key === 'balance'}
        {fmtMoney(row.balance, row.currency)}
      {:else if col.key === 'status'}
        <Badge tone={tone(row.status)}>{row.status.replace('_', ' ')}</Badge>
      {:else if col.key === 'actions'}
        {#if row.status === 'open' && Number(row.amount_paid) === 0 && canInvoice}
          <Button
            size="sm"
            variant="ghost"
            disabled={busy !== null}
            onclick={() => onact?.(`/api/v1/t/purchasing/invoices/${row.id}/void`, 'Invoice voided')}
          >
            Void
          </Button>
        {/if}
        {#if (row.status === 'open' || row.status === 'part_paid') && canPay}
          <Button size="sm" onclick={() => onpay?.(row.supplier_id)}>Pay</Button>
        {/if}
      {/if}
    {/snippet}
  </DataTable>
{:else if tab === 'payments'}
  <DataTable columns={paymentCols} rows={payments} rowKey={(r) => r.id} {loading} empty="No payments yet.">
    {#snippet cell(row, col)}
      {#if col.key === 'paid_at'}
        {fmtDate(row.paid_at)}
      {:else if col.key === 'reference'}
        {row.reference || '—'}
      {:else if col.key === 'amount'}
        {fmtMoney(row.amount, row.currency)}
        {#if row.status === 'voided'}<Badge tone="danger">voided</Badge>{/if}
      {:else if col.key === 'unallocated'}
        {fmtMoney(row.unallocated, row.currency)}
      {:else if col.key === 'actions'}
        {#if row.status === 'posted' && canPay}
          <Button
            size="sm"
            variant="ghost"
            disabled={busy !== null}
            onclick={() => onact?.(`/api/v1/t/purchasing/payments/${row.id}/void`, 'Payment voided')}
          >
            Void
          </Button>
        {/if}
      {/if}
    {/snippet}
  </DataTable>
{:else if tab === 'credits'}
  <DataTable columns={creditCols} rows={credits} rowKey={(r) => r.id} {loading} empty="No credit notes yet.">
    {#snippet cell(row, col)}
      {#if col.key === 'created_at'}
        {fmtDate(row.created_at)}
      {:else if col.key === 'amount'}
        {fmtMoney(row.amount)}
      {:else if col.key === 'amount_used'}
        {fmtMoney(row.amount_used)}
      {:else if col.key === 'status'}
        <Badge tone={tone(row.status)}>{row.status}</Badge>
      {:else if col.key === 'actions'}
        {#if row.status === 'open'}
          {#if canPay}
            <Button size="sm" onclick={() => onapply?.(row)}>Apply</Button>
          {/if}
          {#if canInvoice && Number(row.amount_used) === 0}
            <Button
              size="sm"
              variant="ghost"
              disabled={busy !== null}
              onclick={() =>
                onact?.(`/api/v1/t/purchasing/credit-notes/${row.id}/void`, 'Credit note voided')}
            >
              Void
            </Button>
          {/if}
        {/if}
      {/if}
    {/snippet}
  </DataTable>
{:else if tab === 'returns'}
  <DataTable
    columns={returnCols}
    rows={returns_}
    rowKey={(r) => r.id}
    {loading}
    empty="No supplier returns yet."
  >
    {#snippet cell(row, col)}
      {#if col.key === 'created_at'}
        {fmtDate(row.created_at)}
      {:else if col.key === 'reason'}
        {row.reason.replace('_', ' ')}
      {:else if col.key === 'items'}
        {itemsSummary(row.items)}
      {:else if col.key === 'total'}
        {fmtMoney(row.total)}
      {:else if col.key === 'view'}
        <Button size="sm" variant="ghost" onclick={() => onviewDoc?.(`Return · ${row.supplier_name}`, row)}>
          View
        </Button>
      {/if}
    {/snippet}
  </DataTable>
{:else}
  <DataTable
    columns={payableCols}
    rows={payables}
    rowKey={(r) => r.supplier_id}
    {loading}
    empty="Nothing owed — no invoices, advances or credit notes."
  >
    {#snippet cell(row, col)}
      {#if col.key === 'invoiced'}
        {fmtMoney(row.invoiced)}
      {:else if col.key === 'settled'}
        {fmtMoney(row.settled)}
      {:else if col.key === 'unallocated'}
        {fmtMoney(row.unallocated)}
      {:else if col.key === 'unused_credit'}
        {fmtMoney(row.unused_credit)}
      {:else if col.key === 'overdue'}
        {Number(row.overdue) > 0 ? fmtMoney(row.overdue) : '—'}
      {:else if col.key === 'balance'}
        <strong>{fmtMoney(row.balance)}</strong>
        {#if row.credit_limit && Number(row.credit_limit) > 0}
          <span class="sub">limit {fmtMoney(row.credit_limit)}</span>
        {/if}
      {/if}
    {/snippet}
  </DataTable>
{/if}

<style>
  .link {
    background: none;
    border: none;
    padding: 0;
    color: var(--color-accent, #2563eb);
    cursor: pointer;
    font: inherit;
  }
  .sub {
    display: block;
    font-size: 11px;
    color: var(--color-text-muted, #777);
  }
</style>
