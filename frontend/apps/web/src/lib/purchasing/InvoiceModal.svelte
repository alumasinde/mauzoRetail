<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import type { PurchaseOrder, Supplier } from '@mauzoretail/types';
  import { Button, Modal, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';

  interface Props {
    open: boolean;
    branchId: string;
    suppliers: Supplier[];
    /** Approved/received orders for the optional PO link. */
    orders: PurchaseOrder[];
    onclose?: () => void;
    onsaved?: () => void;
  }
  let { open = $bindable(), branchId, suppliers, orders, onclose, onsaved }: Props = $props();

  let supplierId = $state('');
  let invoiceNo = $state('');
  let poId = $state('');
  let invoiceDate = $state('');
  let dueDate = $state('');
  let subtotal = $state('');
  let taxTotal = $state('');
  let total = $state('');
  let note = $state('');
  let saving = $state(false);

  $effect(() => {
    if (open) {
      supplierId = suppliers[0]?.id ?? '';
      invoiceNo = '';
      poId = '';
      invoiceDate = new Date().toISOString().slice(0, 10);
      dueDate = '';
      subtotal = '';
      taxTotal = '';
      total = '';
      note = '';
    }
  });

  async function save() {
    if (!supplierId || !invoiceNo || !invoiceDate || !total) {
      toast.error('Supplier, invoice number, date and total are required');
      return;
    }
    saving = true;
    try {
      await api.post('/api/v1/t/purchasing/invoices', {
        branch_id: branchId || undefined,
        supplier_id: supplierId,
        invoice_no: invoiceNo,
        po_id: poId || undefined,
        invoice_date: invoiceDate,
        due_date: dueDate || undefined,
        subtotal: subtotal || undefined,
        tax_total: taxTotal || undefined,
        total,
        note,
      });
      toast.success('Invoice recorded');
      open = false;
      onsaved?.();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Save failed');
    } finally {
      saving = false;
    }
  }
</script>

<Modal bind:open title="Record supplier invoice" locked={saving} {onclose}>
  <div class="grid2">
    <label class="f">
      <span>Supplier</span>
      <select bind:value={supplierId}>
        {#each suppliers as s (s.id)}<option value={s.id}>{s.name}</option>{/each}
      </select>
    </label>
    <label class="f">
      <span>Their invoice no.</span>
      <input bind:value={invoiceNo} placeholder="e.g. INV-1042" />
    </label>
  </div>
  <label class="f">
    <span>Linked order (optional)</span>
    <select bind:value={poId}>
      <option value="">— none —</option>
      {#each orders.filter((o) => !supplierId || o.supplier_id === supplierId) as o (o.id)}
        <option value={o.id}>{o.id.slice(-8)} · {o.supplier_name} · {o.total}</option>
      {/each}
    </select>
  </label>
  <div class="grid2">
    <label class="f">
      <span>Invoice date</span>
      <input type="date" bind:value={invoiceDate} />
    </label>
    <label class="f">
      <span>Due date</span>
      <input type="date" bind:value={dueDate} />
    </label>
  </div>
  <div class="grid3">
    <label class="f">
      <span>Subtotal</span>
      <input type="number" step="any" min="0" bind:value={subtotal} placeholder="= total" />
    </label>
    <label class="f">
      <span>Tax</span>
      <input type="number" step="any" min="0" bind:value={taxTotal} placeholder="0" />
    </label>
    <label class="f">
      <span>Total *</span>
      <input type="number" step="any" min="0" bind:value={total} />
    </label>
  </div>
  <label class="f">
    <span>Note</span>
    <input bind:value={note} placeholder="Optional" />
  </label>
  {#snippet footer()}
    <Button variant="ghost" onclick={() => (open = false)} disabled={saving}>Cancel</Button>
    <Button onclick={save} disabled={saving}>{saving ? 'Saving…' : 'Record'}</Button>
  {/snippet}
</Modal>

<style>
  .grid2 {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 10px;
    margin-bottom: 10px;
  }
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
    margin-bottom: 10px;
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
