<script lang="ts">
  import { formatMoney } from '@mauzoretail/utils';
  import type { Sale } from './runtime';

  // Held (parked) carts overlay — resume puts lines back in the cart.
  interface Props {
    rows: Sale[];
    onresume: (s: Sale) => void;
    ondiscard: (s: Sale) => void;
    onclose: () => void;
  }
  let { rows, onresume, ondiscard, onclose }: Props = $props();
</script>

<div class="overlay" role="dialog">
  <div class="card">
    <header>
      <h2>Held carts</h2>
      <button class="link" onclick={onclose}>close ✕</button>
    </header>
    {#if rows.length === 0}
      <p class="muted">No held carts.</p>
    {:else}
      {#each rows as s (s.id)}
        <div class="row">
          <div class="info">
            <strong>{s.sale_no}</strong>
            <span class="muted">
              {s.customer ?? 'walk-in'} · {(s.items ?? []).length} items ·
              {new Date(s.created_at).toLocaleTimeString()}
            </span>
          </div>
          <strong>{formatMoney(s.total)}</strong>
          <button class="ghost" onclick={() => onresume(s)}>Resume</button>
          <button class="rm" onclick={() => ondiscard(s)}>Discard</button>
        </div>
      {/each}
    {/if}
  </div>
</div>

<style>
  .overlay {
    position: fixed;
    inset: 0;
    background: rgb(0 0 0 / 0.4);
    display: grid;
    place-items: center;
    z-index: 40;
  }
  .card {
    background: var(--panel, #fff);
    border-radius: 10px;
    padding: var(--space-4, 1rem);
    width: 560px;
    max-height: 80vh;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: var(--space-2, 0.5rem);
  }
  header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  h2 {
    margin: 0;
    font-size: 1.05rem;
  }
  .muted {
    color: var(--muted, #6b7280);
    font-size: 0.8rem;
  }
  .row {
    display: grid;
    grid-template-columns: 1fr auto auto auto;
    gap: var(--space-3, 0.75rem);
    align-items: center;
    padding: var(--space-2, 0.5rem) 0;
    border-bottom: 1px solid var(--border, #e3e5e8);
  }
  .info {
    display: flex;
    flex-direction: column;
  }
  .ghost {
    padding: 0.4rem 0.8rem;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 6px;
    background: var(--bg, #f6f7f8);
    cursor: pointer;
  }
  .rm {
    border: none;
    background: none;
    color: var(--danger, #b33131);
    cursor: pointer;
    font-size: 0.85rem;
  }
  .link {
    border: none;
    background: none;
    color: var(--primary, #0f7b45);
    cursor: pointer;
  }
</style>
