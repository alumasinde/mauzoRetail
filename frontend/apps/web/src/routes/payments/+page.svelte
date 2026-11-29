<script lang="ts">
  import { onMount } from 'svelte';
  import { ApiError } from '@mauzoretail/api-client';
  import type { Customer, Payment, PaymentMethod } from '@mauzoretail/types';
  import { Badge, Button, DataTable, PageHeader, Pager, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';
  import { auth } from '#lib/auth.svelte.ts';
  import MethodModal from '#lib/payments/MethodModal.svelte';
  import CollectModal from '#lib/payments/CollectModal.svelte';
  import { fmtDate, fmtMoney, tone } from '#lib/purchasing/util.ts';

  type Tab = 'payments' | 'methods';
  let tab = $state<Tab>('payments');

  // ── payments list ──────────────────────────────────────────────────────────
  const payCols = [
    { key: 'paid_at', label: 'Date', width: '110px' },
    { key: 'method', label: 'Method', width: '140px' },
    { key: 'amount', label: 'Amount', width: '120px', align: 'right' as const },
    { key: 'unallocated', label: 'Advance', width: '110px', align: 'right' as const },
    { key: 'reference', label: 'Reference', width: '150px' },
    { key: 'status', label: 'Status', width: '95px' },
    { key: 'sales', label: 'Applied to' },
    { key: 'actions', label: '', width: '90px', align: 'right' as const },
  ];

  let rows = $state<Payment[]>([]);
  let total = $state(0);
  let page = $state(1);
  let methodFilter = $state('');
  let statusFilter = $state('');
  let loading = $state(true);
  let busy = $state(false);

  const canManage = $derived(auth.can('payments.method.manage'));
  const canCollect = $derived(auth.can('payments.payment.collect'));
  const canVoid = $derived(auth.can('payments.payment.void'));

  async function load() {
    loading = true;
    try {
      const res = await api.list<Payment>('/api/v1/t/payments', {
        method: methodFilter,
        status: statusFilter,
        page,
        per_page: 25,
      });
      rows = res.data;
      total = res.meta.total;
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Failed to load payments');
    } finally {
      loading = false;
    }
  }

  async function voidPayment(p: Payment) {
    if (!confirm(`Void this ${p.method_label} payment of ${fmtMoney(p.amount)}?`)) return;
    busy = true;
    try {
      await api.post(`/api/v1/t/payments/${p.id}/void`, {});
      toast.success('Payment voided');
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Void failed');
    } finally {
      busy = false;
    }
  }

  // ── methods tab ────────────────────────────────────────────────────────────
  const methCols = [
    { key: 'code', label: 'Code', width: '130px' },
    { key: 'label', label: 'Label' },
    { key: 'kind', label: 'Kind', width: '120px' },
    { key: 'requires_reference', label: 'Reference?', width: '100px' },
    { key: 'enabled', label: 'Enabled', width: '90px' },
    { key: 'actions', label: '', width: '80px', align: 'right' as const },
  ];
  let methods = $state<PaymentMethod[]>([]);
  let methLoading = $state(true);
  let methOpen = $state(false);
  let methTarget = $state<PaymentMethod | null>(null);

  async function loadMethods() {
    methLoading = true;
    try {
      methods = await api.get<PaymentMethod[]>('/api/v1/t/payments/methods');
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Failed to load methods');
    } finally {
      methLoading = false;
    }
  }

  let collectOpen = $state(false);
  let collectCust = $state<Customer | null>(null);

  onMount(() => {
    void load();
    void loadMethods();
  });
</script>

<PageHeader title="Payments" sub="Received money, tender registry and customer collections.">
  {#snippet actions()}
    {#if canCollect}
      <Button
        onclick={() => {
          collectCust = null;
          collectOpen = true;
        }}
      >
        Collect payment
      </Button>
    {/if}
  {/snippet}
</PageHeader>

<nav class="tabs">
  <button class:active={tab === 'payments'} onclick={() => (tab = 'payments')}>Payments</button>
  <button class:active={tab === 'methods'} onclick={() => (tab = 'methods')}>Methods</button>
</nav>

{#if tab === 'payments'}
  <div class="filters">
    <select
      bind:value={methodFilter}
      onchange={() => {
        page = 1;
        load();
      }}
    >
      <option value="">All methods</option>
      {#each methods as m (m.code)}<option value={m.code}>{m.label}</option>{/each}
    </select>
    <select
      bind:value={statusFilter}
      onchange={() => {
        page = 1;
        load();
      }}
    >
      <option value="">All statuses</option>
      {#each ['posted', 'pending', 'voided', 'failed'] as s (s)}<option value={s}>{s}</option>{/each}
    </select>
  </div>
  <DataTable columns={payCols} {rows} rowKey={(r) => r.id} {loading} empty="No payments yet.">
    {#snippet cell(row, col)}
      {#if col.key === 'paid_at'}
        {fmtDate(row.paid_at)}
      {:else if col.key === 'method'}
        {row.method_label}
      {:else if col.key === 'amount'}
        {fmtMoney(row.amount, row.currency)}
      {:else if col.key === 'unallocated'}
        {fmtMoney(row.unallocated, row.currency)}
      {:else if col.key === 'reference'}
        {row.reference ?? '—'}
      {:else if col.key === 'status'}
        <Badge tone={tone(row.status)}>{row.status}</Badge>
      {:else if col.key === 'sales'}
        {(row.allocations ?? []).map((a) => a.sale_no).join(', ') || '—'}
      {:else if col.key === 'actions' && canVoid && row.status === 'posted'}
        <Button size="sm" variant="ghost" disabled={busy} onclick={() => voidPayment(row)}>Void</Button>
      {/if}
    {/snippet}
  </DataTable>
  <Pager
    {page}
    {total}
    perPage={25}
    onpage={(p) => {
      page = p;
      load();
    }}
  />
{:else}
  <DataTable
    columns={methCols}
    rows={methods}
    rowKey={(r) => r.code}
    loading={methLoading}
    empty="No methods configured."
  >
    {#snippet cell(row, col)}
      {#if col.key === 'kind'}
        {row.kind.replace('_', ' ')}
      {:else if col.key === 'requires_reference'}
        {row.requires_reference ? 'Required' : '—'}
      {:else if col.key === 'enabled'}
        <Badge tone={row.enabled ? 'success' : 'info'}>{row.enabled ? 'Yes' : 'Off'}</Badge>
      {:else if col.key === 'actions' && canManage}
        <Button
          size="sm"
          variant="ghost"
          onclick={() => {
            methTarget = row;
            methOpen = true;
          }}
        >
          Edit
        </Button>
      {/if}
    {/snippet}
  </DataTable>
  {#if canManage}
    <div class="newrow">
      <Button
        variant="ghost"
        onclick={() => {
          methTarget = null;
          methOpen = true;
        }}
      >
        + New method
      </Button>
    </div>
  {/if}
{/if}

<MethodModal bind:open={methOpen} doc={methTarget} onsaved={loadMethods} />
<CollectModal bind:open={collectOpen} customer={collectCust} onsaved={load} />

<style>
  .tabs {
    display: flex;
    gap: 4px;
    margin-bottom: 12px;
    border-bottom: 1px solid var(--border, #e3e5e8);
  }
  .tabs button {
    padding: 8px 14px;
    border: none;
    background: none;
    font-size: 0.9rem;
    cursor: pointer;
    color: var(--muted, #6b7280);
    border-bottom: 2px solid transparent;
  }
  .tabs button.active {
    color: var(--primary, #0f7b45);
    border-bottom-color: var(--primary, #0f7b45);
    font-weight: 600;
  }
  .filters {
    display: flex;
    gap: 8px;
    margin-bottom: 10px;
  }
  .filters select {
    padding: 7px 9px;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 6px;
  }
  .newrow {
    margin-top: 10px;
  }
</style>
