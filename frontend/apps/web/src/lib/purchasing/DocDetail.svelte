<script lang="ts">
  import type { PurchaseDocItem } from '@mauzoretail/types';
  import { Modal } from '@mauzoretail/ui';
  import { fmtMoney } from './util';

  interface Props {
    open: boolean;
    title: string;
    /** Header fields as [label, value] pairs. */
    fields: [string, string][];
    items?: PurchaseDocItem[];
    currency?: string;
    /** Extra footer actions supplied by the caller (approve/void buttons…). */
    footer?: import('svelte').Snippet;
    onclose?: () => void;
  }
  let { open = $bindable(), title, fields, items = [], currency = 'KES', footer, onclose }: Props = $props();
</script>

<Modal bind:open {title} size="lg" {onclose}>
  <dl class="fields">
    {#each fields as [label, value] (label)}
      <div>
        <dt>{label}</dt>
        <dd>{value}</dd>
      </div>
    {/each}
  </dl>
  {#if items.length > 0}
    <table class="items">
      <thead>
        <tr>
          <th>Item</th>
          <th class="r">Qty</th>
          <th class="r">Received</th>
          <th class="r">Rejected</th>
          <th class="r">Unit cost</th>
          <th class="r">Total</th>
        </tr>
      </thead>
      <tbody>
        {#each items as it (it.id ?? it.product_id)}
          <tr>
            <td>
              {it.product_name}{it.variant_name ? ` — ${it.variant_name}` : ''}
              {#if it.location_name}<span class="sub">@ {it.location_name}</span>{/if}
              {#if it.rejection_reason}<span class="sub warn">rejected: {it.rejection_reason}</span>{/if}
            </td>
            <td class="r">{it.qty ?? it.qty_ordered ?? '—'}</td>
            <td class="r">{it.qty_received ?? '—'}</td>
            <td class="r">{it.qty_rejected ?? '—'}</td>
            <td class="r">{fmtMoney(it.unit_cost, currency)}</td>
            <td class="r">{fmtMoney(it.line_total, currency)}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
  {#if footer}{@render footer()}{/if}
</Modal>

<style>
  .fields {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 10px 16px;
    margin: 0 0 14px;
  }
  .fields dt {
    font-size: var(--text-xs, 11px);
    color: var(--color-text-muted, #777);
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }
  .fields dd {
    margin: 2px 0 0;
    font-weight: 500;
  }
  .items {
    width: 100%;
    border-collapse: collapse;
    font-size: var(--text-sm, 13px);
  }
  .items th {
    text-align: left;
    padding: 6px 8px;
    border-bottom: 1px solid var(--color-border, #ddd);
    color: var(--color-text-muted, #777);
    font-weight: 600;
  }
  .items td {
    padding: 6px 8px;
    border-bottom: 1px solid var(--color-border, #eee);
  }
  .r {
    text-align: right;
    font-variant-numeric: tabular-nums;
  }
  .sub {
    display: block;
    font-size: 11px;
    color: var(--color-text-muted, #777);
  }
  .sub.warn {
    color: var(--color-danger, #c0392b);
  }
</style>
