<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import type { Supplier, SupplierCreditNote, SupplierInvoice } from '@mauzoretail/types';
  import { Button, Modal, Spinner, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';
  import { fmtMoney, num } from './util';

  interface Props {
    open: boolean;
    suppliers: Supplier[];
    mode: 'create' | 'apply';
    /** For apply mode. */
    note_doc?: SupplierCreditNote | null;
    onclose?: () => void;
    onsaved?: () => void;
  }
  let { open = $bindable(), suppliers, mode, note_doc = null, onclose, onsaved }: Props = $props();

  let supplierId = $state('');
  let amount = $state('');
  let reason = $state('');
  let note = $state('');
  let openInvoices = $state<SupplierInvoice[]>([]);
  let allocs = $state<Record<string, string>>({});
  let loadingInv = $state(false);
  let saving = $state(false);

  const remaining = $derived(note_doc ? num(note_doc.amount) - num(note_doc.amount_used) : 0);

  $effect(() => {
    if (open) {
      supplierId = note_doc?.supplier_id ?? suppliers[0]?.id ?? '';
      amount = '';
      reason = '';
      note = '';
      allocs = {};
      if (mode === 'apply' && supplierId) void loadOpen(supplierId);
    }
  });

  async function loadOpen(id: string) {
    loadingInv = true;
    try {
      openInvoices = await api.get<SupplierInvoice[]>(`/api/v1/t/purchasing/invoices/open?supplier_id=${id}`);
    } catch {
      openInvoices = [];
    } finally {
      loadingInv = false;
    }
  }

  async function save() {
    if (mode === 'create') {
      if (!supplierId || !amount || num(amount) <= 0 || !reason) {
        toast.error('Supplier, amount and reason are required');
        return;
      }
      saving = true;
      try {
        await api.post('/api/v1/t/purchasing/credit-notes', {
          supplier_id: supplierId,
          amount,
          reason,
          note,
        });
        toast.success('Credit note recorded');
        open = false;
        onsaved?.();
      } catch (e) {
        toast.error(e instanceof ApiError ? e.message : 'Save failed');
      } finally {
        saving = false;
      }
      return;
    }
    // apply
    const allocations = Object.entries(allocs)
      .filter(([, v]) => num(v) > 0)
      .map(([invoice_id, v]) => ({ invoice_id, amount: v }));
    if (allocations.length === 0) {
      toast.error('Allocate at least one amount');
      return;
    }
    saving = true;
    try {
      await api.post(`/api/v1/t/purchasing/credit-notes/${note_doc!.id}/apply`, { allocations });
      toast.success('Credit applied');
      open = false;
      onsaved?.();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Apply failed');
    } finally {
      saving = false;
    }
  }
</script>

<Modal
  bind:open
  title={mode === 'create' ? 'New supplier credit note' : 'Apply credit note'}
  locked={saving}
  {onclose}
>
  {#if mode === 'create'}
    <div class="grid2">
      <label class="f">
        <span>Supplier</span>
        <select bind:value={supplierId}>
          {#each suppliers as s (s.id)}<option value={s.id}>{s.name}</option>{/each}
        </select>
      </label>
      <label class="f">
        <span>Amount (KES) *</span>
        <input type="number" step="any" min="0" bind:value={amount} />
      </label>
    </div>
    <label class="f">
      <span>Reason *</span>
      <input bind:value={reason} placeholder="Rebate, overbilling, damaged goods…" />
    </label>
    <label class="f">
      <span>Note</span>
      <input bind:value={note} placeholder="Optional" />
    </label>
  {:else}
    <p class="meta">
      Applying <strong>{note_doc?.reason}</strong> — {fmtMoney(String(remaining))} remaining.
    </p>
    {#if loadingInv}
      <Spinner />
    {:else if openInvoices.length === 0}
      <p class="none">No open invoices for this supplier.</p>
    {:else}
      <table class="grid">
        <thead>
          <tr><th>Invoice</th><th>Due</th><th class="r">Balance</th><th>Apply</th></tr>
        </thead>
        <tbody>
          {#each openInvoices as inv (inv.id)}
            <tr>
              <td>{inv.invoice_no}</td>
              <td>{inv.due_date?.slice(0, 10) ?? '—'}</td>
              <td class="r">{fmtMoney(inv.balance)}</td>
              <td><input type="number" min="0" step="any" bind:value={allocs[inv.id]} placeholder="0" /></td>
            </tr>
          {/each}
        </tbody>
      </table>
    {/if}
  {/if}
  {#snippet footer()}
    <Button variant="ghost" onclick={() => (open = false)} disabled={saving}>Cancel</Button>
    <Button onclick={save} disabled={saving}>
      {saving ? 'Saving…' : mode === 'create' ? 'Record' : 'Apply'}
    </Button>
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
  .grid {
    width: 100%;
    border-collapse: collapse;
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
  .meta,
  .none {
    font-size: var(--text-sm, 13px);
    color: var(--color-text-muted, #777);
    margin: 0 0 10px;
  }
</style>
