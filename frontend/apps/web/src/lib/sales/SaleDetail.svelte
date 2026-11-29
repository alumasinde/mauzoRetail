<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import type { ReceiptResponse, Sale } from '@mauzoretail/types';
  import { Badge, Button, Modal, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';
  import { fmtDate, fmtMoney, tone } from '#lib/purchasing/util.ts';

  // Sale detail: head + lines + tenders + receipt preview + void action.
  interface Props {
    open: boolean;
    doc: Sale | null;
    canVoid: boolean;
    onclose?: () => void;
    onvoided?: () => void;
  }
  let { open = $bindable(), doc, canVoid, onclose, onvoided }: Props = $props();

  let full = $state<Sale | null>(null);
  let receipt = $state<ReceiptResponse | null>(null);
  let showReceipt = $state(false);
  let voidReason = $state('');
  let voiding = $state(false);

  $effect(() => {
    if (open && doc) {
      full = doc;
      receipt = null;
      showReceipt = false;
      voidReason = '';
      api
        .get<Sale>(`/api/v1/t/sales/${doc.id}`)
        .then((s) => (full = s))
        .catch(() => {});
    }
  });

  async function loadReceipt() {
    if (!full) return;
    try {
      receipt = await api.get<ReceiptResponse>(`/api/v1/t/sales/${full.id}/receipt`);
      showReceipt = true;
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Receipt failed');
    }
  }

  async function voidSale() {
    if (!full || !voidReason.trim()) {
      toast.error('A void reason is required');
      return;
    }
    voiding = true;
    try {
      await api.post(`/api/v1/t/sales/${full.id}/void`, { reason: voidReason });
      toast.success('Sale voided');
      open = false;
      onvoided?.();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Void failed');
    } finally {
      voiding = false;
    }
  }
</script>

<Modal bind:open title={full ? `Sale ${full.sale_no}` : 'Sale'} {onclose} size="lg">
  {#if full}
    <div class="head">
      <Badge tone={tone(full.status)}>{full.status.replace('_', ' ')}</Badge>
      <span>{full.branch} · {full.seller} · {fmtDate(full.completed_at ?? full.created_at)}</span>
      {#if full.customer}<span>· {full.customer}</span>{/if}
    </div>
    {#if full.void_reason}<div class="voidnote">Voided: {full.void_reason}</div>{/if}

    <table class="items">
      <thead>
        <tr><th>Item</th><th class="r">Qty</th><th class="r">Price</th><th class="r">Total</th></tr>
      </thead>
      <tbody>
        {#each full.items ?? [] as it, i (i)}
          <tr>
            <td>
              {it.description}{it.variant_name ? ` — ${it.variant_name}` : ''}
              {#if it.serials?.length}<div class="ser">{it.serials.join(', ')}</div>{/if}
            </td>
            <td class="r">{it.qty}</td>
            <td class="r">{fmtMoney(it.unit_price, full.currency)}</td>
            <td class="r">{fmtMoney(it.line_total, full.currency)}</td>
          </tr>
        {/each}
      </tbody>
    </table>

    <div class="sums">
      <div><span>Subtotal</span><strong>{fmtMoney(full.subtotal, full.currency)}</strong></div>
      {#if full.discount_total !== '0' && full.discount_total !== '0.00'}
        <div><span>Discount</span><strong>−{fmtMoney(full.discount_total, full.currency)}</strong></div>
      {/if}
      <div><span>VAT</span><strong>{fmtMoney(full.tax_total, full.currency)}</strong></div>
      <div class="grand"><span>Total</span><strong>{fmtMoney(full.total, full.currency)}</strong></div>
      <div><span>Paid</span><strong>{fmtMoney(full.amount_paid, full.currency)}</strong></div>
      {#if full.on_credit !== '0'}
        <div><span>On credit</span><strong>{fmtMoney(full.on_credit, full.currency)}</strong></div>
      {/if}
    </div>

    {#if (full.tenders ?? []).length > 0}
      <h4>Tenders</h4>
      {#each full.tenders ?? [] as t, i (i)}
        <div class="tender">
          {t.label} · {fmtMoney(t.amount, full.currency)}
          {#if t.reference}<span class="muted">({t.reference})</span>{/if}
        </div>
      {/each}
    {/if}

    {#if showReceipt && receipt}
      <pre class="paper">{receipt.text}</pre>
    {/if}

    {#if canVoid && ['completed', 'partially_paid', 'pending_payment'].includes(full.status)}
      <div class="voidrow">
        <input placeholder="Void reason" bind:value={voidReason} />
        <Button variant="ghost" onclick={voidSale} disabled={voiding}>
          {voiding ? 'Voiding…' : 'Void sale'}
        </Button>
      </div>
    {/if}
  {/if}

  {#snippet footer()}
    {#if full && !['draft', 'held', 'cancelled'].includes(full.status)}
      <Button variant="ghost" onclick={loadReceipt}>Receipt</Button>
    {/if}
    <Button variant="ghost" onclick={() => (open = false)}>Close</Button>
  {/snippet}
</Modal>

<style>
  .head {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
    margin-bottom: 10px;
    font-size: 0.9rem;
  }
  .voidnote {
    color: var(--danger, #b33131);
    font-size: 0.85rem;
    margin-bottom: 8px;
  }
  .items {
    width: 100%;
    border-collapse: collapse;
    font-size: 0.9rem;
  }
  .items th {
    text-align: left;
    font-weight: 600;
    font-size: 0.75rem;
    color: var(--muted, #6b7280);
    padding: 4px 0;
    border-bottom: 1px solid var(--border, #e3e5e8);
  }
  .items td {
    padding: 5px 0;
    border-bottom: 1px solid var(--border, #eef0f2);
    vertical-align: top;
  }
  .r {
    text-align: right;
  }
  .ser {
    font-size: 0.75rem;
    color: var(--muted, #6b7280);
  }
  .sums {
    margin: 10px 0;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }
  .sums > div {
    display: flex;
    justify-content: space-between;
    font-size: 0.9rem;
  }
  .sums .grand {
    font-size: 1.05rem;
    border-top: 1px dashed var(--border, #d4d7db);
    padding-top: 4px;
  }
  h4 {
    margin: 8px 0 4px;
    font-size: 0.85rem;
  }
  .tender {
    font-size: 0.9rem;
  }
  .muted {
    color: var(--muted, #6b7280);
  }
  .paper {
    font-family: 'Courier New', ui-monospace, monospace;
    font-size: 0.78rem;
    line-height: 1.25;
    background: #fffdf7;
    border: 1px dashed var(--border, #d4d7db);
    border-radius: 6px;
    padding: 10px;
    overflow-x: auto;
    white-space: pre;
    margin: 8px 0 0;
  }
  .voidrow {
    display: flex;
    gap: 8px;
    margin-top: 10px;
    border-top: 1px solid var(--border, #e3e5e8);
    padding-top: 10px;
  }
  .voidrow input {
    flex: 1;
    padding: 7px 9px;
    border: 1px solid var(--danger, #d64545);
    border-radius: 6px;
  }
</style>
