<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import type { Product, SupplierPrice } from '@mauzoretail/types';
  import { Badge, DataTable, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';
  import { fmtDate, fmtMoney } from './util';

  interface Props {
    products: Product[];
    loading: boolean;
  }
  let { products, loading }: Props = $props();

  let productId = $state('');
  let rows = $state<SupplierPrice[]>([]);
  let searching = $state(false);

  async function compare() {
    if (!productId) {
      rows = [];
      return;
    }
    searching = true;
    try {
      rows = await api.get<SupplierPrice[]>(`/api/v1/t/purchasing/prices?product_id=${productId}`);
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Failed to load prices');
      rows = [];
    } finally {
      searching = false;
    }
  }

  const columns = [
    { key: 'supplier_name', label: 'Supplier' },
    { key: 'supplier_sku', label: 'Their SKU', width: '120px' },
    { key: 'list_cost', label: 'List cost', width: '110px', align: 'right' as const },
    { key: 'last_cost', label: 'Last paid', width: '110px', align: 'right' as const },
    { key: 'last_received_at', label: 'Last receipt', width: '110px' },
    { key: 'lead_time_days', label: 'Lead time', width: '90px', align: 'right' as const },
    { key: 'is_preferred', label: 'Preferred', width: '90px' },
  ];
</script>

<div class="picker">
  <select
    bind:value={productId}
    onchange={() => {
      compare();
    }}
  >
    <option value="">Choose a product to compare suppliers…</option>
    {#each products as p (p.id)}<option value={p.id}>{p.name} ({p.sku})</option>{/each}
  </select>
</div>

<DataTable
  {columns}
  {rows}
  rowKey={(r) => r.supplier_id}
  loading={loading || searching}
  empty={productId ? 'No supplier pricing for this product yet.' : 'Pick a product above.'}
>
  {#snippet cell(row, col)}
    {#if col.key === 'supplier_sku'}
      {row.supplier_sku || '—'}
    {:else if col.key === 'list_cost'}
      {fmtMoney(row.list_cost)}
    {:else if col.key === 'last_cost'}
      {fmtMoney(row.last_cost)}
    {:else if col.key === 'last_received_at'}
      {fmtDate(row.last_received_at)}
    {:else if col.key === 'lead_time_days'}
      {row.lead_time_days > 0 ? `${row.lead_time_days}d` : '—'}
    {:else if col.key === 'is_preferred' && row.is_preferred}
      <Badge tone="success">preferred</Badge>
    {/if}
  {/snippet}
</DataTable>

<style>
  .picker {
    margin-bottom: 10px;
  }
  .picker select {
    padding: 7px 9px;
    border: 1px solid var(--border, #ddd);
    border-radius: 6px;
    background: var(--bg, #fff);
    color: var(--fg, #222);
    min-width: 320px;
  }
</style>
