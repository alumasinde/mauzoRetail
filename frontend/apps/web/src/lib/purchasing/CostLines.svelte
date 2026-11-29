<script lang="ts">
  import type { Product } from '@mauzoretail/types';
  import { Button, Icon } from '@mauzoretail/ui';

  export interface CostLine {
    product_id: string;
    qty: string;
    unit_cost: string;
    tax_rate?: string;
  }
  interface Props {
    products: Product[];
    lines: CostLine[];
    /** Show the tax-rate column (POs). */
    tax?: boolean;
  }
  let { products, lines = $bindable(), tax = false }: Props = $props();

  const cols = $derived(`1fr 90px 100px ${tax ? '70px' : ''} 32px`);
</script>

<div class="lines">
  {#each lines as l, i (i)}
    <div class="line" style="grid-template-columns: {cols}">
      <select bind:value={l.product_id}>
        <option value="">Product…</option>
        {#each products as p (p.id)}<option value={p.id}>{p.name} ({p.sku})</option>{/each}
      </select>
      <input type="number" step="any" min="0" placeholder="Qty" title="Qty" bind:value={l.qty} />
      <input
        type="number"
        step="any"
        min="0"
        placeholder="Unit cost"
        title="Unit cost"
        bind:value={l.unit_cost}
      />
      {#if tax}
        <input type="number" step="any" min="0" placeholder="Tax %" title="Tax %" bind:value={l.tax_rate} />
      {/if}
      <Button variant="ghost" size="sm" onclick={() => (lines = lines.filter((_, j) => j !== i))}>
        <Icon name="x" size={13} />
      </Button>
    </div>
  {/each}
  <Button
    variant="ghost"
    size="sm"
    onclick={() => (lines = [...lines, { product_id: '', qty: '', unit_cost: '', tax_rate: '' }])}
  >
    + Add line
  </Button>
</div>

<style>
  .lines {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .line {
    display: grid;
    gap: 6px;
    align-items: center;
  }
  .line select,
  .line input {
    padding: 6px 8px;
    border: 1px solid var(--border, #ddd);
    border-radius: 6px;
    background: var(--bg, #fff);
    color: var(--fg, #222);
    min-width: 0;
  }
</style>
