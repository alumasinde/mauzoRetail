<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import type { Requisition, Supplier } from '@mauzoretail/types';
  import { Badge, Button, DataTable, Modal, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';
  import { fmtDate, itemsSummary, tone } from './util';

  interface Props {
    rows: Requisition[];
    suppliers: Supplier[];
    loading: boolean;
    busy: string | null;
    canCreate: boolean;
    canApprove: boolean;
    onview: (req: Requisition) => void;
    onact: (path: string, done: string) => void;
    onconverted?: () => void;
  }
  let { rows, suppliers, loading, busy, canCreate, canApprove, onview, onact, onconverted }: Props = $props();

  // Convert-to-order flow: pick the supplier to order from.
  let convOpen = $state(false);
  let convReq = $state<Requisition | null>(null);
  let convSupplier = $state('');
  let converting = $state(false);

  function openConvert(req: Requisition) {
    convReq = req;
    convSupplier = suppliers[0]?.id ?? '';
    convOpen = true;
  }

  async function convert() {
    if (!convReq || !convSupplier) return;
    converting = true;
    try {
      await api.post(`/api/v1/t/purchasing/requisitions/${convReq.id}/convert`, {
        supplier_id: convSupplier,
      });
      toast.success('Draft order created from requisition');
      convOpen = false;
      onconverted?.();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Convert failed');
    } finally {
      converting = false;
    }
  }

  const columns = [
    { key: 'created_at', label: 'Created', width: '105px' },
    { key: 'branch_name', label: 'Branch', width: '140px' },
    { key: 'items', label: 'Items' },
    { key: 'needed_by', label: 'Needed by', width: '100px' },
    { key: 'status', label: 'Status', width: '100px' },
    { key: 'actions', label: '', width: '250px', align: 'right' as const },
  ];
</script>

<DataTable {columns} {rows} rowKey={(r) => r.id} {loading} empty="No requisitions yet.">
  {#snippet cell(row, col)}
    {#if col.key === 'created_at'}
      {fmtDate(row.created_at)}
    {:else if col.key === 'items'}
      <button class="link" onclick={() => onview(row)}>{itemsSummary(row.items)}</button>
    {:else if col.key === 'needed_by'}
      {fmtDate(row.needed_by)}
    {:else if col.key === 'status'}
      <Badge tone={tone(row.status)}>{row.status}</Badge>
    {:else if col.key === 'actions'}
      {#if row.status === 'draft' && canCreate}
        <Button
          size="sm"
          disabled={busy !== null}
          onclick={() =>
            onact(`/api/v1/t/purchasing/requisitions/${row.id}/submit`, 'Submitted for approval')}
        >
          Submit
        </Button>
      {/if}
      {#if row.status === 'submitted' && canApprove}
        <Button
          size="sm"
          disabled={busy !== null}
          onclick={() => onact(`/api/v1/t/purchasing/requisitions/${row.id}/approve`, 'Requisition approved')}
        >
          Approve
        </Button>
        <Button
          size="sm"
          variant="ghost"
          disabled={busy !== null}
          onclick={() => onact(`/api/v1/t/purchasing/requisitions/${row.id}/reject`, 'Requisition rejected')}
        >
          Reject
        </Button>
      {/if}
      {#if row.status === 'approved' && canCreate}
        <Button size="sm" onclick={() => openConvert(row)}>Convert</Button>
      {/if}
      {#if (row.status === 'draft' || row.status === 'submitted') && canCreate}
        <Button
          size="sm"
          variant="ghost"
          disabled={busy !== null}
          onclick={() => onact(`/api/v1/t/purchasing/requisitions/${row.id}/cancel`, 'Requisition cancelled')}
        >
          Cancel
        </Button>
      {/if}
    {/if}
  {/snippet}
</DataTable>

<Modal bind:open={convOpen} title="Convert to purchase order" locked={converting}>
  <p class="hint">
    Create a draft order for <strong>{convReq?.items.length ?? 0} line(s)</strong> — choose the supplier to order
    from. Line costs come from each product's last cost.
  </p>
  <label class="f">
    <span>Supplier</span>
    <select bind:value={convSupplier}>
      {#each suppliers as s (s.id)}<option value={s.id}>{s.name}</option>{/each}
    </select>
  </label>
  {#snippet footer()}
    <Button variant="ghost" onclick={() => (convOpen = false)} disabled={converting}>Cancel</Button>
    <Button onclick={convert} disabled={converting || !convSupplier}>
      {converting ? 'Converting…' : 'Create order'}
    </Button>
  {/snippet}
</Modal>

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
  .hint {
    margin: 0 0 10px;
    font-size: var(--text-sm, 13px);
    color: var(--color-text-muted, #777);
  }
  .f {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }
  .f span {
    font-size: var(--text-xs, 11px);
    color: var(--color-text-muted, #777);
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }
  .f select {
    padding: 7px 9px;
    border: 1px solid var(--border, #ddd);
    border-radius: 6px;
    background: var(--bg, #fff);
    color: var(--fg, #222);
  }
</style>
