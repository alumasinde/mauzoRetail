<script lang="ts">
  import { onMount } from 'svelte';
  import { ApiError } from '@mauzoretail/api-client';
  import type { Customer, CustomerGroup, Receivable } from '@mauzoretail/types';
  import { Badge, Button, DataTable, PageHeader, Pager, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';
  import { auth } from '#lib/auth.svelte.ts';
  import CustomerModal from '#lib/customers/CustomerModal.svelte';
  import CustomerDetail from '#lib/customers/CustomerDetail.svelte';
  import GroupModal from '#lib/customers/GroupModal.svelte';
  import GroupsPanel from '#lib/customers/GroupsPanel.svelte';
  import PricesModal from '#lib/customers/PricesModal.svelte';
  import ReceivablesPanel from '#lib/customers/ReceivablesPanel.svelte';
  import CollectModal from '#lib/payments/CollectModal.svelte';
  import { fmtMoney } from '#lib/purchasing/util.ts';

  const columns = [
    { key: 'name', label: 'Customer' },
    { key: 'phone', label: 'Phone', width: '140px' },
    { key: 'business_name', label: 'Business', width: '160px' },
    { key: 'group_name', label: 'Group', width: '120px' },
    { key: 'credit_limit', label: 'Credit limit', width: '115px', align: 'right' as const },
    { key: 'status', label: 'Status', width: '90px' },
    { key: 'actions', label: '', width: '160px', align: 'right' as const },
  ];

  let rows = $state<Customer[]>([]);
  let total = $state(0);
  let page = $state(1);
  let q = $state('');
  let showAll = $state(false);
  let loading = $state(true);
  let busy = $state(false);
  let tab = $state<'customers' | 'groups' | 'receivables'>('customers');

  const canManage = $derived(auth.can('customers.customer.manage'));
  const canGroup = $derived(auth.can('customers.group.manage'));
  const canCollect = $derived(auth.can('payments.payment.collect'));

  let editOpen = $state(false);
  let target = $state<Customer | null>(null);
  let detailOpen = $state(false);
  let detail = $state<Customer | null>(null);
  let collectOpen = $state(false);
  let collectCust = $state<Customer | null>(null);

  let groups = $state<CustomerGroup[]>([]);
  let groupsLoading = $state(false);
  let groupOpen = $state(false);
  let groupTarget = $state<CustomerGroup | null>(null);
  let pricesOpen = $state(false);
  let pricesGroup = $state<CustomerGroup | null>(null);

  let receivables = $state<Receivable[]>([]);
  let receivablesLoading = $state(false);

  async function load() {
    loading = true;
    try {
      const res = await api.list<Customer>('/api/v1/t/customers', {
        q,
        all: showAll ? '1' : '',
        page,
        per_page: 25,
      });
      rows = res.data;
      total = res.meta.total;
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Failed to load customers');
    } finally {
      loading = false;
    }
  }

  async function loadGroups() {
    groupsLoading = true;
    try {
      groups = await api.get<CustomerGroup[]>('/api/v1/t/customers/groups?per_page=200');
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Failed to load groups');
    } finally {
      groupsLoading = false;
    }
  }

  async function loadReceivables() {
    receivablesLoading = true;
    try {
      receivables = await api.get<Receivable[]>('/api/v1/t/customers/receivables');
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Failed to load receivables');
    } finally {
      receivablesLoading = false;
    }
  }

  function switchTab(t: typeof tab) {
    tab = t;
    if (t === 'groups') void loadGroups();
    else if (t === 'receivables') void loadReceivables();
  }

  async function archive(c: Customer) {
    if (!confirm(`Archive ${c.name}?`)) return;
    busy = true;
    try {
      await api.del(`/api/v1/t/customers/${c.id}`);
      toast.success('Customer archived');
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Archive failed');
    } finally {
      busy = false;
    }
  }

  async function archiveGroup(g: CustomerGroup) {
    if (!confirm(`Archive group ${g.name}?`)) return;
    busy = true;
    try {
      await api.del(`/api/v1/t/customers/groups/${g.id}`);
      toast.success('Group archived');
      await loadGroups();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Archive failed');
    } finally {
      busy = false;
    }
  }

  onMount(load);
</script>

<PageHeader title="Customers" sub="Walk-in accounts, credit limits, groups and balances.">
  {#snippet actions()}
    {#if tab === 'customers'}
      <input
        class="search"
        placeholder="Search name or phone"
        bind:value={q}
        oninput={() => {
          page = 1;
          load();
        }}
      />
      <label class="all"><input type="checkbox" bind:checked={showAll} onchange={load} /> archived</label>
      {#if canManage}
        <Button
          onclick={() => {
            target = null;
            editOpen = true;
          }}
        >
          New customer
        </Button>
      {/if}
    {:else if tab === 'groups' && canGroup}
      <Button
        onclick={() => {
          groupTarget = null;
          groupOpen = true;
        }}
      >
        New group
      </Button>
    {/if}
  {/snippet}
</PageHeader>

<div class="tabs">
  {#each [['customers', 'Customers'], ['groups', 'Groups'], ['receivables', 'Receivables']] as const as [t, label] (t)}
    <button class:active={tab === t} onclick={() => switchTab(t)}>{label}</button>
  {/each}
</div>

{#if tab === 'customers'}
  <DataTable {columns} {rows} rowKey={(r) => r.id} {loading} empty="No customers yet.">
    {#snippet cell(row, col)}
      {#if col.key === 'name'}
        <button
          class="link"
          onclick={() => {
            detail = row;
            detailOpen = true;
          }}
        >
          {row.name}
        </button>
      {:else if col.key === 'business_name' || col.key === 'group_name'}
        {row[col.key] ?? '—'}
      {:else if col.key === 'credit_limit'}
        {fmtMoney(row.credit_limit)}
      {:else if col.key === 'status'}
        <Badge tone={row.status === 'active' ? 'success' : 'info'}>{row.status}</Badge>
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
        {#if canManage && row.status === 'active'}
          <Button
            size="sm"
            variant="ghost"
            onclick={() => {
              target = row;
              editOpen = true;
            }}
          >
            Edit
          </Button>
          <Button size="sm" variant="ghost" disabled={busy} onclick={() => archive(row)}>Archive</Button>
        {/if}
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
{:else if tab === 'groups'}
  <GroupsPanel
    rows={groups}
    loading={groupsLoading}
    canManage={canGroup}
    onedit={(g) => {
      groupTarget = g;
      groupOpen = true;
    }}
    onprices={(g) => {
      pricesGroup = g;
      pricesOpen = true;
    }}
    onarchive={archiveGroup}
  />
{:else}
  <ReceivablesPanel rows={receivables} loading={receivablesLoading} />
{/if}

<CustomerModal bind:open={editOpen} doc={target} onsaved={load} />
<CustomerDetail
  bind:open={detailOpen}
  doc={detail}
  {canCollect}
  oncollect={(c) => {
    collectCust = c;
    collectOpen = true;
    detailOpen = false;
  }}
/>
<CollectModal bind:open={collectOpen} customer={collectCust} onsaved={load} />
<GroupModal bind:open={groupOpen} doc={groupTarget} onsaved={loadGroups} />
<PricesModal bind:open={pricesOpen} group={pricesGroup} />

<style>
  .search {
    padding: 7px 10px;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 6px;
    min-width: 220px;
  }
  .all {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 0.85rem;
    color: var(--muted, #6b7280);
  }
  .link {
    border: none;
    background: none;
    color: var(--primary, #0f7b45);
    cursor: pointer;
    padding: 0;
    font: inherit;
  }
  .tabs {
    display: flex;
    gap: 4px;
    border-bottom: 1px solid var(--border, #e3e5e8);
    margin-bottom: 12px;
  }
  .tabs button {
    padding: 8px 14px;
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
</style>
