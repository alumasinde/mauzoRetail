<script lang="ts">
  import { formatMoney, mulMoney, subMoney } from '@mauzoretail/utils';
  import type { CartLine } from './cart';

  let { cart = $bindable() }: { cart: CartLine[] } = $props();

  function step(l: CartLine, d: number) {
    const n = (parseFloat(l.qty) || 0) + d;
    if (n <= 0) {
      cart = cart.filter((x) => x !== l);
      return;
    }
    l.qty = Number.isInteger(n) ? String(n) : n.toFixed(3).replace(/0+$/, '').replace(/\.$/, '');
    cart = [...cart];
  }

  function lineTotal(l: CartLine): string {
    const gross = mulMoney(l.qty, l.unit_price);
    const pct = parseFloat(l.discount_pct ?? '0') || 0;
    if (pct <= 0) return gross;
    const disc = mulMoney(gross, (pct / 100).toString());
    return subMoney(gross, disc);
  }
</script>

<div class="cart">
  {#if cart.length === 0}
    <div class="empty">Scan a barcode or search to start a sale.</div>
  {:else}
    {#each cart as line (line.key)}
      <div class="line">
        <div class="info">
          <strong>{line.description}</strong>
          <span class="sku">{line.sku}</span>
        </div>
        <div class="qty">
          <button onclick={() => step(line, -1)} aria-label="decrease">−</button>
          <input
            value={line.qty}
            inputmode="decimal"
            onchange={(e) => {
              const v = (e.currentTarget.value || '0').trim();
              const n = parseFloat(v);
              if (!Number.isFinite(n) || n <= 0) cart = cart.filter((x) => x !== line);
              else line.qty = v;
              cart = [...cart];
            }}
          />
          <button onclick={() => step(line, 1)} aria-label="increase">+</button>
        </div>
        <div class="price">
          <input
            class="unit"
            value={line.unit_price}
            inputmode="decimal"
            title="Unit price (editing requires sales.price.override)"
            onchange={(e) => {
              line.unit_price = e.currentTarget.value.trim() || line.unit_price;
              line.overridden = true;
              cart = [...cart];
            }}
          />
          <strong>{formatMoney(lineTotal(line))}</strong>
        </div>
        {#if line.serialized}
          <div class="serials">
            <input
              placeholder="Serial / IMEI per unit, comma-separated"
              value={line.serials.join(', ')}
              onchange={(e) => {
                line.serials = e.currentTarget.value
                  .split(',')
                  .map((s) => s.trim())
                  .filter(Boolean);
                cart = [...cart];
              }}
            />
          </div>
        {/if}
        <button class="rm" onclick={() => (cart = cart.filter((x) => x !== line))} aria-label="remove">
          ×
        </button>
      </div>
    {/each}
  {/if}
</div>

<style>
  .cart {
    background: var(--panel, #fff);
    border: 1px solid var(--border, #e3e5e8);
    border-radius: 8px;
    min-height: 220px;
    overflow: hidden;
  }
  .empty {
    display: grid;
    place-items: center;
    min-height: 220px;
    color: var(--muted, #6b7280);
  }
  .line {
    display: grid;
    grid-template-columns: 1fr auto auto auto;
    gap: var(--space-3, 0.75rem);
    align-items: center;
    padding: var(--space-2, 0.5rem) var(--space-3, 0.75rem);
    border-bottom: 1px solid var(--border, #e3e5e8);
    position: relative;
  }
  .info {
    min-width: 0;
  }
  .info strong {
    display: block;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    font-size: 0.95rem;
  }
  .sku {
    font-size: 0.75rem;
    color: var(--muted, #6b7280);
  }
  .qty {
    display: flex;
    align-items: center;
    gap: 2px;
  }
  .qty button {
    width: 28px;
    height: 28px;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 6px;
    background: var(--bg, #f6f7f8);
    cursor: pointer;
    font-size: 1rem;
  }
  .qty input {
    width: 56px;
    text-align: center;
    padding: 4px;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 6px;
  }
  .price {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: 2px;
  }
  .price .unit {
    width: 84px;
    text-align: right;
    padding: 4px;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 6px;
    font-size: 0.85rem;
  }
  .serials {
    grid-column: 1 / -1;
  }
  .serials input {
    width: 100%;
    padding: 4px 8px;
    border: 1px solid var(--warn, #e2a93b);
    border-radius: 6px;
    font-size: 0.85rem;
  }
  .rm {
    border: none;
    background: none;
    font-size: 1.2rem;
    color: var(--muted, #6b7280);
    cursor: pointer;
  }
</style>
