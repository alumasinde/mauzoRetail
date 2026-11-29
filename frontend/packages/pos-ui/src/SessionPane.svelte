<script lang="ts">
  import { formatMoney } from '@mauzoretail/utils';
  import type { CashMovement, CashSession, MovementKind, PosTerminal, SessionTotals } from './runtime';
  import type { PosRuntime } from './runtime';

  // Session gate + manager. 'open' mode is the full-screen float form shown
  // before selling; 'manage' mode (overlay from the till header) shows the
  // tender split, cash movements and the blind-count close.
  interface Props {
    runtime: PosRuntime;
    terminal: PosTerminal | null;
    session: CashSession | null;
    mode?: 'open' | 'manage';
    can?: (perm: string) => boolean;
    onsession: (s: CashSession | null) => void;
    onclose?: () => void;
  }
  let { runtime, terminal, session, mode = 'open', can = () => true, onsession, onclose }: Props = $props();

  let floatAmt = $state('');
  let counted = $state('');
  let mvKind = $state<MovementKind>('pay_in');
  let mvAmount = $state('');
  let mvReason = $state('');
  let totals = $state<SessionTotals | null>(null);
  let moves = $state<CashMovement[]>([]);
  let err = $state('');
  let busy = $state(false);

  async function open() {
    if (!terminal || busy) return;
    busy = true;
    err = '';
    try {
      onsession(await runtime.openSession(terminal.id, floatAmt || '0'));
    } catch (e) {
      err = e instanceof Error ? e.message : 'Open failed';
    } finally {
      busy = false;
    }
  }

  async function refresh() {
    if (!session) return;
    try {
      [totals, moves] = await Promise.all([runtime.sessionTotals(session.id), runtime.movements(session.id)]);
    } catch {
      /* totals stay empty */
    }
  }

  async function addMove() {
    if (!session || busy) return;
    busy = true;
    err = '';
    try {
      await runtime.addMovement(session.id, mvKind, mvAmount, mvReason);
      mvAmount = '';
      mvReason = '';
      await refresh();
    } catch (e) {
      err = e instanceof Error ? e.message : 'Movement failed';
    } finally {
      busy = false;
    }
  }

  async function close() {
    if (!session || busy) return;
    busy = true;
    err = '';
    try {
      onsession(await runtime.closeSession(session.id, counted));
    } catch (e) {
      err = e instanceof Error ? e.message : 'Close failed';
    } finally {
      busy = false;
    }
  }

  async function drawer() {
    if (!session || !runtime.openDrawer) return;
    try {
      await runtime.openDrawer(session.id, 'no_sale');
    } catch (e) {
      err = e instanceof Error ? e.message : 'Drawer failed';
    }
  }

  $effect(() => {
    if (session && mode === 'manage') void refresh();
  });
</script>

