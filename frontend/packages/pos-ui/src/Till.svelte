<script lang="ts">
  import { StatusDot } from '@mauzoretail/ui';
  import type {
    CashSession,
    PaymentMethod,
    PosTerminal,
    Sale,
    ScanResult,
    SaleInput,
  } from '@mauzoretail/types';
  import type { PosRuntime, ProductLite } from './runtime';
  import type { CartLine } from './cart';
  import ScanPane from './ScanPane.svelte';
  import CatalogPane from './CatalogPane.svelte';
  import CartPane from './CartPane.svelte';
  import TenderPane from './TenderPane.svelte';
  import SessionPane from './SessionPane.svelte';
  import HeldPane from './HeldPane.svelte';
  import ReceiptPane from './ReceiptPane.svelte';

  // Shared till: identical screen inside MauzoRetailPOS.exe (WailsRuntime) and
  // the back-office /pos module (HttpRuntime). All surface differences flow
  // through `runtime` (guide.md §10, ADR 0002).

  interface Props {
    runtime: PosRuntime;
    branch: { id: string; name: string };
    /** Stable per-install identity (HttpRuntime persists one in localStorage). */
    deviceKey: string;
    terminalName?: string;
    /** Permission probe — gates sensitive actions (drawer, void). */
    can?: (perm: string) => boolean;
  }
  let { runtime, branch, deviceKey, terminalName = 'Till', can = () => true }: Props = $props();

  type Phase = 'boot' | 'open' | 'selling' | 'receipt';

  let phase = $state<Phase>('boot');
  let terminal = $state<PosTerminal | null>(null);
  let session = $state<CashSession | null>(null);
  let methods = $state<PaymentMethod[]>([]);
  let cart = $state<CartLine[]>([]);
  let tenders = $state<{ method_code: string; amount: string; reference?: string }[]>([]);
  let customer = $state<{ id: string; name: string } | null>(null);
  let draftId = $state<string | undefined>(undefined); // resumed held cart
  let lastSale = $state<Sale | null>(null);
  let held = $state<Sale[]>([]);
  let showHeld = $state(false);
  let showSession = $state(false);
  let err = $state('');
  let busy = $state(false);

  async function boot() {
    err = '';
    try {
      terminal = await runtime.registerTerminal(deviceKey, terminalName);
      session = await runtime.currentSession(terminal.id);
      methods = (await runtime.methods()).filter((m) => m.enabled);
      await refreshHeld();
      phase = session ? 'selling' : 'open';
    } catch (e) {
      err = e instanceof Error ? e.message : 'Till failed to start';
      phase = 'open';
    }
  }

  async function refreshHeld() {
    try {
      held = await runtime.held();
    } catch {
      held = [];
    }
  }

  // ── cart ──────────────────────────────────────────────────────────────────

  function addScan(r: ScanResult) {
    err = '';
    const productId = r.product.id;
    const variantId = r.variant?.id;
    const existing = cart.find(
      (l) => l.product_id === productId && (l.variant_id ?? '') === (variantId ?? ''),
    );
    const qty = r.quantity && r.quantity !== '0' ? r.quantity : '1';
    if (existing && r.product.tracking_mode !== 'serialized') {
      existing.qty = bumpQty(existing.qty, qty);
      cart = [...cart];
      return;
    }
    cart = [
      ...cart,
      {
        key: crypto.randomUUID(),
        product_id: productId,
        variant_id: variantId,
        description: r.product.name + (r.variant ? ` — ${r.variant.name}` : ''),
        sku: r.variant?.sku ?? r.product.sku,
        qty,
        unit_price: r.price || r.variant?.price || r.product.price,
        serialized: r.product.tracking_mode === 'serialized',
        serials: [],
      },
    ];
  }

  // Grid pick: a tapped tile becomes a unit-quantity scan result.
  function addProduct(p: ProductLite) {
    addScan({
      source: 'sku',
      product: { id: p.id, sku: p.sku, name: p.name, price: p.price, tracking_mode: p.tracking_mode },
      quantity: '1',
      price: p.price,
    });
  }

  function bumpQty(a: string, b: string): string {
    const n = (parseFloat(a) || 0) + (parseFloat(b) || 0);
    return Number.isInteger(n) ? String(n) : n.toFixed(3).replace(/0+$/, '').replace(/\.$/, '');
  }

  function saleInput(): SaleInput {
    return {
      branch_id: branch.id,
      session_id: session?.id,
      terminal_id: terminal?.id,
      customer_id: customer?.id,
      items: cart.map((l) => ({
        product_id: l.product_id,
        variant_id: l.variant_id,
        qty: l.qty,
        unit_price: l.overridden ? l.unit_price : undefined,
        discount_pct: l.discount_pct || undefined,
        serials: l.serialized ? l.serials.filter((s) => s.trim() !== '') : undefined,
      })),
      tenders,
    };
  }

  // ── checkout ──────────────────────────────────────────────────────────────

  async function charge(tenderList: typeof tenders, creditAmount: string) {
    if (busy || cart.length === 0) return;
    busy = true;
    err = '';
    try {
      const input = saleInput();
      input.credit = creditAmount || undefined;
      const sale = await runtime.checkout(input, crypto.randomUUID(), draftId);
      lastSale = sale;
      cart = [];
      tenders = [];
      customer = null;
      draftId = undefined;
      phase = 'receipt';
      await refreshHeld();
    } catch (e) {
      err = e instanceof Error ? e.message : 'Checkout failed';
    } finally {
      busy = false;
    }
  }

  // ── hold / resume ─────────────────────────────────────────────────────────

  async function parkCart() {
    if (busy || cart.length === 0) return;
    busy = true;
    try {
      await runtime.hold(saleInput());
      cart = [];
      customer = null;
      draftId = undefined;
      await refreshHeld();
    } catch (e) {
      err = e instanceof Error ? e.message : 'Hold failed';
    } finally {
      busy = false;
    }
  }

  async function resume(s: Sale) {
    err = '';
    try {
      const full = await runtime.resumeDraft(s.id);
      cart = (full.items ?? []).map((it) => ({
        key: crypto.randomUUID(),
        product_id: it.product_id,
        variant_id: it.variant_id || undefined,
        description: it.description,
        sku: it.sku,
        qty: it.qty,
        unit_price: it.unit_price,
        discount_pct: it.discount_pct !== '0' ? it.discount_pct : undefined,
        overridden: it.price_overridden,
        serialized: (it.serials?.length ?? 0) > 0,
        serials: it.serials ?? [],
      }));
      draftId = full.id;
      if (full.customer_id) customer = { id: full.customer_id, name: full.customer ?? '' };
      showHeld = false;
    } catch (e) {
      err = e instanceof Error ? e.message : 'Resume failed';
    }
  }

  async function discardHeld(s: Sale) {
    try {
      await runtime.discardDraft(s.id);
      await refreshHeld();
    } catch (e) {
      err = e instanceof Error ? e.message : 'Discard failed';
    }
  }

  // ── session ───────────────────────────────────────────────────────────────

  async function onSessionChange(s: CashSession | null) {
    session = s;
    if (s === null) {
      phase = 'open';
      cart = [];
    } else if (phase === 'open') {
      phase = 'selling';
    }
  }

  $effect(() => {
    void boot();
  });
