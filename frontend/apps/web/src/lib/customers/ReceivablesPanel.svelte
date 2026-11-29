<script lang="ts">
  import type { Receivable } from '@mauzoretail/types';
  import { DataTable } from '@mauzoretail/ui';
  import { fmtDate, fmtMoney } from '#lib/purchasing/util.ts';

  // Aging buckets are computed server-side from unpaid balances vs. sale dates;
  // `adjustments` is the standalone debit-minus-credit total (statement rows
  // not tied to a sale), already folded into `balance`.
  interface Props {
    rows: Receivable[];
    loading: boolean;
  }
  let { rows, loading }: Props = $props();

  const cols = [
    { key: 'name', label: 'Customer' },
    { key: 'phone', label: 'Phone', width: '120px' },
    { key: 'credit_limit', label: 'Limit', width: '105px', align: 'right' as const },
    { key: 'd0_30', label: '0–30', width: '95px', align: 'right' as const },
    { key: 'd31_60', label: '31–60', width: '95px', align: 'right' as const },
    { key: 'd61_90', label: '61–90', width: '95px', align: 'right' as const },
    { key: 'd90_plus', label: '90+', width: '95px', align: 'right' as const },
    { key: 'adjustments', label: 'Adjust.', width: '95px', align: 'right' as const },
    { key: 'balance', label: 'Balance', width: '110px', align: 'right' as const },
    { key: 'oldest_sale_at', label: 'Oldest', width: '100px' },
  ];
</script>

<DataTable
  columns={cols}
  {rows}
  rowKey={(r) => r.customer_id}
  {loading}
  empty="No customers with outstanding balances."
>
  {#snippet cell(row, col)}
    {#if ['credit_limit', 'd0_30', 'd31_60', 'd61_90', 'd90_plus', 'adjustments', 'balance'].includes(col.key)}
      {fmtMoney(row[col.key as keyof Receivable] as string)}
    {:else if col.key === 'oldest_sale_at'}
      {row.oldest_sale_at ? fmtDate(row.oldest_sale_at) : '—'}
    {:else}
      {row[col.key as 'name' | 'phone']}
    {/if}
  {/snippet}
</DataTable>