{#if mode === 'open'}
  <div class="gate">
    <div class="card">
      <h2>Open a cash session</h2>
      <p class="muted">Terminal {terminal?.name ?? '—'} needs a float before the first sale.</p>
      <label>
        Float (opening cash)
        <input bind:value={floatAmt} inputmode="decimal" placeholder="0.00" />
      </label>
      {#if err}<div class="err">{err}</div>{/if}
      <button class="primary" onclick={open} disabled={busy || !terminal}>
        {busy ? 'Opening…' : 'Open session'}
      </button>
    </div>
  </div>
{:else if session}
  <div class="overlay" role="dialog">
    <div class="card wide">
      <header>
        <h2>Session {session.id.slice(-6)}</h2>
        <button class="link" onclick={onclose}>close ✕</button>
      </header>
      <div class="grid">
        <div><span class="muted">Float</span><strong>{formatMoney(session.float)}</strong></div>
        <div>
          <span class="muted">Opened</span><strong>{new Date(session.opened_at).toLocaleTimeString()}</strong>
        </div>
        {#if totals}
          <div><span class="muted">Cash sales</span><strong>{formatMoney(totals.cash)}</strong></div>
          <div><span class="muted">M-Pesa</span><strong>{formatMoney(totals.mpesa)}</strong></div>
          <div><span class="muted">Card</span><strong>{formatMoney(totals.card)}</strong></div>
          <div>
            <span class="muted">Expected cash</span><strong>{formatMoney(totals.expected_cash)}</strong>
          </div>
        {/if}
      </div>

      <h3>Cash movements</h3>
      <div class="mrow">
        <select bind:value={mvKind}>
          <option value="pay_in">Pay in</option>
          <option value="pay_out">Pay out</option>
          <option value="pickup">Pickup</option>
        </select>
        <input class="amt" placeholder="Amount" bind:value={mvAmount} inputmode="decimal" />
        <input class="rsn" placeholder="Reason" bind:value={mvReason} />
        <button class="ghost" onclick={addMove} disabled={busy}>Add</button>
      </div>
      {#each moves as m, i (i)}
        <div class="mv">
          <span class="k">{m.kind.replace('_', ' ')}</span>
          <span>{formatMoney(m.amount)}</span>
          <span class="muted">{m.reason}</span>
        </div>
      {/each}

      <h3>Close session (blind count)</h3>
      <div class="mrow">
        <input class="amt" placeholder="Counted cash in drawer" bind:value={counted} inputmode="decimal" />
        <button class="primary" onclick={close} disabled={busy}>Close session</button>
        {#if can('pos.drawer.open_no_sale')}
          <button class="ghost" onclick={drawer}>Open drawer</button>
        {/if}
      </div>
      {#if err}<div class="err">{err}</div>{/if}
    </div>
  </div>
{/if}

<style>
  .gate {
    display: grid;
    place-items: center;
    min-height: 60vh;
  }
  .card {
    background: var(--panel, #fff);
    border: 1px solid var(--border, #e3e5e8);
    border-radius: 10px;
    padding: var(--space-5, 1.25rem);
    display: flex;
    flex-direction: column;
    gap: var(--space-3, 0.75rem);
    width: 360px;
  }
  .card.wide {
    width: 560px;
    max-height: 85vh;
    overflow-y: auto;
  }
  .overlay {
    position: fixed;
    inset: 0;
    background: rgb(0 0 0 / 0.4);
    display: grid;
    place-items: center;
    z-index: 40;
  }
  header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  h2,
  h3 {
    margin: 0;
    font-size: 1.05rem;
  }
  h3 {
    font-size: 0.9rem;
    margin-top: var(--space-2, 0.5rem);
  }
  .muted {
    color: var(--muted, #6b7280);
    font-size: 0.85rem;
  }
  label {
    display: flex;
    flex-direction: column;
    gap: 4px;
    font-size: 0.9rem;
  }
  input,
  select {
    padding: 0.55rem;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 6px;
    font-size: 1rem;
  }
  .grid {
    display: grid;
    grid-template-columns: 1fr 1fr 1fr;
    gap: var(--space-3, 0.75rem);
  }
  .grid > div {
    display: flex;
    flex-direction: column;
  }
  .mrow {
    display: flex;
    gap: 6px;
  }
  .mrow .amt {
    width: 110px;
  }
  .mrow .rsn {
    flex: 1;
  }
  .mv {
    display: grid;
    grid-template-columns: 80px 90px 1fr;
    gap: 8px;
    font-size: 0.85rem;
    padding: 3px 0;
  }
  .mv .k {
    text-transform: capitalize;
    font-weight: 600;
  }
  .primary {
    padding: 0.7rem 1rem;
    background: var(--primary, #0f7b45);
    color: #fff;
    border: none;
    border-radius: 8px;
    font-weight: 600;
    cursor: pointer;
  }
  .primary:disabled {
    opacity: 0.55;
  }
  .ghost {
    padding: 0.55rem 0.8rem;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 6px;
    background: var(--bg, #f6f7f8);
    cursor: pointer;
  }
  .link {
    border: none;
    background: none;
    color: var(--primary, #0f7b45);
    cursor: pointer;
  }
  .err {
    color: var(--danger, #b33131);
    font-size: 0.85rem;
  }
</style>
