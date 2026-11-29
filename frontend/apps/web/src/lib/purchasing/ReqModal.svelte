<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import type { Branch, Product } from '@mauzoretail/types';
  import { Button, Icon, Modal, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';

  interface ReqLine {
    product_id: string;
    qty: string;
    note: string;
  }
  interface Props {
    open: boolean;
    branches: Branch[];
    products: Product[];
    onsaved?: () => void;
  }
  let { open = $bindable(), branches, products, onsaved }: Props = $props();

  let branchId = $state('');
  let neededBy = $state('');
  let note = $state('');
  let lines = $state<ReqLine[]>([]);
  let saving = $state(false);

  $effect(() => {
    if (open) {
      branchId = branches[0]?.id ?? '';
      neededBy = '';
      note = '';
      lines = [{ product_id: '', qty: '', note: '' }];
    }
  });

  async function save() {
    const items = lines
      .filter((l) => l.product_id && l.qty)
      .map((l) => ({ product_id: l.product_id, qty: l.qty, note: l.note || undefined }));
    if (items.length === 0) {
      toast.error('Add at least one item');
      return;
    }
    saving = true;
    try {
      await api.post('/api/v1/t/purchasing/requisitions', {
        branch_id: branchId,
        needed_by: neededBy || undefined,
        note,
        items,
      });
      toast.success('Requisition drafted — submit it for approval');
      open = false;
      onsaved?.();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Save failed');
    } finally {
      saving = false;
    }
  }
</script>

<Modal bind:open title="New requisition" size="lg" locked={saving}>
  <div class="grid2">
    <label class="f">
      <span>Branch</span>
      <select bind:value={branchId}>
        {#each branches as b (b.id)}<option value={b.id}>{b.name}</option>{/each}
      </select>
    </label>
    <label class="f">
      <span>Needed by</span>
      <input type="date" bind:value={neededBy} />
    </label>
  </div>
  <label class="f">
    <span>Note</span>
    <input bind:value={note} placeholder="Optional" />
  </label>

  <div class="lines">
    {#each lines as l, i (i)}
      <div class="line">
        <select bind:value={l.product_id}>
          <option value="">Product…</option>
          {#each products as p (p.id)}<option value={p.id}>{p.name} ({p.sku})</option>{/each}
        </select>
        <input type="number" step="any" min="0" placeholder="Qty" title="Qty" bind:value={l.qty} />
        <input placeholder="Line note" title="Line note" bind:value={l.note} />
        <Button variant="ghost" size="sm" onclick={() => (lines = lines.filter((_, j) => j !== i))}>
          <Icon name="x" size={13} />
        </Button>
      </div>
    {/each}
    <Button
      variant="ghost"
      size="sm"
      onclick={() => (lines = [...lines, { product_id: '', qty: '', note: '' }])}
    >
      + Add line
    </Button>
  </div>

  {#snippet footer()}
    <Button variant="ghost" onclick={() => (open = false)} disabled={saving}>Cancel</Button>
    <Button onclick={save} disabled={saving}>{saving ? 'Saving…' : 'Save draft'}</Button>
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
  .f input,
  .line select,
  .line input {
    padding: 7px 9px;
    border: 1px solid var(--border, #ddd);
    border-radius: 6px;
    background: var(--bg, #fff);
    color: var(--fg, #222);
    min-width: 0;
  }
  .lines {
    display: flex;
    flex-direction: column;
    gap: 8px;
    margin-top: 10px;
  }
  .line {
    display: grid;
    grid-template-columns: 1fr 90px 1fr 32px;
    gap: 6px;
    align-items: center;
  }
</style>
