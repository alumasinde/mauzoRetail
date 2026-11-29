<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import type { PurchaseOrder, StockLocation } from '@mauzoretail/types';
  import { Button, Modal, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';
  import { num } from './util';

  interface Line {
    po_item_id: string;
    label: string;
    outstanding: number;
    qty: string;
    qty_rejected: string;
    rejection_reason: string;
  }
  interface Props {
    open: boolean;
    po: PurchaseOrder | null;
    onclose?: () => void;
    onsaved?: () => void;
  }
  let { open = $bindable(), po, onclose, onsaved }: Props = $props();

  let deliveryNote = $state('');
  let note = $state('');
  let locationId = $state('');
  let rows = $state<Line[]>([]);
  let locations = $state<StockLocation[]>([]);
  let saving = $state(false);

  $effect(() => {
    if (open && po) {
      deliveryNote = '';
      note = '';
      void loadLocations(po.branch_id);
      rows = po.items
        .filter((i) => num(i.qty_ordered) - num(i.qty_received) > 0)
        .map((i) => ({
          po_item_id: i.id ?? '',
          label: i.product_name + (i.variant_name ? ` — ${i.variant_name}` : ''),
          outstanding: num(i.qty_ordered) - num(i.qty_received),
          qty: String(num(i.qty_ordered) - num(i.qty_received)),
          qty_rejected: '',
          rejection_reason: '',
        }));
    }
  });

  async function loadLocations(branchId: string) {
    try {
      locations = await api.get<StockLocation[]>(`/api/v1/t/inventory/locations?branch_id=${branchId}`);
      locationId = locations.find((l) => l.is_default)?.id ?? locations[0]?.id ?? '';
    } catch {
      locations = [];
    }
  }

  async function save() {
    const items = rows
      .filter((r) => num(r.qty) > 0 || num(r.qty_rejected) > 0)
      .map((r) => ({
        po_item_id: r.po_item_id,
        qty: r.qty,
        qty_rejected: r.qty_rejected || undefined,
        rejection_reason: r.qty_rejected ? r.rejection_reason : undefined,
        location_id: locationId || undefined,
      }));
    if (!po || items.length === 0) {
      toast.error('Nothing to receive');
      return;
    }
    saving = true;
    try {
      await api.post('/api/v1/t/purchasing/receipts', {
        po_id: po.id,
        delivery_note: deliveryNote,
        note,
        items,
      });
      toast.success('Receipt posted');
      open = false;
      onsaved?.();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Receipt failed');
    } finally {
      saving = false;
    }
  }
</script>

<Modal bind:open title="Receive goods (GRN)" size="lg" locked={saving} {onclose}>
  {#if po}
    <p class="meta">
      Order for <strong>{po.supplier_name}</strong> — accept what arrived; rejected quantities stay on the discrepancy
      trail and never enter stock.
    </p>
    <table class="grid">
      <thead>
        <tr><th>Item</th><th class="r">Due</th><th>Accepted</th><th>Rejected</th><th>Reason</th></tr>
      </thead>
      <tbody>
        {#each rows as r (r.po_item_id)}
          <tr>
            <td>{r.label}</td>
            <td class="r">{r.outstanding}</td>
            <td><input type="number" min="0" step="any" bind:value={r.qty} /></td>
            <td><input type="number" min="0" step="any" bind:value={r.qty_rejected} /></td>
            <td>
              <input
                bind:value={r.rejection_reason}
                placeholder={num(r.qty_rejected) > 0 ? 'Required' : '—'}
              />
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
    <div class="grid3">
      <label class="f">
        <span>Into location</span>
        <select bind:value={locationId}>
          {#each locations as l (l.id)}<option value={l.id}>{l.name}</option>{/each}
        </select>
      </label>
      <label class="f">
        <span>Delivery note no.</span>
        <input bind:value={deliveryNote} placeholder="Optional" />
      </label>
      <label class="f">
        <span>Note</span>
        <input bind:value={note} placeholder="Optional" />
      </label>
    </div>
  {/if}
  {#snippet footer()}
    <Button variant="ghost" onclick={() => (open = false)} disabled={saving}>Cancel</Button>
    <Button onclick={save} disabled={saving}>{saving ? 'Posting…' : 'Post receipt'}</Button>
  {/snippet}
</Modal>

<style>
  .meta {
    margin: 0 0 10px;
    font-size: var(--text-sm, 13px);
    color: var(--color-text-muted, #777);
  }
  .grid {
    width: 100%;
    border-collapse: collapse;
    margin-bottom: 12px;
  }
  .grid th {
    text-align: left;
    font-size: var(--text-xs, 11px);
    color: var(--color-text-muted, #777);
    padding: 4px 6px;
    border-bottom: 1px solid var(--color-border, #ddd);
  }
  .grid td {
    padding: 4px 6px;
    border-bottom: 1px solid var(--color-border, #eee);
  }
  .grid input {
    width: 100%;
    padding: 5px 7px;
    border: 1px solid var(--border, #ddd);
    border-radius: 6px;
    box-sizing: border-box;
  }
  .r {
    text-align: right;
    font-variant-numeric: tabular-nums;
  }
  .grid3 {
    display: grid;
    grid-template-columns: 1fr 1fr 1fr;
    gap: 10px;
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
