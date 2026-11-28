<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import { DataTable, Pager, toast } from '@mauzoretail/ui';
  import type { Column } from '@mauzoretail/ui';
  import type { AuditEntry } from '@mauzoretail/types';
  import { onMount } from 'svelte';
  import { api } from '#lib/api.ts';

  const cols: Column[] = [
    { key: 'created_at', label: 'When', width: '170px' },
    { key: 'action', label: 'Action' },
    { key: 'actor_type', label: 'Actor' },
    { key: 'entity_type', label: 'Entity' },
    { key: 'ip_address', label: 'IP' },
  ];

  let rows = $state<AuditEntry[]>([]);
  let total = $state(0);
  let p = $state(1);
  let loading = $state(true);

  onMount(load);

  async function load() {
    loading = true;
    try {
      const res = await api.list<AuditEntry>('/api/v1/t/audit-logs', { page: p, per_page: 50 });
      rows = res.data;
      total = res.meta.total;
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Could not load the audit log.');
    } finally {
      loading = false;
    }
  }

  function fmt(dt: string): string {
    return new Date(dt).toLocaleString();
  }
</script>

<div class="page">
  <div class="head">
    <h1>Audit log</h1>
    <span class="muted">{total} events</span>
  </div>

  <DataTable columns={cols} {rows} rowKey={(a) => a.id} {loading} empty="Nothing recorded yet.">
    {#snippet cell(a: AuditEntry, col: Column)}
      {#if col.key === 'created_at'}
        {fmt(a.created_at)}
      {:else}
        {(a as unknown as Record<string, unknown>)[col.key] ?? '—'}
      {/if}
    {/snippet}
  </DataTable>

  <Pager
    page={p}
    {total}
    perPage={50}
    onpage={(n) => {
      p = n;
      load();
    }}
  />
</div>

<style>
  .page {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
  }
  .head {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
  }
  h1 {
    margin: 0;
    font-size: 1.3rem;
  }
  .muted {
    color: var(--color-text-muted, #64748b);
    font-size: 0.85rem;
  }
</style>
