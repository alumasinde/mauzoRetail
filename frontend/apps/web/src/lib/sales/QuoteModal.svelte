<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import type { Branch, Customer, Product, QuoteInput } from '@mauzoretail/types';
  import { Button, Modal, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';
  import { branch } from '#lib/branch.svelte.ts';
  import LinePicker from '#lib/inventory/LinePicker.svelte';

  interface Props {
    open: boolean;
    onclose?: () => void;
    onsaved?: () => void;
  }
  let { open = $bindable(), onclose, onsaved }: Props = $props();

  let products = $state<Product[]>([]);
  let branches = $state<Branch[]>([]);
  let branchId = $state('');
  let custQ = $state('');
  let custHits = $state<Customer[]>([]);
  let cust = $state<Customer | null>(null);
  let validUntil = $state('');
  let note = $state('');
  let lines = $state<{ product_id: string; qty: string }[]>([{ product_id: '', qty: '' }]);
  let saving = $state(false);

  async function searchCustomers() {
    const term = custQ.trim();
    if (term.length < 2) {
      custHits = [];
      return;
    }
    try {
      custHits = await api.get<Customer[]>(`/api/v1/t/customers?q=${encodeURIComponent(term)}&per_page=8`);
    } catch {
      custHits = [];
    }
  }

  async function save() {
    const items = lines.filter((l) => l.product_id && l.qty);
    if (!branchId) {
      toast.error('Pick a branch');
      return;
    }
    if (items.length === 0) {
      toast.error('Add at least one line');
      return;
    }
    saving = true;
    try {
      const body: QuoteInput = {
        branch_id: branchId,
        customer_id: cust?.id,
        valid_until: validUntil || undefined,
        note: note || undefined,
        items: items.map((l) => ({ product_id: l.product_id, qty: l.qty })),
      };
      await api.post('/api/v1/t/quotes', body);
      toast.success('Quotation created');
      open = false;
      onsaved?.();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Save failed');
    } finally {
      saving = false;
    }
  }

  $effect(() => {
    if (open) {
      branchId = branch.current?.id ?? '';
      cust = null;
      custQ = '';
      validUntil = '';
      note = '';
      lines = [{ product_id: '', qty: '' }];
      void api
        .get<Product[]>('/api/v1/t/catalog/products?per_page=500')
        .then((p) => (products = p))
        .catch(() => {});
      void api
        .get<Branch[]>('/api/v1/t/branches')
        .then((b) => (branches = b))
        .catch(() => {});
    }
  });
</script>

<Modal bind:open title="New quotation" {onclose} size="lg">
  <div class="grid">
    <label>
      Branch
      <select bind:value={branchId}>
        {#each branches as b (b.id)}<option value={b.id}>{b.name}</option>{/each}
      </select>
    </label>
    <label>
      Valid until
      <input type="date" bind:value={validUntil} />
    </label>
  </div>

  {#if cust}
    <div class="custrow">
      Customer: <strong>{cust.name}</strong> · {cust.phone}
      <Button variant="ghost" size="sm" onclick={() => (cust = null)}>clear</Button>
    </div>
  {:else}
    <input
      class="cust"
      placeholder="Customer (optional) — name or phone"
      bind:value={custQ}
      oninput={searchCustomers}
    />
    {#if custHits.length > 0}
      <div class="custlist">
        {#each custHits as c (c.id)}
          <button
            class="link"
            onclick={() => {
              cust = c;
              custHits = [];
              custQ = '';
            }}
          >
            {c.name} · {c.phone}
          </button>
        {/each}
      </div>
    {/if}
  {/if}

  <h4>Lines</h4>
  <LinePicker {products} bind:lines />

  <label class="note">Note<input bind:value={note} /></label>

  {#snippet footer()}
    <Button variant="ghost" onclick={() => (open = false)}>Cancel</Button>
    <Button onclick={save} disabled={saving}>{saving ? 'Saving…' : 'Create quote'}</Button>
  {/snippet}
</Modal>

<style>
  .grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 10px;
    margin-bottom: 10px;
  }
  label {
    display: flex;
    flex-direction: column;
    gap: 4px;
    font-size: 0.85rem;
  }
  input,
  select {
    padding: 7px 9px;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 6px;
    font-size: 0.95rem;
  }
  .cust {
    width: 100%;
    box-sizing: border-box;
  }
  .custrow {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 6px 0;
    font-size: 0.9rem;
  }
  .custlist {
    display: flex;
    flex-direction: column;
    border: 1px solid var(--border, #e3e5e8);
    border-radius: 6px;
    margin-top: 4px;
  }
  .link {
    text-align: left;
    padding: 0.45rem 0.6rem;
    border: none;
    background: none;
    cursor: pointer;
    color: var(--primary, #0f7b45);
  }
  h4 {
    margin: 10px 0 6px;
    font-size: 0.9rem;
  }
  .note {
    margin-top: 10px;
  }
</style>
