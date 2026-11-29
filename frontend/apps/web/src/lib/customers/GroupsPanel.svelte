<script lang="ts">
  import type { CustomerGroup } from '@mauzoretail/types';
  import { Badge, Button, DataTable } from '@mauzoretail/ui';
  import { tone } from '#lib/purchasing/util.ts';

  interface Props {
    rows: CustomerGroup[];
    loading: boolean;
    canManage: boolean;
    onedit: (g: CustomerGroup) => void;
    onprices: (g: CustomerGroup) => void;
    onarchive: (g: CustomerGroup) => void;
  }
  let { rows, loading, canManage, onedit, onprices, onarchive }: Props = $props();

  const cols = [
    { key: 'name', label: 'Group' },
    { key: 'description', label: 'Description' },
    { key: 'discount_pct', label: 'Discount', width: '90px', align: 'right' as const },
    { key: 'members', label: 'Members', width: '90px', align: 'right' as const },
    { key: 'status', label: 'Status', width: '90px' },
    { key: 'actions', label: '', width: '210px' },
  ];
</script>

<DataTable columns={cols} {rows} rowKey={(r) => r.id} {loading} empty="No customer groups yet.">
  {#snippet cell(row, col)}
    {#if col.key === 'discount_pct'}
      {row.discount_pct}%
    {:else if col.key === 'status'}
      <Badge tone={tone(row.status)}>{row.status}</Badge>
    {:else if col.key === 'actions' && canManage}
      <div class="actions">
        <Button size="sm" variant="ghost" onclick={() => onedit(row)}>Edit</Button>
        <Button size="sm" variant="ghost" onclick={() => onprices(row)}>Prices</Button>
        {#if row.status === 'active'}
          <Button size="sm" variant="ghost" onclick={() => onarchive(row)}>Archive</Button>
        {/if}
      </div>
    {:else}
      {col.key === 'name' ? row.name : (row.description ?? '')}
    {/if}
  {/snippet}
</DataTable>

<style>
  .actions {
    display: flex;
    gap: 4px;
  }
</style>
