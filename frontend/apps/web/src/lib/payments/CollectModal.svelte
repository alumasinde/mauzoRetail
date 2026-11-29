<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import type { Customer, PaymentMethod, Sale } from '@mauzoretail/types';
  import { addMoney, cmpMoney, formatMoney, subMoney } from '@mauzoretail/utils';
  import { Button, Modal, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';

  // Collect a payment against a customer's open sales. Allocations cap at each
  // sale's balance; any unallocated remainder stays as an advance.
  interface Props {
    open: boolean;
    customer?: Customer | null;
    onclose?: () => void;
    onsaved?: () => void;
  }
  let { open = $bindable(), customer = null, onclose, onsaved }: Props = $props();

  let custQ = $state('');
  let custHits = $state<Customer[]>([]);
  let cust = $state<Customer | null>(null);
  let methods = $state<PaymentMethod[]>([]);
  let methodCode = $state('cash');
  let amount = $state('');
  let reference = $state('');
  let openSales = $state<Sale[]>([]);
  let allocs = $state<Record<string, string>>({});
  let saving = $state(false);

  const needsRef = $derived(methods.find((m) => m.code === methodCode)?.requires_reference ?? false);
  const allocated = $derived(Object.values(allocs).reduce((s, a) => addMoney(s, a || '0'), '0'));
  const advance = $derived(subMoney(amount || '0', allocated));

  async function loadCustomer(c: Customer) {
    cust = c;
    custHits = [];
    custQ = '';
    try {
      const rows = await api.get<Sale[]>(`/api/v1/t/sales?customer_id=${c.id}&per_page=50`);
      openSales = rows.filter((s) => s.status === 'partially_paid' || s.status === 'pending_payment');
    } catch {
      openSales = [];
    }
  }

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
    if (!cust) {
      toast.error('Pick a customer');
      return;
    }
    if (cmpMoney(amount || '0', '0') <= 0) {
      toast.error('Enter an amount');
      return;
    }
    if (needsRef && !reference.trim()) {
      toast.error('This method needs a reference');
      return;
    }
    saving = true;
    try {
      await api.post('/api/v1/t/payments', {
        customer_id: cust.id,
        method_code: methodCode,
        amount,
        reference: reference || undefined,
        allocations: Object.entries(allocs)
          .filter(([, v]) => cmpMoney(v || '0', '0') > 0)
          .map(([sale_id, amt]) => ({ sale_id, amount: amt })),
      });
      toast.success('Payment recorded');
      open = false;
      onsaved?.();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Collect failed');
    } finally {
      saving = false;
    }
  }

  $effect(() => {
    if (open) {
      cust = null;
      allocs = {};
      openSales = [];
      custQ = '';
      reference = '';
      amount = '';
      void api
        .get<PaymentMethod[]>('/api/v1/t/payments/methods')
        .then((ms) => {
          methods = ms.filter((m) => m.enabled);
          methodCode = methods[0]?.code ?? 'cash';
        })
        .catch(() => {});
      if (customer) void loadCustomer(customer);
    }
  });
</script>

<Modal bind:open title="Collect payment" {onclose} size="lg">
  {#if cust}
    <div class="custrow">
      <strong>{cust.name}</strong> · {cust.phone}
      {#if cust.outstanding && cust.outstanding !== '0'}
        <span class="out">owes {formatMoney(cust.outstanding)}</span>
      {/if}
      <Button variant="ghost" size="sm" onclick={() => (cust = null)}>change</Button>
    </div>
  {:else}
    <input placeholder="Search customer — name or phone" bind:value={custQ} oninput={searchCustomers} />
    {#if custHits.length > 0}
      <div class="custlist">
        {#each custHits as c (c.id)}
          <button class="link" onclick={() => loadCustomer(c)}>{c.name} · {c.phone}</button>
        {/each}
      </div>
    {/if}
  {/if}

  <div class="grid">
    <label>
      Method
      <select bind:value={methodCode}>
        {#each methods as m (m.code)}<option value={m.code}>{m.label}</option>{/each}
      </select>
    </label>
    <label>Amount<input bind:value={amount} inputmode="decimal" placeholder="0.00" /></label>
    {#if needsRef}
      <label>Reference<input bind:value={reference} placeholder="M-Pesa code…" /></label>
    {/if}
  </div>

  {#if openSales.length > 0}
    <h4>Allocate to open sales</h4>
    {#each openSales as s (s.id)}
      <div class="alloc">
        <span>{s.sale_no} · {formatMoney(s.balance)} due</span>
        <input
          inputmode="decimal"
          placeholder="0.00"
          value={allocs[s.id] ?? ''}
          oninput={(e) => (allocs = { ...allocs, [s.id]: e.currentTarget.value })}
        />
        <Button variant="ghost" size="sm" onclick={() => (allocs = { ...allocs, [s.id]: s.balance })}>
          full
        </Button>
      </div>
    {/each}
  {/if}

  {#if cmpMoney(advance, '0') > 0}
    <div class="advance">{formatMoney(advance)} stays as an unallocated advance.</div>
  {/if}

  {#snippet footer()}
    <Button variant="ghost" onclick={() => (open = false)}>Cancel</Button>
    <Button onclick={save} disabled={saving || !cust}>{saving ? 'Saving…' : 'Record payment'}</Button>
  {/snippet}
</Modal>

<style>
  .custrow {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 8px;
  }
  .out {
    color: var(--danger, #b33131);
    font-size: 0.85rem;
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
  .grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 10px;
    margin: 10px 0;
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
  h4 {
    margin: 8px 0 6px;
    font-size: 0.9rem;
  }
  .alloc {
    display: grid;
    grid-template-columns: 1fr 120px 56px;
    gap: 8px;
    align-items: center;
    padding: 4px 0;
    font-size: 0.9rem;
  }
  .alloc input {
    text-align: right;
  }
  .advance {
    margin-top: 8px;
    font-size: 0.85rem;
    color: var(--warn, #b07d1e);
  }
</style>
