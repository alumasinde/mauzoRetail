<script lang="ts">
  import { addMoney, cmpMoney, formatMoney, mulMoney, subMoney } from '@mauzoretail/utils';
  import type { CashSession, Customer, PaymentMethod, PosRuntime, TenderInput } from './runtime';
  import type { CartLine } from './cart';

  // Right-hand tender panel: cart totals, customer attach (credit sales),
  // tender rows per enabled method, and the charge button.
  interface Props {
    runtime: PosRuntime;
    cart: CartLine[];
    methods: PaymentMethod[];
    session: CashSession | null;
    customer: { id: string; name: string } | null;
    busy: boolean;
    oncharge: (tenders: TenderInput[], credit: string) => void;
    oncustomer: (c: { id: string; name: string } | null) => void;
  }
  let { runtime, cart, methods, session, customer, busy, oncharge, oncustomer }: Props = $props();

  let tenderRows = $state<TenderInput[]>([]);
  let err = $state('');
  let custQ = $state('');
  let custHits = $state<Customer[]>([]);
  let custTimer: ReturnType<typeof setTimeout> | undefined;

  const total = $derived(
    cart.reduce((sum, l) => {
      const gross = mulMoney(l.qty, l.unit_price);
      const pct = parseFloat(l.discount_pct ?? '0') || 0;
      return addMoney(sum, pct > 0 ? subMoney(gross, mulMoney(gross, (pct / 100).toString())) : gross);
    }, '0'),
  );
  const paid = $derived(tenderRows.reduce((s, t) => addMoney(s, t.amount || '0'), '0'));
  const remaining = $derived(subMoney(total, paid));
  const owed = $derived(cmpMoney(remaining, '0') > 0 ? remaining : '0');
  const overpaid = $derived(cmpMoney(remaining, '0') < 0 ? remaining.slice(1) : '0');
  const needsCustomer = $derived(cmpMoney(owed, '0') > 0);
  const serialGaps = $derived(
    cart.filter(
      (l) => l.serialized && l.serials.filter(Boolean).length !== Math.round(parseFloat(l.qty) || 0),
    ),
  );

  function addTender(m: PaymentMethod) {
    err = '';
    const amount = cmpMoney(owed, '0') > 0 ? owed : total;
    tenderRows = [...tenderRows, { method_code: m.code, amount, reference: '' }];
  }

  async function searchCustomers() {
    const term = custQ.trim();
    if (term.length < 2 || !runtime.searchCustomers) {
      custHits = [];
      return;
    }
    try {
      custHits = await runtime.searchCustomers(term);
    } catch {
      custHits = [];
    }
  }

  function charge() {
    err = '';
    if (serialGaps.length > 0) {
      err = `Enter serials for ${serialGaps[0]?.description ?? 'a line'}`;
      return;
    }
    if (cmpMoney(paid, total) < 0 && !customer) {
      err = 'Tenders are short — attach a customer to put the balance on credit.';
      return;
    }
    for (const t of tenderRows) {
      const m = methods.find((x) => x.code === t.method_code);
      if (m?.requires_reference && !(t.reference ?? '').trim()) {
        err = `${m.label} needs a reference.`;
        return;
      }
    }
    const credit = needsCustomer && customer ? owed : '';
    oncharge(tenderRows, credit);
    tenderRows = [];
  }
</script>

