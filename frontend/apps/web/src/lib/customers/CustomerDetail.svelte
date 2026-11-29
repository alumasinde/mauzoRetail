<script lang="ts">
  import type { Customer, CustomerHistoryRow, Sale, Statement } from '@mauzoretail/types';
  import { Badge, Button, DataTable, Modal } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';
  import { auth } from '#lib/auth.svelte.ts';
  import { fmtDate, fmtMoney, tone } from '#lib/purchasing/util.ts';
  import AdjustModal from './AdjustModal.svelte';

  // Customer detail: profile + credit standing, then tabbed derived views —
  // ledger statement (running balance), product purchase history, their sales.
  interface Props {
    open: boolean;
    doc: Customer | null;
    canCollect: boolean;
    onclose?: () => void;
    oncollect?: (c: Customer) => void;
  }
  let { open = $bindable(), doc, canCollect, onclose, oncollect }: Props = $props();

  const canAdjust = $derived(auth.can('customers.credit.adjust'));

  let detail = $state<Customer | null>(null);
  let sales = $state<Sale[]>([]);
  let statement = $state<Statement | null>(null);
  let history = $state<CustomerHistoryRow[]>([]);
  let loading = $state(false);
  let tab = $state<'sales' | 'ledger' | 'history'>('sales');
  let adjustOpen = $state(false);

  const saleCols = [
    { key: 'sale_no', label: 'Sale', width: '100px' },
    { key: 'created_at', label: 'Date', width: '100px' },
    { key: 'total', label: 'Total', width: '110px', align: 'right' as const },
    { key: 'balance', label: 'Balance', width: '110px', align: 'right' as const },
    { key: 'status', label: 'Status', width: '110px' },
  ];
  const stmtCols = [
    { key: 'at', label: 'Date', width: '100px' },
    { key: 'kind', label: 'Kind', width: '90px' },
    { key: 'ref', label: 'Ref', width: '110px' },
    { key: 'detail', label: 'Detail' },
    { key: 'debit', label: 'Debit', width: '105px', align: 'right' as const },
    { key: 'credit', label: 'Credit', width: '105px', align: 'right' as const },
    { key: 'balance', label: 'Balance', width: '105px', align: 'right' as const },
  ];
  const histCols = [
    { key: 'description', label: 'Product' },
    { key: 'sku', label: 'SKU', width: '110px' },
    { key: 'times_bought', label: 'Times', width: '70px', align: 'right' as const },
    { key: 'qty_total', label: 'Qty', width: '80px', align: 'right' as const },
    { key: 'spend_total', label: 'Spend', width: '110px', align: 'right' as const },
    { key: 'last_bought', label: 'Last', width: '100px' },
  ];

  async function loadAll() {
    if (!doc) return;
    loading = true;
    try {
      const [c, s, st, h] = await Promise.all([
        api.get<Customer>(`/api/v1/t/customers/${doc.id}`),
        api.get<Sale[]>(`/api/v1/t/sales?customer_id=${doc.id}&per_page=20`),
        api.get<Statement>(`/api/v1/t/customers/${doc.id}/statement`),
        api.get<CustomerHistoryRow[]>(`/api/v1/t/customers/${doc.id}/history`),
      ]);
      detail = c;
      sales = s;
      statement = st;
      history = h;
    } catch {
      detail = doc;
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    if (open && doc) {
      detail = doc;
      tab = 'sales';
      void loadAll();
    }
  });
</script>