</script>

<div class="till">
  <header class="topbar">
    <div class="brand">
      <strong>{terminal?.name ?? terminalName}</strong>
      <span class="muted">{branch.name}</span>
    </div>
    <div class="statuses">
      {#if session}
        <button class="sess" onclick={() => (showSession = true)}>
          <StatusDot status="ok" label={`Session ${session.id.slice(-6)} · float ${session.float}`} />
        </button>
      {:else}
        <StatusDot status="warn" label="No session" />
      {/if}
      <StatusDot
        status={runtime.capabilities.offline_sales ? 'ok' : 'warn'}
        label={runtime.surface === 'exe' ? 'Offline-capable' : 'Online only'}
      />
    </div>
  </header>

  {#if err}
    <div class="err">{err}</div>
  {/if}

  {#if phase === 'boot'}
    <div class="center muted">Starting till…</div>
  {:else if phase === 'open'}
    <SessionPane {runtime} {terminal} {session} {can} onsession={onSessionChange} />
  {:else if phase === 'receipt' && lastSale}
    <ReceiptPane {runtime} sale={lastSale} ondone={() => (phase = 'selling')} />
  {:else}
    <div class="selling">
      <section class="left">
        <ScanPane {runtime} onscan={addScan} />
        {#if runtime.browseCatalog}
          <CatalogPane {runtime} onpick={addProduct} />
        {/if}
      </section>
      <aside class="order">
        <div class="cartwrap">
          <CartPane bind:cart />
        </div>
        <div class="cartactions">
          <button class="ghost" onclick={parkCart} disabled={cart.length === 0 || busy}>
            Hold ({held.length})
          </button>
          <button class="ghost" onclick={() => (showHeld = true)}>Resume</button>
          <button
            class="ghost"
            onclick={() => {
              cart = [];
              draftId = undefined;
            }}
            disabled={cart.length === 0}
          >
            Clear
          </button>
        </div>
        <TenderPane
          {runtime}
          {cart}
          {methods}
          {session}
          {customer}
          {busy}
          oncharge={charge}
          oncustomer={(c) => (customer = c)}
        />
      </aside>
    </div>
  {/if}

  {#if showHeld}
    <HeldPane rows={held} onresume={resume} ondiscard={discardHeld} onclose={() => (showHeld = false)} />
  {/if}
  {#if showSession && session}
    <SessionPane
      {runtime}
      {terminal}
      {session}
      mode="manage"
      {can}
      onsession={onSessionChange}
      onclose={() => (showSession = false)}
    />
  {/if}
</div>

<style>
  .till {
    display: flex;
    flex-direction: column;
    min-height: 100vh;
    background: var(--bg, #f6f7f8);
    color: var(--text, #1a1a1a);
  }
  .topbar {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: var(--space-3, 0.75rem) var(--space-4, 1rem);
    background: var(--panel, #fff);
    border-bottom: 1px solid var(--border, #e3e5e8);
  }
  .brand {
    display: flex;
    align-items: baseline;
    gap: var(--space-3, 0.75rem);
  }
  .statuses {
    display: flex;
    gap: var(--space-4, 1rem);
  }
  .muted {
    color: var(--muted, #6b7280);
    font-size: 0.85rem;
  }
  .err {
    margin: var(--space-3, 0.75rem) var(--space-4, 1rem) 0;
    padding: var(--space-2, 0.5rem) var(--space-3, 0.75rem);
    background: var(--danger-bg, #fdecec);
    border: 1px solid var(--danger, #d64545);
    border-radius: 6px;
    color: var(--danger, #b33131);
    font-size: 0.9rem;
  }
  .center {
    display: grid;
    place-items: center;
    min-height: 50vh;
  }
  .selling {
    display: grid;
    grid-template-columns: 1fr minmax(360px, 30%);
    gap: var(--space-4, 1rem);
    padding: var(--space-4, 1rem);
    flex: 1;
    min-height: 0;
    align-items: stretch;
  }
  .left {
    display: flex;
    flex-direction: column;
    gap: var(--space-3, 0.75rem);
    min-width: 0;
    min-height: 0;
  }
  .order {
    display: flex;
    flex-direction: column;
    gap: var(--space-3, 0.75rem);
    min-height: 0;
    max-height: calc(100vh - 110px);
    position: sticky;
    top: var(--space-4, 1rem);
  }
  .cartwrap {
    flex: 1;
    min-height: 140px;
    overflow-y: auto;
  }
  .cartwrap :global(.cart) {
    min-height: 100%;
  }
  .cartactions {
    display: flex;
    gap: var(--space-2, 0.5rem);
  }
  .ghost {
    padding: 0.45rem 0.8rem;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 6px;
    background: var(--panel, #fff);
    cursor: pointer;
    font-size: 0.9rem;
  }
  .ghost:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
  .sess {
    border: none;
    background: none;
    padding: 0;
    cursor: pointer;
    font: inherit;
  }
</style>
