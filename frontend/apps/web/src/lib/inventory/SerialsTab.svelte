<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import type { Serial } from '@mauzoretail/types';
  import { Badge, Button, DataTable, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';

  interface Props {
    serials: Serial[];
    loading: boolean;
  }
  let { serials, loading }: Props = $props();

  const cols = [
    { key: 'serial_no', label: 'Serial / IMEI' },
    { key: 'product_name', label: 'Product' },
    { key: 'status', label: 'Status', width: '100px' },
    { key: 'branch_name', label: 'Branch', width: '130px' },
    { key: 'location_name', label: 'Location', width: '130px' },
    { key: 'created_at', label: 'Received', width: '110px' },
  ];

  const tone = (s: string): 'success' | 'neutral' | 'warning' | 'danger' =>
    s === 'in_stock'
      ? 'success'
      : s === 'sold'
        ? 'neutral'
        : s === 'damaged' || s === 'lost'
          ? 'danger'
          : 'warning';

  const fmt = (s?: string | null) => (s ? new Date(s).toLocaleDateString() : '—');

  let q = $state('');
  let found = $state<Serial | null>(null);
  let looked = $state(false);
  let searching = $state(false);

  async function lookup() {
    const code = q.trim();
    if (!code) return;
    searching = true;
    looked = false;
    try {
      found = await api.get<Serial>(`/api/v1/t/inventory/serials/lookup?q=${encodeURIComponent(code)}`);
    } catch (e) {
      found = null;
      if (!(e instanceof ApiError && e.status === 404)) {
        toast.error(e instanceof ApiError ? e.message : 'Lookup failed');
      }
    } finally {
      searching = false;
      looked = true;
    }
  }
</script>

<form
  class="lookup"
  onsubmit={(e) => {
    e.preventDefault();
    lookup();
  }}
>
  <input bind:value={q} placeholder="Scan or type a serial number / IMEI…" />
  <Button type="submit" variant="ghost" disabled={searching || !q.trim()}>
    {searching ? 'Looking up…' : 'Look up'}
  </Button>
</form>

{#if looked}
  {#if found}
    <div class="hit">
      <Badge tone={tone(found.status)}>{found.status.replace('_', ' ')}</Badge>
      <strong>{found.product_name}</strong>
      <span class="muted">
        {found.sku} · {found.branch_name} / {found.location_name}
        {#if found.imei1}
          · IMEI {found.imei1}{/if}
        {#if found.imei2}
          / {found.imei2}{/if}
      </span>
    </div>
  {:else}
    <p class="muted">No serialized unit matches “{q.trim()}”.</p>
  {/if}
{/if}

<DataTable
  columns={cols}
  rows={serials}
  rowKey={(r) => `${r.serial_no ?? ''}:${r.imei1 ?? ''}`}
  {loading}
  empty="No serialized units yet."
>
  {#snippet cell(row, col)}
    {#if col.key === 'serial_no'}
      <strong>{row.serial_no ?? row.imei1 ?? '—'}</strong>
      {#if row.serial_no && row.imei1}<span class="muted"> · {row.imei1}</span>{/if}
    {:else if col.key === 'status'}
      <Badge tone={tone(row.status)}>{row.status.replace('_', ' ')}</Badge>
    {:else if col.key === 'created_at'}
      {fmt(row.created_at)}
    {:else}
      {(row as unknown as Record<string, unknown>)[col.key] ?? '—'}
    {/if}
  {/snippet}
</DataTable>

<style>
  .lookup {
    display: flex;
    gap: 8px;
    margin-bottom: 12px;
    max-width: 480px;
  }
  .lookup input {
    flex: 1;
    padding: 7px 10px;
    border: 1px solid var(--border, #ddd);
    border-radius: 6px;
    font: inherit;
    background: var(--bg, #fff);
    color: var(--fg, #222);
  }
  .hit {
    display: flex;
    gap: 10px;
    align-items: center;
    padding: 10px 14px;
    border: 1px solid var(--border, #ddd);
    border-radius: 8px;
    margin-bottom: 12px;
    font-size: 13px;
    flex-wrap: wrap;
  }
  .muted {
    color: var(--fg-muted, #666);
    font-size: 13px;
  }
</style>