<Modal bind:open title={detail?.name ?? 'Customer'} {onclose} size="lg">
  {#if detail}
    <div class="profile">
      <div><span class="lbl">Phone</span>{detail.phone}</div>
      {#if detail.email}<div><span class="lbl">Email</span>{detail.email}</div>{/if}
      {#if detail.business_name}<div><span class="lbl">Business</span>{detail.business_name}</div>{/if}
      {#if detail.group_name}<div><span class="lbl">Group</span>{detail.group_name}</div>{/if}
      {#if detail.kra_pin}<div><span class="lbl">KRA PIN</span>{detail.kra_pin}</div>{/if}
      <div><span class="lbl">Credit limit</span>{fmtMoney(detail.credit_limit)}</div>
      <div>
        <span class="lbl">Outstanding</span>
        <strong class:danger={detail.outstanding !== '0' && detail.outstanding !== '0.00'}>
          {fmtMoney(detail.outstanding ?? '0')}
        </strong>
      </div>
      <div><span class="lbl">Since</span>{fmtDate(detail.created_at)}</div>
    </div>
    {#if detail.notes}<p class="notes">{detail.notes}</p>{/if}
  {/if}

  <div class="tabs">
    {#each ['sales', 'ledger', 'history'] as const as t (t)}
      <button class:active={tab === t} onclick={() => (tab = t)}>
        {t === 'ledger' ? 'Ledger' : t === 'history' ? 'Purchases' : 'Sales'}
      </button>
    {/each}
    {#if canAdjust}
      <span class="spacer"></span>
      <Button size="sm" variant="ghost" onclick={() => (adjustOpen = true)}>Adjust balance</Button>
    {/if}
  </div>

  {#if tab === 'sales'}
    <DataTable columns={saleCols} rows={sales} rowKey={(r) => r.id} {loading} empty="No sales yet.">
      {#snippet cell(row, col)}
        {#if col.key === 'created_at'}
          {fmtDate(row.created_at)}
        {:else if col.key === 'total' || col.key === 'balance'}
          {fmtMoney(row[col.key], row.currency)}
        {:else if col.key === 'status'}
          <Badge tone={tone(row.status)}>{row.status.replace('_', ' ')}</Badge>
        {:else}
          {row.sale_no}
        {/if}
      {/snippet}
    </DataTable>
  {:else if tab === 'ledger'}
    <DataTable
      columns={stmtCols}
      rows={statement?.entries ?? []}
      rowKey={(r) => `${r.at}:${r.ref}:${r.balance}`}
      {loading}
      empty="No ledger entries."
    >
      {#snippet cell(row, col)}
        {#if col.key === 'at'}
          {fmtDate(row.at)}
        {:else if col.key === 'kind'}
          <Badge tone={tone(row.kind)}>{row.kind}</Badge>
        {:else if ['debit', 'credit', 'balance'].includes(col.key)}
          {fmtMoney(row[col.key as 'debit' | 'credit' | 'balance'])}
        {:else}
          {row[col.key as 'ref' | 'detail']}
        {/if}
      {/snippet}
    </DataTable>
    {#if statement}
      <p class="totals">
        Balance: <strong>{fmtMoney(statement.closing)}</strong>
      </p>
    {/if}
  {:else}
    <DataTable
      columns={histCols}
      rows={history}
      rowKey={(r) => r.product_id}
      {loading}
      empty="No purchases yet."
    >
      {#snippet cell(row, col)}
        {#if col.key === 'last_bought'}
          {fmtDate(row.last_bought)}
        {:else if col.key === 'spend_total'}
          {fmtMoney(row.spend_total)}
        {:else}
          {row[col.key as 'description' | 'sku' | 'qty_total'] ?? row[col.key as 'times_bought']}
        {/if}
      {/snippet}
    </DataTable>
  {/if}

  {#snippet footer()}
    {#if canCollect && detail}
      <Button onclick={() => detail && oncollect?.(detail)}>Collect payment</Button>
    {/if}
    <Button variant="ghost" onclick={() => (open = false)}>Close</Button>
  {/snippet}
</Modal>

<AdjustModal bind:open={adjustOpen} doc={detail} onsaved={() => void loadAll()} />

<style>
  .profile {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(160px, 1fr));
    gap: 10px;
    margin-bottom: 12px;
  }
  .lbl {
    display: block;
    font-size: 0.75rem;
    color: var(--muted, #6b7280);
  }
  .danger {
    color: var(--danger, #b33131);
  }
  .notes {
    font-size: 0.85rem;
    color: var(--muted, #6b7280);
    margin: 0 0 10px;
  }
  .tabs {
    display: flex;
    align-items: center;
    gap: 4px;
    border-bottom: 1px solid var(--border, #e3e5e8);
    margin-bottom: 10px;
  }
  .tabs button {
    padding: 7px 12px;
    border: none;
    border-bottom: 2px solid transparent;
    background: none;
    cursor: pointer;
    font: inherit;
    color: var(--muted, #6b7280);
  }
  .tabs button.active {
    color: inherit;
    border-bottom-color: var(--accent, #2563eb);
    font-weight: 600;
  }
  .spacer {
    flex: 1;
  }
  .totals {
    margin: 8px 0 0;
    text-align: right;
    font-size: 0.9rem;
  }
</style>