<aside class="tender">
  <div class="total">
    <span>Total</span>
    <strong>{formatMoney(total)}</strong>
  </div>

  <div class="cust">
    {#if customer}
      <div class="custrow">
        <span>Customer: <strong>{customer.name}</strong></span>
        <button class="link" onclick={() => oncustomer(null)}>clear</button>
      </div>
    {:else if runtime.searchCustomers}
      <input
        placeholder="Customer (for credit) — name or phone"
        bind:value={custQ}
        oninput={() => {
          clearTimeout(custTimer);
          custTimer = setTimeout(searchCustomers, 250);
        }}
      />
      {#if custHits.length > 0}
        <div class="custlist">
          {#each custHits as c (c.id)}
            <button
              class="link"
              onclick={() => {
                oncustomer({ id: c.id, name: c.name });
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
  </div>

  <div class="methods">
    {#each methods as m (m.code)}
      <button class="method" onclick={() => addTender(m)}>{m.label}</button>
    {/each}
  </div>

  {#each tenderRows as t, i (i)}
    {@const m = methods.find((x) => x.code === t.method_code)}
    <div class="trow">
      <span class="mlabel">{m?.label ?? t.method_code}</span>
      <input
        class="amt"
        bind:value={t.amount}
        inputmode="decimal"
        oninput={() => (tenderRows = [...tenderRows])}
      />
      {#if m?.requires_reference}
        <input class="ref" placeholder="Reference" bind:value={t.reference} />
      {/if}
      <button class="rm" onclick={() => (tenderRows = tenderRows.filter((_, j) => j !== i))}>×</button>
    </div>
  {/each}

  <div class="sums">
    <div><span>Paid</span><strong>{formatMoney(paid)}</strong></div>
    {#if cmpMoney(overpaid, '0') > 0}
      <div class="change"><span>Change</span><strong>{formatMoney(overpaid)}</strong></div>
    {:else if cmpMoney(owed, '0') > 0}
      <div class="owed">
        <span>{customer ? 'On credit' : 'Remaining'}</span><strong>{formatMoney(owed)}</strong>
      </div>
    {/if}
  </div>

  {#if err}<div class="err">{err}</div>{/if}

  <button
    class="charge"
    disabled={cart.length === 0 || busy || !session}
    onclick={charge}
    title={!session ? 'Open a session first' : ''}
  >
    {busy ? 'Charging…' : `Charge ${formatMoney(total)}`}
  </button>
  {#if !session}
    <div class="hint">Open a cash session to sell.</div>
  {/if}
</aside>

<style>
  .tender {
    background: var(--panel, #fff);
    border: 1px solid var(--border, #e3e5e8);
    border-radius: 8px;
    padding: var(--space-3, 0.75rem);
    display: flex;
    flex-direction: column;
    gap: var(--space-3, 0.75rem);
    position: sticky;
    top: var(--space-4, 1rem);
  }
  .total {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    font-size: 1.05rem;
  }
  .total strong {
    font-size: 1.7rem;
  }
  .cust input {
    width: 100%;
    padding: 0.5rem;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 6px;
    box-sizing: border-box;
  }
  .custrow {
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-size: 0.9rem;
  }
  .custlist {
    display: flex;
    flex-direction: column;
    border: 1px solid var(--border, #e3e5e8);
    border-radius: 6px;
    margin-top: 4px;
  }
  .custlist .link {
    text-align: left;
    padding: 0.45rem 0.6rem;
  }
  .methods {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(90px, 1fr));
    gap: 6px;
  }
  .method {
    padding: 0.6rem 0.4rem;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 6px;
    background: var(--bg, #f6f7f8);
    cursor: pointer;
    font-size: 0.85rem;
    font-weight: 600;
  }
  .trow {
    display: grid;
    grid-template-columns: auto 1fr auto;
    gap: 6px;
    align-items: center;
  }
  .trow .mlabel {
    font-size: 0.85rem;
    min-width: 56px;
  }
  .trow .amt {
    text-align: right;
    padding: 0.4rem;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 6px;
  }
  .trow .ref {
    grid-column: 1 / -1;
    padding: 0.4rem;
    border: 1px solid var(--warn, #e2a93b);
    border-radius: 6px;
  }
  .rm {
    border: none;
    background: none;
    color: var(--muted, #6b7280);
    cursor: pointer;
    font-size: 1rem;
  }
  .sums {
    border-top: 1px dashed var(--border, #d4d7db);
    padding-top: var(--space-2, 0.5rem);
    display: flex;
    flex-direction: column;
    gap: 2px;
  }
  .sums > div {
    display: flex;
    justify-content: space-between;
    font-size: 0.9rem;
  }
  .sums .change strong {
    color: var(--primary, #0f7b45);
  }
  .sums .owed strong {
    color: var(--warn, #b07d1e);
  }
  .err {
    color: var(--danger, #b33131);
    font-size: 0.85rem;
  }
  .charge {
    padding: 1rem;
    font-size: 1.15rem;
    font-weight: 700;
    color: #fff;
    background: var(--primary, #0f7b45);
    border: none;
    border-radius: 8px;
    cursor: pointer;
  }
  .charge:disabled {
    opacity: 0.55;
    cursor: not-allowed;
  }
  .hint {
    text-align: center;
    font-size: 0.8rem;
    color: var(--muted, #6b7280);
  }
  .link {
    border: none;
    background: none;
    color: var(--primary, #0f7b45);
    cursor: pointer;
    padding: 0;
    font-size: 0.85rem;
  }
</style>
