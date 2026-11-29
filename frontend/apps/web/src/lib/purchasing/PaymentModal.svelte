<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import type { Supplier, SupplierInvoice } from '@mauzoretail/types';
  import { Button, Modal, Spinner, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';
  import { fmtMoney, num } from './util';

  const METHODS = ['cash', 'mpesa', 'bank', 'cheque', 'card', 'other'];

  interface Props {
    open: boolean;
    suppliers: Supplier[];
    /** Preselect a supplier (e.g. from a payable row). */
    supplierId?: string;
    onclose?: () => void;
    onsaved?: () => void;
  }
  let { open = $bindable(), suppliers, supplierId = '', onclose, onsaved }: Props = $props();

  let supId = $state('');
  let method = $state('cash');
  let amount = $state('');
  let reference = $state('');
  let note = $state('');
  let openInvoices = $state<SupplierInvoice[]>([]);
  let allocs = $state<Record<string, string>>({});
  let loadingInv = $state(false);
  let saving = $state(false);

  const allocated = $derived(Object.values(allocs).reduce((a, v) => a + (num(v) || 0), 0));

  $effect(() => {
    if (open) {
      supId = supplierId || suppliers[0]?.id || '';
      method = 'cash';
      amount = '';
      reference = '';
      note = '';
      allocs = {};
      void loadOpen(supId);
    }
  });

  async function loadOpen(id: string) {
    if (!id) {
      openInvoices = [];
      return;
    }
    loadingInv = true;
    try {
      openInvoices = await api.get<SupplierInvoice[]>(`/api/v1/t/purchasing/invoices/open?supplier_id=${id}`);
      allocs = {};
    } catch {
      openInvoices = [];
    } finally {
      loadingInv = false;
    }
  }

  async function save() {
    const allocations = Object.entries(allocs)
      .filter(([, v]) => num(v) > 0)
      .map(([invoice_id, v]) => ({ invoice_id, amount: v }));
    if (!supId || !amount || num(amount) <= 0) {
      toast.error('Supplier and amount are required');
      return;
    }
    if (allocated > num(amount)) {
      toast.error('Allocations exceed the payment amount');
      return;
    }
    saving = true;
    try {
      await api.post('/api/v1/t/purchasing/payments', {
        supplier_id: supId,
        method,
        amount,
        reference,
        note,
        allocations,
      });
      toast.success('Payment posted');
      open = false;
      onsaved?.();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Payment failed');
    } finally {
      saving = false;
    }
  }
</script>

<Modal bind:open title="Pay supplier" size="lg" locked={saving} {onclose}>
  <div class="grid2">
    <label class="f">
      <span>Supplier</span>
      <select bind:value={supId} onchange={() => loadOpen(supId)}>
        {#each suppliers as s (s.id)}<option value={s.id}>{s.name}</option>{/each}
      </select>
    </label>
    <label class="f">
      <span>Method</span>
      <select bind:value={method}>
        {#each METHODS as m (m)}<option value={m}>{m}</option>{/each}
      </select>
    </label>
  </div>
  <div class="grid2">
    <label class="f">
      <span>Amount (KES) *</span>
      <input type="number" step="any" min="0" bind:value={amount} />
    </label>
    <label class="f">
      <span>Reference</span>
      <input bind:value={reference} placeholder="M-Pesa code, cheque no…" />
    </label>
  </div>

  <p class="lbl">Apply to invoices — unallocated amount stays as an advance on the supplier.</p>
  {#if loadingInv}
    <Spinner />
  {:else if openInvoices.length === 0}
    <p class="none">No open invoices for this supplier.</p>
  {:else}
    <table class="grid">
      <thead>
        <tr>
          <th>Invoice</th><th>Due</th><th class="r">Total</th><th class="r">Balance</th><th>Allocate</th>
        </tr>
      </thead>
      <tbody>
        {#each openInvoices as inv (inv.id)}
          <tr>
            <td>{inv.invoice_no}</td>
            <td>{inv.due_date?.slice(0, 10) ?? '—'}</td>
            <td class="r">{fmtMoney(inv.total)}</td>
            <td class="r">{fmtMoney(inv.balance)}</td>
            <td><input type="number" min="0" step="any" bind:value={allocs[inv.id]} placeholder="0" /></td>
          </tr>
        {/each}
      </tbody>
    </table>
    <p class="sum">
      Allocating <strong>{fmtMoney(String(allocated))}</strong>
      {#if allocated > num(amount)}<span class="warn">— exceeds payment</span>{/if}
    </p>
  {/if}

  <label class="f">
    <span>Note</span>
    <input bind:value={note} placeholder="Optional" />
  </label>
  {#snippet footer()}
    <Button variant="ghost" onclick={() => (open = false)} disabled={saving}>Cancel</Button>
    <Button onclick={save} disabled={saving}>{saving ? 'Posting…' : 'Post payment'}</Button>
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
  .f span,
  .lbl {
    font-size: var(--text-xs, 11px);
    color: var(--color-text-muted, #777);
    text-transform: uppercase;
    letter-spacing: 0.04em;
    margin: 8px 0 6px;
  }
  .f select,
  .f input {
    padding: 7px 9px;
    border: 1px solid var(--border, #ddd);
    border-radius: 6px;
    background: var(--bg, #fff);
    color: var(--fg, #222);
  }
  .grid {
    width: 100%;
    border-collapse: collapse;
    margin-bottom: 6px;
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
    width: 110px;
    padding: 5px 7px;
    border: 1px solid var(--border, #ddd);
    border-radius: 6px;
  }
  .r {
    text-align: right;
    font-variant-numeric: tabular-nums;
  }
  .none,
  .sum {
    font-size: var(--text-sm, 13px);
    color: var(--color-text-muted, #777);
  }
  .warn {
    color: var(--color-danger, #c0392b);
  }
</style>
