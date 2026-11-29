<script lang="ts">
  import { formatMoney } from '@mauzoretail/utils';
  import type { PosCategory, PosRuntime, ProductLite } from './runtime';

  // Browse grid: category chips filter, tiles grouped by category when "All"
  // is selected. Tapping a tile adds the product to the cart.
  interface Props {
    runtime: PosRuntime;
    onpick: (p: ProductLite) => void;
  }
  let { runtime, onpick }: Props = $props();

  let cats = $state<PosCategory[]>([]);
  let products = $state<ProductLite[]>([]);
  let selected = $state<string>('all');
  let loading = $state(true);
  let err = $state('');

  interface Section {
    key: string;
    name: string;
    items: ProductLite[];
  }

  const groups = $derived.by((): Section[] => {
    const byCat: Record<string, ProductLite[]> = {};
    const uncategorised: ProductLite[] = [];
    for (const p of products) {
      const key = p.category_id ?? '';
      if (!key) uncategorised.push(p);
      else (byCat[key] ??= []).push(p);
    }
    const sections = [...cats]
      .sort((a, b) => a.sort - b.sort || a.name.localeCompare(b.name))
      .map((c) => ({ key: c.id, name: c.name, items: byCat[c.id] ?? [] }))
      .filter((s) => s.items.length > 0);
    if (uncategorised.length > 0) sections.push({ key: '', name: 'Uncategorised', items: uncategorised });
    return sections;
  });

  const visible = $derived(selected === 'all' ? groups : groups.filter((g) => g.key === selected));
  const chips = $derived([...cats].sort((a, b) => a.sort - b.sort || a.name.localeCompare(b.name)));

  async function load() {
    loading = true;
    err = '';
    try {
      const b = await runtime.browseCatalog?.();
      cats = b?.categories ?? [];
      products = b?.products ?? [];
    } catch (e) {
      err = e instanceof Error ? e.message : 'Could not load products';
      products = [];
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    void load();
  });
</script>

<div class="browse">
  <div class="chips">
    <button class="chip" class:on={selected === 'all'} onclick={() => (selected = 'all')}>
      All <span class="n">{products.length}</span>
    </button>
    {#each chips as c (c.id)}
      {@const count = groups.find((g) => g.key === c.id)?.items.length ?? 0}
      {#if count > 0}
        <button
          class="chip"
          class:on={selected === c.id}
          onclick={() => (selected = selected === c.id ? 'all' : c.id)}
        >
          {c.name} <span class="n">{count}</span>
        </button>
      {/if}
    {/each}
  </div>

  <div class="grid">
    {#if loading}
      <div class="msg">Loading products…</div>
    {:else if err}
      <div class="msg err">{err} <button class="link" onclick={() => void load()}>Retry</button></div>
    {:else if visible.length === 0}
      <div class="msg">No sellable products yet.</div>
    {:else}
      {#each visible as section (section.key)}
        <section class="group">
          <h3>{section.name}</h3>
          <div class="tiles">
            {#each section.items as p (p.id)}
              <button class="tile" onclick={() => onpick(p)}>
                <span class="tname">{p.name}</span>
                <span class="tsku">{p.sku}</span>
                <span class="tprice">{formatMoney(p.price)}</span>
              </button>
            {/each}
          </div>
        </section>
      {/each}
    {/if}
  </div>
</div>

<style>
  .browse {
    display: flex;
    flex-direction: column;
    gap: var(--space-3, 0.75rem);
    flex: 1;
    min-height: 0;
  }
  .chips {
    display: flex;
    gap: 6px;
    overflow-x: auto;
    padding-bottom: 2px;
    flex-shrink: 0;
  }
  .chip {
    white-space: nowrap;
    padding: 0.45rem 0.8rem;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 999px;
    background: var(--panel, #fff);
    cursor: pointer;
    font-size: 0.85rem;
    font-weight: 500;
  }
  .chip.on {
    background: var(--primary, #0f7b45);
    border-color: var(--primary, #0f7b45);
    color: #fff;
  }
  .chip .n {
    opacity: 0.7;
    font-size: 0.75rem;
    margin-left: 2px;
  }
  .grid {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
  }
  .group h3 {
    margin: var(--space-3, 0.75rem) 0 var(--space-2, 0.5rem);
    font-size: 0.8rem;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: var(--muted, #6b7280);
  }
  .group:first-child h3 {
    margin-top: 0;
  }
  .tiles {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
    gap: var(--space-2, 0.5rem);
  }
  .tile {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 2px;
    min-height: 76px;
    padding: var(--space-3, 0.75rem);
    border: 1px solid var(--border, #e3e5e8);
    border-radius: 8px;
    background: var(--panel, #fff);
    cursor: pointer;
    text-align: left;
  }
  .tile:hover {
    border-color: var(--primary, #0f7b45);
  }
  .tile:active {
    background: var(--bg, #f0f2f4);
  }
  .tname {
    font-size: 0.9rem;
    font-weight: 500;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }
  .tsku {
    font-size: 0.72rem;
    color: var(--muted, #6b7280);
  }
  .tprice {
    margin-top: auto;
    font-size: 0.9rem;
    font-weight: 700;
    color: var(--primary, #0f7b45);
  }
  .msg {
    display: grid;
    place-items: center;
    min-height: 160px;
    color: var(--muted, #6b7280);
  }
  .msg.err {
    color: var(--danger, #b33131);
  }
  .link {
    border: none;
    background: none;
    color: var(--primary, #0f7b45);
    cursor: pointer;
    font-size: inherit;
    text-decoration: underline;
  }
</style>
