<script lang="ts">
  import { formatMoney } from '@mauzoretail/utils';
  import type { ProductLite, PosRuntime, ScanResult } from './runtime';

  // Scan bar + product search: Enter resolves exact codes via runtime.scan
  // (barcode / scale label / SKU / serial); typing searches the catalogue.
  interface Props {
    runtime: PosRuntime;
    onscan: (r: ScanResult) => void;
    onpick?: (p: ProductLite) => void;
  }
  let { runtime, onscan, onpick }: Props = $props();

  let q = $state('');
  let results = $state<ProductLite[]>([]);
  let searching = $state(false);
  let err = $state('');
  let timer: ReturnType<typeof setTimeout> | undefined;

  async function submit() {
    const code = q.trim();
    if (!code) return;
    err = '';
    try {
      const hit = await runtime.scan(code);
      if (hit) {
        onscan(hit);
        q = '';
        results = [];
      } else {
        err = `No match for “${code}”`;
      }
    } catch (e) {
      err = e instanceof Error ? e.message : 'Scan failed';
    }
  }

  function oninput() {
    clearTimeout(timer);
    const term = q.trim();
    if (term.length < 2) {
      results = [];
      return;
    }
    timer = setTimeout(async () => {
      searching = true;
      try {
        results = await runtime.searchProducts(term);
      } catch {
        results = [];
      } finally {
        searching = false;
      }
    }, 250);
  }

  function pick(p: ProductLite) {
    if (onpick) onpick(p);
    else
      onscan({
        source: 'sku',
        product: { id: p.id, sku: p.sku, name: p.name, price: p.price, tracking_mode: p.tracking_mode },
        quantity: '1',
        price: p.price,
      });
    q = '';
    results = [];
  }
</script>

<div class="scan">
  <input
    class="code"
    placeholder="Scan barcode / type SKU or serial, or search…"
    bind:value={q}
    {oninput}
    onkeydown={(e) => e.key === 'Enter' && submit()}
  />
  {#if err}<div class="err">{err}</div>{/if}
  {#if results.length > 0}
    <div class="results">
      {#each results as p (p.id)}
        <button class="row" onclick={() => pick(p)}>
          <span class="name">{p.name}</span>
          <span class="sku">{p.sku}</span>
          <span class="price">{formatMoney(p.price)}</span>
        </button>
      {/each}
    </div>
  {:else if searching}
    <div class="hint">Searching…</div>
  {/if}
</div>

<style>
  .scan {
    position: relative;
  }
  .code {
    width: 100%;
    padding: 0.8rem 1rem;
    font-size: 1.05rem;
    border: 2px solid var(--primary, #0f7b45);
    border-radius: 8px;
    background: var(--panel, #fff);
    box-sizing: border-box;
  }
  .code:focus {
    outline: none;
    border-color: var(--primary, #0f7b45);
  }
  .err {
    margin-top: 4px;
    color: var(--danger, #b33131);
    font-size: 0.85rem;
  }
  .results {
    position: absolute;
    top: calc(100% + 4px);
    left: 0;
    right: 0;
    background: var(--panel, #fff);
    border: 1px solid var(--border, #e3e5e8);
    border-radius: 8px;
    box-shadow: 0 8px 24px rgb(0 0 0 / 0.12);
    max-height: 320px;
    overflow-y: auto;
    z-index: 20;
  }
  .row {
    display: grid;
    grid-template-columns: 1fr auto auto;
    gap: var(--space-3, 0.75rem);
    width: 100%;
    text-align: left;
    padding: 0.6rem 0.9rem;
    border: none;
    border-bottom: 1px solid var(--border, #e3e5e8);
    background: none;
    cursor: pointer;
    font-size: 0.95rem;
  }
  .row:hover {
    background: var(--bg, #f6f7f8);
  }
  .name {
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .sku {
    color: var(--muted, #6b7280);
    font-size: 0.8rem;
  }
  .price {
    font-weight: 600;
  }
  .hint {
    position: absolute;
    top: calc(100% + 4px);
    padding: 0.6rem 0.9rem;
    color: var(--muted, #6b7280);
    font-size: 0.85rem;
  }
</style>
