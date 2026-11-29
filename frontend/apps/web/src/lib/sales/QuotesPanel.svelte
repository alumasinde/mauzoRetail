<script lang="ts">
  import type { Quote } from '@mauzoretail/types';
  import { Badge, Button, DataTable } from '@mauzoretail/ui';
  import { fmtDate, fmtMoney, tone } from '#lib/purchasing/util.ts';

  // Quotes tab: lifecycle actions (send → accept → convert to a draft sale).
  interface Props {
    rows: Quote[];
    loading: boolean;
    busy: string | null;
    canManage: boolean;
    onact: (q: Quote, action: string, done: string) => void;
    onconvert: (q: Quote) => void;
    onview?: (q: Quote) => void;
  }
  let { rows, loading, busy, canManage, onact, onconvert, onview }: Props = $props();

  const columns = [
    { key: 'quote_no', label: 'Quote', width: '110px' },
    { key: 'created_at', label: 'Created', width: '105px' },
    { key: 'customer', label: 'Customer' },
    { key: 'valid_until', label: 'Valid until', width: '105px' },
    { key: 'total', label: 'Total', width: '120px', align: 'right' as const },
    { key: 'status', label: 'Status', width: '105px' },
    { key: 'actions', label: '', width: '260px', align: 'right' as const },
  ];
</script>

<DataTable {columns} {rows} rowKey={(r) => r.id} {loading} empty="No quotations yet.">
  {#snippet cell(row, col)}
    {#if col.key === 'quote_no'}
      <button class="link" onclick={() => onview?.(row)}>{row.quote_no}</button>
    {:else if col.key === 'created_at'}
      {fmtDate(row.created_at)}
    {:else if col.key === 'customer'}
      {row.customer ?? '—'}
    {:else if col.key === 'valid_until'}
      {fmtDate(row.valid_until)}
    {:else if col.key === 'total'}
      {fmtMoney(row.total, row.currency)}
    {:else if col.key === 'status'}
      <Badge tone={tone(row.status)}>{row.status}</Badge>
    {:else if col.key === 'actions' && canManage}
      {#if row.status === 'draft'}
        <Button
          size="sm"
          variant="ghost"
          disabled={busy !== null}
          onclick={() => onact(row, 'status', 'Quote sent')}
        >
          Send
        </Button>
      {/if}
      {#if row.status === 'sent'}
        <Button
          size="sm"
          variant="ghost"
          disabled={busy !== null}
          onclick={() => onact(row, 'status', 'Quote accepted')}
        >
          Accept
        </Button>
      {/if}
      {#if row.status === 'accepted'}
        <Button size="sm" disabled={busy !== null} onclick={() => onconvert(row)}>Convert</Button>
      {/if}
      {#if row.status === 'draft' || row.status === 'sent'}
        <Button
          size="sm"
          variant="ghost"
          disabled={busy !== null}
          onclick={() => onact(row, 'status', 'Quote cancelled')}
        >
          Cancel
        </Button>
      {/if}
    {/if}
  {/snippet}
</DataTable>

<style>
  .link {
    border: none;
    background: none;
    color: var(--primary, #0f7b45);
    cursor: pointer;
    padding: 0;
    font: inherit;
  }
</style>
