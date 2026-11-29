<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import type { CustomerGroup, GroupPriceRow, Product } from '@mauzoretail/types';
  import { Button, Modal, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';
  import { fmtMoney } from '#lib/purchasing/util.ts';

  // Group price-list editor: rows are product-level tier prices; a row wins
  // over the catalog price for members of the group at checkout (ADR 0006).
  interface Props {
    open: boolean;
    group: CustomerGroup | null;
    onclose?: () => void;
    onsaved?: () => void;
  }
  let { open = $bindable(), group = null, onclose, onsaved }: Props = $props();

  interface Row {
    product_id: string;
    product_name: string;
    sku: string;
    price: string;
  }

  let rows = $state<Row[]>([]);
  let q = $state('');
  let results = $state<Product[]>([]);
  let loading = $state(false);
  let saving = $state(false);
  let debounce: ReturnType<typeof setTimeout> | undefined;

  $effect(() => {
    if (open && group) {
      rows = [];
      q = '';
      results = [];
      loading = true;
      api
        .get<GroupPriceRow[]>(`/api/v1/t/customers/groups/${group.id}/prices`)
        .then((rs) => {
          rows = rs.map((r) => ({
            product_id: r.product_id,
            product_name: r.product_name ?? r.product_id,
            sku: r.sku ?? '',
            price: r.price,
          }));
        })
        .catch((e) => toast.error(e instanceof ApiError ? e.message : 'Load failed'))
        .finally(() => (loading = false));
    }
  });

  function search() {
    if (debounce) clearTimeout(debounce);
    const term = q.trim();
    if (term.length < 2) {
      results = [];
      return;
    }
    debounce = setTimeout(async () => {
      try {
        results = await api.get<Product[]>('/api/v1/t/catalog/products', {
          query: { q: term, status: 'active', per_page: 8 },
        });
      } catch {
        results = [];
      }
    }, 250);
  }

  function add(p: Product) {
    if (rows.some((r) => r.product_id === p.id)) {
      toast.error('Already on the list');
      return;
    }
    rows = [...rows, { product_id: p.id, product_name: p.name, sku: p.sku, price: p.price }];
    q = '';
    results = [];
  }

  async function save() {
    if (!group) return;
    const bad = rows.findIndex((r) => !r.price || Number(r.price) <= 0);
    if (bad >= 0) {
      toast.error(`Row ${bad + 1}: price must be positive`);
      return;
    }
    saving = true;
    try {
      await api.put(
        `/api/v1/t/customers/groups/${group.id}/prices`,
        rows.map((r) => ({ product_id: r.product_id, price: r.price })),
      );
      toast.success('Price list saved');
      open = false;
      onsaved?.();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Save failed');
    } finally {
      saving = false;
    }
  }
</script>

<Modal bind:open title={`Price list — ${group?.name ?? ''}`} {onclose} size="lg">
  <input class="search" placeholder="Search products to add…" bind:value={q} oninput={search} />
  {#if results.length > 0}
    <div class="results">
      {#each results as p (p.id)}
        <button class="result" onclick={() => add(p)}>
          <span>{p.name}</span>
          <span class="muted">{p.sku} · {fmtMoney(p.price)}</span>
        </button>
      {/each}
    </div>
  {/if}

  <table class="rows">
    <thead>
      <tr><th>Product</th><th>SKU</th><th class="num">Tier price</th><th></th></tr>
    </thead>
    <tbody>
      {#each rows as r, i (r.product_id)}
        <tr>
          <td>{r.product_name}</td>
          <td class="muted">{r.sku}</td>
          <td class="num">
            <input class="price" bind:value={r.price} inputmode="decimal" />
          </td>
          <td>
            <Button size="sm" variant="ghost" onclick={() => (rows = rows.filter((_, j) => j !== i))}>
              ✕
            </Button>
          </td>
        </tr>
      {:else}
        <tr>
          <td colspan="4" class="muted empty">
            {loading ? 'Loading…' : 'No tier prices yet — search to add.'}
          </td>
        </tr>
      {/each}
    </tbody>
  </table>

  {#snippet footer()}
    <Button variant="ghost" onclick={() => (open = false)}>Cancel</Button>
    <Button onclick={save} disabled={saving}>{saving ? 'Saving…' : 'Save list'}</Button>
  {/snippet}
</Modal>

<style>
  .search {
    width: 100%;
    padding: 7px 9px;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 6px;
    margin-bottom: 6px;
  }
  .results {
    border: 1px solid var(--border, #e3e5e8);
    border-radius: 6px;
    margin-bottom: 8px;
    max-height: 180px;
    overflow: auto;
  }
  .result {
    display: flex;
    justify-content: space-between;
    gap: 8px;
    width: 100%;
    padding: 7px 10px;
    border: none;
    background: none;
    cursor: pointer;
    text-align: left;
    font: inherit;
  }
  .result:hover {
    background: var(--surface-2, #f5f6f8);
  }
  .rows {
    width: 100%;
    border-collapse: collapse;
    font-size: 0.9rem;
  }
  .rows th {
    text-align: left;
    font-weight: 600;
    padding: 6px 8px;
    border-bottom: 1px solid var(--border, #e3e5e8);
    font-size: 0.8rem;
    color: var(--muted, #6b7280);
  }
  .rows td {
    padding: 4px 8px;
    border-bottom: 1px solid var(--border, #f0f1f3);
  }
  .num {
    text-align: right;
  }
  .price {
    width: 110px;
    padding: 5px 8px;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 6px;
    text-align: right;
  }
  .muted {
    color: var(--muted, #6b7280);
  }
  .empty {
    text-align: center;
    padding: 18px;
  }
</style>
