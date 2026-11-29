<script lang="ts">
  import type { PurchaseOrder } from '@mauzoretail/types';
  import { Badge, Button, DataTable } from '@mauzoretail/ui';
  import { fmtDate, fmtMoney, itemsSummary, tone } from './util';

  interface Props {
    rows: PurchaseOrder[];
    loading: boolean;
    busy: string | null;
    canCreate: boolean;
    canApprove: boolean;
    canGrn: boolean;
    onview: (po: PurchaseOrder) => void;
    onedit: (po: PurchaseOrder) => void;
    onreceive: (po: PurchaseOrder) => void;
    onact: (path: string, done: string) => void;
  }
  let { rows, loading, busy, canCreate, canApprove, canGrn, onview, onedit, onreceive, onact }: Props =
    $props();

  const columns = [
    { key: 'created_at', label: 'Created', width: '105px' },
    { key: 'supplier_name', label: 'Supplier', width: '170px' },
    { key: 'items', label: 'Items' },
    { key: 'total', label: 'Total', width: '110px', align: 'right' as const },
    { key: 'status', label: 'Status', width: '100px' },
    { key: 'actions', label: '', width: '230px', align: 'right' as const },
  ];
</script>

<DataTable {columns} {rows} rowKey={(r) => r.id} {loading} empty="No purchase orders yet.">
  {#snippet cell(row, col)}
    {#if col.key === 'created_at'}
      {fmtDate(row.created_at)}
    {:else if col.key === 'items'}
      <button class="link" onclick={() => onview(row)}>{itemsSummary(row.items)}</button>
    {:else if col.key === 'total'}
      {fmtMoney(row.total, row.currency)}
    {:else if col.key === 'status'}
      <Badge tone={tone(row.status)}>{row.status}</Badge>
    {:else if col.key === 'actions'}
      {#if row.status === 'draft' && canCreate}
        <Button size="sm" variant="ghost" onclick={() => onedit(row)}>Edit</Button>
      {/if}
      {#if row.status === 'draft' && canApprove}
        <Button
          size="sm"
          disabled={busy !== null}
          onclick={() => onact(`/api/v1/t/purchasing/orders/${row.id}/approve`, 'Order approved')}
        >
          Approve
        </Button>
      {/if}
      {#if (row.status === 'approved' || row.status === 'partial') && canGrn}
        <Button size="sm" onclick={() => onreceive(row)}>Receive</Button>
      {/if}
      {#if (row.status === 'draft' || row.status === 'approved') && canCreate}
        <Button
          size="sm"
          variant="ghost"
          disabled={busy !== null}
          onclick={() => onact(`/api/v1/t/purchasing/orders/${row.id}/cancel`, 'Order cancelled')}
        >
          Cancel
        </Button>
      {/if}
      {#if row.status === 'partial' && canCreate}
        <Button
          size="sm"
          variant="ghost"
          disabled={busy !== null}
          onclick={() => onact(`/api/v1/t/purchasing/orders/${row.id}/close`, 'Order closed')}
        >
          Close
        </Button>
      {/if}
    {/if}
  {/snippet}
</DataTable>

<style>
  .link {
    background: none;
    border: none;
    padding: 0;
    color: var(--color-accent, #2563eb);
    cursor: pointer;
    font: inherit;
    text-align: left;
  }
</style>
