<script lang="ts">
  import { formatMoney } from '@mauzoretail/utils';
  import type { PosRuntime, ReceiptResponse, Sale } from './runtime';

  // Post-sale receipt: server-rendered text (receiptfmt) for both the screen
  // preview and the surface's print channel (browser window.print / ESC-POS).
  interface Props {
    runtime: PosRuntime;
    sale: Sale;
    ondone: () => void;
  }
  let { runtime, sale, ondone }: Props = $props();

  let receipt = $state<ReceiptResponse | null>(null);
  let err = $state('');

  async function load() {
    if (!runtime.receipt) return;
    try {
      receipt = await runtime.receipt(sale.id);
    } catch (e) {
      err = e instanceof Error ? e.message : 'Receipt failed to load';
    }
  }

  async function print() {
    try {
      await runtime.print({ kind: 'receipt' });
    } catch (e) {
      err = e instanceof Error ? e.message : 'Print failed';
    }
  }

  $effect(() => {
    void load();
  });
</script>

<div class="done">
  <div class="card">
    <h2>Sale {sale.sale_no} complete</h2>
    <div class="sums">
      <div><span>Total</span><strong>{formatMoney(sale.total)}</strong></div>
      <div><span>Paid</span><strong>{formatMoney(sale.amount_paid)}</strong></div>
      {#if sale.change && sale.change !== '0' && sale.change !== '0.00'}
        <div class="chg"><span>Change</span><strong>{formatMoney(sale.change)}</strong></div>
      {/if}
      {#if sale.on_credit && sale.on_credit !== '0'}
        <div><span>On credit</span><strong>{formatMoney(sale.on_credit)}</strong></div>
      {/if}
    </div>
    {#if receipt}
      <pre class="paper" style:max-width="{receipt.width + 4}ch">{receipt.text}</pre>
    {:else if err}
      <div class="err">{err}</div>
    {/if}
    <div class="actions">
      <button class="ghost" onclick={print}>Print receipt</button>
      <button class="primary" onclick={ondone}>New sale</button>
    </div>
  </div>
</div>

<style>
  .done {
    display: grid;
    place-items: center;
    padding: var(--space-4, 1rem);
  }
  .card {
    background: var(--panel, #fff);
    border: 1px solid var(--border, #e3e5e8);
    border-radius: 10px;
    padding: var(--space-5, 1.25rem);
    display: flex;
    flex-direction: column;
    gap: var(--space-3, 0.75rem);
    max-width: 560px;
    width: 100%;
  }
  h2 {
    margin: 0;
    font-size: 1.1rem;
  }
  .sums > div {
    display: flex;
    justify-content: space-between;
    font-size: 0.95rem;
  }
  .sums .chg strong {
    color: var(--primary, #0f7b45);
    font-size: 1.2rem;
  }
  .paper {
    font-family: 'Courier New', ui-monospace, monospace;
    font-size: 0.8rem;
    line-height: 1.25;
    background: #fffdf7;
    border: 1px dashed var(--border, #d4d7db);
    border-radius: 6px;
    padding: var(--space-3, 0.75rem);
    overflow-x: auto;
    white-space: pre;
    margin: 0;
  }
  .actions {
    display: flex;
    gap: var(--space-3, 0.75rem);
    justify-content: flex-end;
  }
  .primary {
    padding: 0.7rem 1.2rem;
    background: var(--primary, #0f7b45);
    color: #fff;
    border: none;
    border-radius: 8px;
    font-weight: 600;
    cursor: pointer;
  }
  .ghost {
    padding: 0.7rem 1rem;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 8px;
    background: var(--panel, #fff);
    cursor: pointer;
  }
  .err {
    color: var(--danger, #b33131);
    font-size: 0.85rem;
  }
</style>
