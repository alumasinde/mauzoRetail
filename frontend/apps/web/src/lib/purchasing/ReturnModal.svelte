<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import type { Branch, Product, StockLocation, Supplier } from '@mauzoretail/types';
  import { Button, Modal, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';
  import CostLines, { type CostLine } from './CostLines.svelte';

  const REASONS = ['damaged', 'wrong_item', 'expired', 'over_delivered', 'quality', 'other'];

  interface Props {
    open: boolean;
    branches: Branch[];
    suppliers: Supplier[];
    products: Product[];
    onclose?: () => void;
    onsaved?: () => void;
  }
  let { open = $bindable(), branches, suppliers, products, onclose, onsaved }: Props = $props();
  let branchId = $state('');

  let supplierId = $state('');
  let reason = $state('damaged');
  let locationId = $state('');
  let note = $state('');
  let lines = $state<CostLine[]>([]);
  let locations = $state<StockLocation[]>([]);
  let saving = $state(false);

  $effect(() => {
    if (open) {
      branchId = branches[0]?.id ?? '';
      supplierId = suppliers[0]?.id ?? '';
      reason = 'damaged';
      void loadLocations(branchId);
      note = '';
      lines = [{ product_id: '', qty: '', unit_cost: '' }];
    }
  });

  async function loadLocations(id: string) {
    try {
      locations = await api.get<StockLocation[]>(`/api/v1/t/inventory/locations?branch_id=${id}`);
      locationId = locations.find((l) => l.is_default)?.id ?? locations[0]?.id ?? '';
    } catch {
      locations = [];
    }
  }

  async function save() {
    const items = lines
      .filter((l) => l.product_id && l.qty)
      .map((l) => ({
        product_id: l.product_id,
        qty: l.qty,
        unit_cost: l.unit_cost || '0',
        location_id: locationId || undefined,
      }));
    if (!supplierId || items.length === 0) {
      toast.error('Choose a supplier and at least one item');
      return;
    }
    saving = true;
    try {
      await api.post('/api/v1/t/purchasing/returns', {
        branch_id: branchId,
        supplier_id: supplierId,
        reason,
        note,
        items,
      });
      toast.success('Return posted — stock reduced, credit note issued');
      open = false;
      onsaved?.();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Return failed');
    } finally {
      saving = false;
    }
  }
</script>

<Modal bind:open title="Return goods to supplier" size="lg" locked={saving} {onclose}>
  <div class="grid3">
    <label class="f">
      <span>Branch</span>
      <select bind:value={branchId} onchange={() => loadLocations(branchId)}>
        {#each branches as b (b.id)}<option value={b.id}>{b.name}</option>{/each}
      </select>
    </label>
    <label class="f">
      <span>Supplier</span>
      <select bind:value={supplierId}>
        {#each suppliers as s (s.id)}<option value={s.id}>{s.name}</option>{/each}
      </select>
    </label>
    <label class="f">
      <span>Reason</span>
      <select bind:value={reason}>
        {#each REASONS as r (r)}<option value={r}>{r.replace('_', ' ')}</option>{/each}
      </select>
    </label>
    <label class="f">
      <span>From location</span>
      <select bind:value={locationId}>
        {#each locations as l (l.id)}<option value={l.id}>{l.name}</option>{/each}
      </select>
    </label>
  </div>
  <CostLines bind:lines {products} />
  <label class="f">
    <span>Note</span>
    <input bind:value={note} placeholder="Optional" />
  </label>
  {#snippet footer()}
    <Button variant="ghost" onclick={() => (open = false)} disabled={saving}>Cancel</Button>
    <Button onclick={save} disabled={saving}>{saving ? 'Posting…' : 'Post return'}</Button>
  {/snippet}
</Modal>

<style>
  .grid3 {
    display: grid;
    grid-template-columns: 1fr 1fr 1fr;
    gap: 10px;
    margin-bottom: 10px;
  }
  .f {
    display: flex;
    flex-direction: column;
    gap: 4px;
    margin-top: 10px;
  }
  .grid3 .f {
    margin-top: 0;
  }
  .f span {
    font-size: var(--text-xs, 11px);
    color: var(--color-text-muted, #777);
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }
  .f select,
  .f input {
    padding: 7px 9px;
    border: 1px solid var(--border, #ddd);
    border-radius: 6px;
    background: var(--bg, #fff);
    color: var(--fg, #222);
  }
</style>
