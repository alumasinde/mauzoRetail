<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import type { Branch, Product, PurchaseOrder, Supplier } from '@mauzoretail/types';
  import { Button, Modal, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';
  import CostLines, { type CostLine } from './CostLines.svelte';

  interface Props {
    open: boolean;
    branches: Branch[];
    suppliers: Supplier[];
    products: Product[];
    /** Set for editing a draft order. */
    doc?: PurchaseOrder | null;
    onclose?: () => void;
    onsaved?: () => void;
  }
  let { open = $bindable(), branches, suppliers, products, doc = null, onclose, onsaved }: Props = $props();
  let branchId = $state('');

  let supplierId = $state('');
  let reference = $state('');
  let expected = $state('');
  let note = $state('');
  let lines = $state<CostLine[]>([]);
  let saving = $state(false);

  $effect(() => {
    if (open) {
      branchId = doc?.branch_id ?? branches[0]?.id ?? '';
      supplierId = doc?.supplier_id ?? suppliers[0]?.id ?? '';
      reference = doc?.reference ?? '';
      expected = doc?.expected_date?.slice(0, 10) ?? '';
      note = doc?.note ?? '';
      lines = doc?.items.map((i) => ({
        product_id: i.product_id,
        qty: i.qty_ordered ?? '',
        unit_cost: i.unit_cost ?? '',
        tax_rate: i.tax_rate ?? '',
      })) ?? [{ product_id: '', qty: '', unit_cost: '', tax_rate: '' }];
    }
  });

  async function save() {
    const items = lines
      .filter((l) => l.product_id && l.qty)
      .map((l) => ({
        product_id: l.product_id,
        qty: l.qty,
        unit_cost: l.unit_cost || '0',
        tax_rate: l.tax_rate || undefined,
      }));
    if (!supplierId || items.length === 0) {
      toast.error('Choose a supplier and at least one item');
      return;
    }
    saving = true;
    try {
      const body = {
        branch_id: branchId,
        supplier_id: supplierId,
        reference,
        expected_date: expected || undefined,
        note,
        items,
      };
      if (doc) await api.put(`/api/v1/t/purchasing/orders/${doc.id}`, body);
      else await api.post('/api/v1/t/purchasing/orders', body);
      toast.success(doc ? 'Order updated' : 'Order created');
      open = false;
      onsaved?.();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Save failed');
    } finally {
      saving = false;
    }
  }
</script>

<Modal
  bind:open
  title={doc ? 'Edit purchase order' : 'New purchase order'}
  size="lg"
  locked={saving}
  {onclose}
>
  <div class="grid2">
    <label class="f">
      <span>Branch</span>
      <select bind:value={branchId}>
        {#each branches as b (b.id)}<option value={b.id}>{b.name}</option>{/each}
      </select>
    </label>
    <label class="f">
      <span>Supplier</span>
      <select bind:value={supplierId}>
        {#each suppliers as s (s.id)}<option value={s.id}>{s.name}</option>{/each}
      </select>
    </label>
  </div>
  <label class="f">
    <span>Expected date</span>
    <input type="date" bind:value={expected} />
  </label>
  <div class="grid2">
    <label class="f">
      <span>Our reference</span>
      <input bind:value={reference} placeholder="Optional" />
    </label>
    <label class="f">
      <span>Note</span>
      <input bind:value={note} placeholder="Optional" />
    </label>
  </div>
  <CostLines bind:lines {products} tax />
  {#snippet footer()}
    <Button variant="ghost" onclick={() => (open = false)} disabled={saving}>Cancel</Button>
    <Button onclick={save} disabled={saving}>{saving ? 'Saving…' : 'Save'}</Button>
  {/snippet}
</Modal>

<style>
  .grid2 {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 10px;
    margin-bottom: 10px;
  }
  .f {
    display: flex;
    flex-direction: column;
    gap: 4px;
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
