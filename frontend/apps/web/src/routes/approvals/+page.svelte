<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import { Badge, Button, DataTable, Modal, TextField, toast } from '@mauzoretail/ui';
  import type { Column } from '@mauzoretail/ui';
  import { onMount } from 'svelte';
  import { auth } from '#lib/auth.svelte.ts';
  import { rbac, type ApprovalRequest, type ApprovalPolicy } from '#lib/rbac.ts';

  const reqCols: Column[] = [
    { key: 'action', label: 'Action' },
    { key: 'entity', label: 'Entity' },
    { key: 'requested', label: 'Requested' },
    { key: 'status', label: 'Status' },
    { key: 'actions', label: '', align: 'right' },
  ];
  const polCols: Column[] = [
    { key: 'action', label: 'Action' },
    { key: 'threshold', label: 'Threshold' },
    { key: 'approver', label: 'Approver permission' },
    { key: 'actions', label: '', align: 'right' },
  ];

  let tab = $state<'requests' | 'policies'>('requests');
  let statusFilter = $state('pending');
  let requests = $state<ApprovalRequest[]>([]);
  let policies = $state<ApprovalPolicy[]>([]);
  let loading = $state(true);
  let canDecide = $derived(auth.can('approvals.request.decide'));
  let canManagePolicy = $derived(auth.can('approvals.policy.manage'));

  let policyOpen = $state(false);
  let pAction = $state('');
  let pThreshold = $state('');
  let pApprover = $state('');
  let savingPolicy = $state(false);

  onMount(load);

  async function load() {
    loading = true;
    try {
      const [r, p] = await Promise.all([rbac.approvals(statusFilter), rbac.policies()]);
      requests = r.requests;
      policies = p.policies;
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Could not load approvals.');
    } finally {
      loading = false;
    }
  }

  async function decide(r: ApprovalRequest, decision: 'approved' | 'rejected') {
    try {
      await rbac.decide(r.id, decision);
      toast.success(`Request ${decision}.`);
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Decision failed.');
    }
  }

  async function savePolicy() {
    savingPolicy = true;
    try {
      await rbac.setPolicy({
        action: pAction.trim(),
        approver_permission: pApprover.trim(),
        threshold_amount: pThreshold.trim() ? Number(pThreshold) : null,
      });
      toast.success('Policy saved.');
      policyOpen = false;
      pAction = pThreshold = pApprover = '';
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Save failed.');
    } finally {
      savingPolicy = false;
    }
  }

  async function removePolicy(p: ApprovalPolicy) {
    try {
      await rbac.deletePolicy(p.action);
      toast.success('Policy removed.');
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Delete failed.');
    }
  }

  function fmt(dt?: string): string {
    return dt ? new Date(dt).toLocaleString() : '—';
  }
  function tone(s: string): 'success' | 'danger' | 'warning' {
    return s === 'approved' ? 'success' : s === 'rejected' ? 'danger' : 'warning';
  }
</script>

<div class="page">
  <div class="head">
    <h1>Approvals</h1>
    <div class="tabs">
      <button class:active={tab === 'requests'} onclick={() => (tab = 'requests')}>Requests</button>
      <button class:active={tab === 'policies'} onclick={() => (tab = 'policies')}>Policies</button>
    </div>
  </div>

  {#if tab === 'requests'}
    <div class="filter">
      {#each ['pending', 'approved', 'rejected', ''] as s (s)}
        <button
          class:active={statusFilter === s}
          onclick={() => {
            statusFilter = s;
            void load();
          }}
        >
          {s || 'all'}
        </button>
      {/each}
    </div>
    <DataTable columns={reqCols} rows={requests} rowKey={(r) => r.id} {loading} empty="No requests.">
      {#snippet cell(r: ApprovalRequest, col: Column)}
        {#if col.key === 'entity'}
          {r.entity_type}{r.entity_id ? ` · ${r.entity_id}` : ''}
        {:else if col.key === 'requested'}
          {fmt(r.created_at)}
        {:else if col.key === 'status'}
          <Badge tone={tone(r.status)}>{r.status}</Badge>
        {:else if col.key === 'actions' && canDecide && r.status === 'pending'}
          <span class="acts">
            <Button variant="ghost" onclick={() => decide(r, 'approved')}>Approve</Button>
            <Button variant="ghost" onclick={() => decide(r, 'rejected')}>Reject</Button>
          </span>
        {/if}
      {/snippet}
    </DataTable>
  {:else}
    <div class="row-end">
      {#if canManagePolicy}
        <Button onclick={() => (policyOpen = true)}>New policy</Button>
      {/if}
    </div>
    <DataTable
      columns={polCols}
      rows={policies}
      rowKey={(p) => p.action}
      {loading}
      empty="No policies — every action proceeds immediately."
    >
      {#snippet cell(p: ApprovalPolicy, col: Column)}
        {#if col.key === 'threshold'}
          {p.threshold_amount
            ? `KES ${p.threshold_amount}`
            : p.threshold_percent
              ? `${p.threshold_percent}%`
              : 'always'}
        {:else if col.key === 'approver'}
          <code>{p.approver_permission}</code>
        {:else if col.key === 'actions' && canManagePolicy}
          <Button variant="ghost" onclick={() => removePolicy(p)}>Remove</Button>
        {/if}
      {/snippet}
    </DataTable>
  {/if}
</div>

<Modal bind:open={policyOpen} title="New approval policy">
  <div class="iform">
    <TextField
      label="Action (permission code)"
      bind:value={pAction}
      placeholder="e.g. sales.discount.apply"
      required
    />
    <TextField
      label="Threshold amount (KES, optional)"
      type="number"
      bind:value={pThreshold}
      placeholder="Approve above this"
    />
    <TextField
      label="Approver permission"
      bind:value={pApprover}
      placeholder="e.g. sales.discount.approve"
      required
    />
    <Button onclick={savePolicy} loading={savingPolicy} block>Save policy</Button>
  </div>
</Modal>

<style>
  .page {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
  }
  .head {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  h1 {
    margin: 0;
    font-size: 1.3rem;
  }
  .tabs button,
  .filter button {
    border: 1px solid var(--color-border);
    background: none;
    padding: var(--space-1) var(--space-3);
    border-radius: var(--radius-md);
    cursor: pointer;
    font: inherit;
  }
  .tabs button.active,
  .filter button.active {
    background: var(--navy, #0f1e33);
    color: #fff;
    border-color: var(--navy, #0f1e33);
  }
  .filter {
    display: flex;
    gap: var(--space-2);
  }
  .row-end {
    display: flex;
    justify-content: flex-end;
  }
  .acts {
    display: inline-flex;
    gap: var(--space-2);
  }
  .iform {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }
  code {
    font-size: 0.8rem;
    background: var(--color-surface-2, #f1f5f9);
    padding: 2px 6px;
    border-radius: 4px;
  }
</style>
