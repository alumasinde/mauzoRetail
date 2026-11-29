<script lang="ts">
  import { onMount } from 'svelte';
  import { ApiError } from '@mauzoretail/api-client';
  import type { Branch, CashSession, Quote, Sale } from '@mauzoretail/types';
  import { Badge, Button, DataTable, PageHeader, Pager, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';
  import { auth } from '#lib/auth.svelte.ts';
  import { branch } from '#lib/branch.svelte.ts';
  import SaleDetail from '#lib/sales/SaleDetail.svelte';
  import QuoteModal from '#lib/sales/QuoteModal.svelte';
  import QuotesPanel from '#lib/sales/QuotesPanel.svelte';
  import SessionsPanel from '#lib/sales/SessionsPanel.svelte';
  import { fmtDate, fmtMoney, tone } from '#lib/purchasing/util.ts';

  type Tab = 'sales' | 'quotes' | 'sessions';
  let tab = $state<Tab>('sales');

  // ── sales tab ──────────────────────────────────────────────────────────────
  const saleCols = [
    { key: 'sale_no', label: 'Sale', width: '100px' },
    { key: 'created_at', label: 'Date', width: '105px' },
    { key: 'branch', label: 'Branch', width: '120px' },
    { key: 'customer', label: 'Customer', width: '150px' },
    { key: 'seller', label: 'Seller', width: '130px' },
    { key: 'total', label: 'Total', width: '110px', align: 'right' as const },
    { key: 'balance', label: 'Balance', width: '110px', align: 'right' as const },
    { key: 'status', label: 'Status', width: '115px' },
    { key: 'actions', label: '', width: '90px', align: 'right' as const },
  ];

  let rows = $state<Sale[]>([]);
  let total = $state(0);
  let page = $state(1);
  let q = $state('');
  let status = $state('');
  let branchId = $state('');
  let loading = $state(true);
  let busy = $state<string | null>(null);

  let branches = $state<Branch[]>([]);

  const canVoid = $derived(auth.can('sales.void.create'));
  const canQuote = $derived(auth.can('sales.quote.manage'));
  const canReview = $derived(auth.can('pos.session.review'));

  let detailOpen = $state(false);
  let detail = $state<Sale | null>(null);

  async function load() {
    loading = true;
    try {
      const res = await api.list<Sale>('/api/v1/t/sales', {
        q,
        status,
        branch_id: branchId,
        page,
        per_page: 25,
      });
      rows = res.data;
      total = res.meta.total;
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Failed to load sales');
    } finally {
      loading = false;
    }
  }

  // ── quotes tab ─────────────────────────────────────────────────────────────
  let quotes = $state<Quote[]>([]);
  let quotesLoading = $state(true);
  let quoteOpen = $state(false);

  async function loadQuotes() {
    quotesLoading = true;
    try {
      quotes = await api.get<Quote[]>('/api/v1/t/quotes?per_page=100');
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Failed to load quotes');
    } finally {
      quotesLoading = false;
    }
  }

  async function quoteAct(qt: Quote, to: string, done: string) {
    busy = qt.id;
    try {
      await api.post(`/api/v1/t/quotes/${qt.id}/status`, { status: to });
      toast.success(done);
      await loadQuotes();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Action failed');
    } finally {
      busy = null;
    }
  }

  async function quoteConvert(qt: Quote) {
    busy = qt.id;
    try {
      await api.post(`/api/v1/t/quotes/${qt.id}/convert`, {});
      toast.success('Converted to a draft sale');
      await loadQuotes();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Convert failed');
    } finally {
      busy = null;
    }
  }

  // ── sessions tab ───────────────────────────────────────────────────────────
  let sessions = $state<CashSession[]>([]);
  let sessLoading = $state(true);
  let sessStatus = $state('');

  async function loadSessions() {
    sessLoading = true;
    try {
      sessions = await api.get<CashSession[]>(
        `/api/v1/pos/sessions?status=${sessStatus}&branch_id=${branchId}&per_page=100`,
      );
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Failed to load sessions');
    } finally {
      sessLoading = false;
    }
  }

  onMount(() => {
    void load();
    void loadQuotes();
    void loadSessions();
    if (branch.current) branchId = branch.current.id;
    void api
      .get<Branch[]>('/api/v1/t/branches')
      .then((b) => (branches = b))
      .catch(() => {});
  });
</script>

<PageHeader title="Sales" sub="Completed sales, quotes and till sessions.">
  {#snippet actions()}
    {#if canQuote && tab === 'quotes'}
      <Button onclick={() => (quoteOpen = true)}>New quote</Button>
    {/if}
  {/snippet}
</PageHeader>

<nav class="tabs">
  <button class:active={tab === 'sales'} onclick={() => (tab = 'sales')}>Sales</button>
  <button class:active={tab === 'quotes'} onclick={() => (tab = 'quotes')}>Quotes</button>
  <button class:active={tab === 'sessions'} onclick={() => (tab = 'sessions')}>Sessions</button>
</nav>

{#if tab === 'sales'}
  <div class="filters">
    <input
      class="search"
      placeholder="Sale no / customer"
      bind:value={q}
      oninput={() => {
        page = 1;
        load();
      }}
    />
    <select
      bind:value={status}
      onchange={() => {
        page = 1;
        load();
      }}
    >
      <option value="">All statuses</option>
      {#each ['completed', 'partially_paid', 'pending_payment', 'held', 'draft', 'voided', 'cancelled'] as s (s)}
        <option value={s}>{s.replace('_', ' ')}</option>
      {/each}
    </select>
    <select
      bind:value={branchId}
      onchange={() => {
        page = 1;
        load();
        void loadSessions();
      }}
    >
      <option value="">All branches</option>
      {#each branches as b (b.id)}<option value={b.id}>{b.name}</option>{/each}
    </select>
  </div>
  <DataTable columns={saleCols} {rows} rowKey={(r) => r.id} {loading} empty="No sales yet.">
    {#snippet cell(row, col)}
      {#if col.key === 'sale_no'}
        <button
          class="link"
          onclick={() => {
            detail = row;
            detailOpen = true;
          }}
        >
          {row.sale_no}
        </button>
      {:else if col.key === 'created_at'}
        {fmtDate(row.created_at)}
      {:else if col.key === 'customer'}
        {row.customer ?? '—'}
      {:else if col.key === 'total'}
        {fmtMoney(row.total, row.currency)}
      {:else if col.key === 'balance'}
        {fmtMoney(row.balance, row.currency)}
      {:else if col.key === 'status'}
        <Badge tone={tone(row.status)}>{row.status.replace('_', ' ')}</Badge>
      {:else if col.key === 'actions'}
        <Button
          size="sm"
          variant="ghost"
          onclick={() => {
            detail = row;
            detailOpen = true;
          }}
        >
          View
        </Button>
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
{:else if tab === 'quotes'}
  <QuotesPanel
    rows={quotes}
    loading={quotesLoading}
    {busy}
    canManage={canQuote}
    onact={quoteAct}
    onconvert={quoteConvert}
  />
{:else}
  <div class="filters">
    <select bind:value={sessStatus} onchange={() => void loadSessions()}>
      <option value="">All statuses</option>
      {#each ['open', 'closed', 'reviewed'] as s (s)}<option value={s}>{s}</option>{/each}
    </select>
  </div>
  <SessionsPanel rows={sessions} loading={sessLoading} {busy} {canReview} onreviewed={loadSessions} />
{/if}

<SaleDetail bind:open={detailOpen} doc={detail} {canVoid} onvoided={load} />
<QuoteModal bind:open={quoteOpen} onsaved={loadQuotes} />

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
  .filters select,
  .filters input {
    padding: 7px 9px;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 6px;
  }
  .search {
    min-width: 220px;
  }
  .link {
    border: none;
    background: none;
    color: var(--primary, #0f7b45);
    cursor: pointer;
    padding: 0;
    font: inherit;
  }
</style>
