<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import { Badge, Button, DataTable, Modal, TextField, toast } from '@mauzoretail/ui';
  import type { Column } from '@mauzoretail/ui';
  import { onMount } from 'svelte';
  import { SvelteSet } from 'svelte/reactivity';
  import { auth } from '#lib/auth.svelte.ts';
  import { rbac, type Role, type PermissionGroup } from '#lib/rbac.ts';

  const cols: Column[] = [
    { key: 'name', label: 'Role' },
    { key: 'permissions', label: 'Permissions' },
    { key: 'user_count', label: 'Staff' },
    { key: 'flags', label: '' },
    { key: 'actions', label: '', align: 'right' },
  ];

  let roles = $state<Role[]>([]);
  let groups = $state<PermissionGroup[]>([]);
  let loading = $state(true);
  let canManage = $derived(auth.can('roles.role.manage'));

  // Editor state — null = closed, otherwise the role being edited/created.
  let editing = $state<Role | null>(null);
  let creating = $state(false);
  let eName = $state('');
  let eDesc = $state('');
  let ePerms = new SvelteSet<string>();
  let eMaxDisc = $state('');
  let eMaxRefund = $state('');
  let eMaxCashOut = $state('');
  let saving = $state(false);

  onMount(load);

  async function load() {
    loading = true;
    try {
      const [r, g] = await Promise.all([rbac.roles(), rbac.permissions()]);
      roles = r;
      groups = g;
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Could not load roles.');
    } finally {
      loading = false;
    }
  }

  function openCreate() {
    creating = true;
    editing = null;
    eName = eDesc = eMaxDisc = eMaxRefund = eMaxCashOut = '';
    ePerms.clear();
  }

  function openEdit(r: Role) {
    creating = false;
    editing = r;
    eName = r.name;
    eDesc = r.description ?? '';
    ePerms.clear();
    for (const p of r.permissions) ePerms.add(p);
    eMaxDisc = r.max_discount_percent ?? '';
    eMaxRefund = r.max_refund_amount ?? '';
    eMaxCashOut = r.max_cash_out_amount ?? '';
  }

  function togglePerm(code: string) {
    if (ePerms.has(code)) ePerms.delete(code);
    else ePerms.add(code);
  }

  function toggleGroup(g: PermissionGroup, on: boolean) {
    for (const p of g.permissions) {
      if (on) ePerms.add(p.code);
      else ePerms.delete(p.code);
    }
  }

  async function save() {
    saving = true;
    const body = {
      name: eName.trim(),
      description: eDesc.trim(),
      permissions: [...ePerms],
      max_discount_percent: eMaxDisc.trim() || null,
      max_refund_amount: eMaxRefund.trim() || null,
      max_cash_out_amount: eMaxCashOut.trim() || null,
    };
    try {
      if (creating) {
        await rbac.createRole(body);
        toast.success(`Role "${body.name}" created.`);
      } else if (editing) {
        await rbac.updateRole(editing.id, body);
        toast.success(`Role "${body.name}" saved.`);
      }
      editing = null;
      creating = false;
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Save failed.');
    } finally {
      saving = false;
    }
  }

  async function remove(r: Role) {
    try {
      await rbac.deleteRole(r.id);
      toast.success(`Role "${r.name}" deleted.`);
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Delete failed.');
    }
  }

  async function reset(r: Role) {
    try {
      await rbac.resetRole(r.id);
      toast.success(`"${r.name}" reset to its template.`);
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Reset failed.');
    }
  }
</script>

<div class="page">
  <div class="head">
    <h1>Roles &amp; permissions</h1>
    {#if canManage}
      <Button onclick={openCreate}>New role</Button>
    {/if}
  </div>

  <DataTable columns={cols} rows={roles} rowKey={(r) => r.id} {loading} empty="No roles.">
    {#snippet cell(r: Role, col: Column)}
      {#if col.key === 'name'}
        <div class="rname">{r.name}</div>
        {#if r.description}<div class="rdesc">{r.description}</div>{/if}
      {:else if col.key === 'permissions'}
        {#if r.is_locked}
          <Badge tone="info">All</Badge>
        {:else}
          {r.permissions.length}
        {/if}
      {:else if col.key === 'user_count'}
        {r.user_count}
      {:else if col.key === 'flags'}
        {#if r.is_system}<Badge>System</Badge>{/if}
        {#if r.customized}<Badge tone="warning">Customized</Badge>{/if}
      {:else if col.key === 'actions' && canManage && !r.is_locked}
        <span class="acts">
          <Button variant="ghost" onclick={() => openEdit(r)}>Edit</Button>
          {#if r.customized}
            <Button variant="ghost" onclick={() => reset(r)}>Reset</Button>
          {/if}
          {#if !r.is_system && r.user_count === 0}
            <Button variant="ghost" onclick={() => remove(r)}>Delete</Button>
          {/if}
        </span>
      {:else if col.key === 'actions' && !canManage}
        <Button variant="ghost" onclick={() => openEdit(r)}>View</Button>
      {/if}
    {/snippet}
  </DataTable>
</div>

{#if editing || creating}
  <Modal
    open={true}
    title={creating ? 'New role' : `Edit ${editing?.name ?? ''}`}
    onclose={() => {
      editing = null;
      creating = false;
    }}
  >
    <div class="eform">
      <TextField label="Name" bind:value={eName} required disabled={!canManage || editing?.is_locked} />
      <TextField label="Description" bind:value={eDesc} disabled={!canManage || editing?.is_locked} />
      <div class="limits">
        <TextField label="Max discount %" type="number" bind:value={eMaxDisc} disabled={!canManage} />
        <TextField label="Max refund (KES)" type="number" bind:value={eMaxRefund} disabled={!canManage} />
        <TextField label="Max cash-out (KES)" type="number" bind:value={eMaxCashOut} disabled={!canManage} />
      </div>

      <div class="perms">
        {#each groups as g (g.key)}
          <div class="pgroup" class:off={!g.enabled}>
            <div class="pghead">
              <span>
                {g.name}{#if !g.enabled}<em class="dim"> — module off</em>{/if}
              </span>
              {#if canManage}
                <span class="mini-acts">
                  <button type="button" onclick={() => toggleGroup(g, true)}>all</button>
                  <button type="button" onclick={() => toggleGroup(g, false)}>none</button>
                </span>
              {/if}
            </div>
            <div class="plist">
              {#each g.permissions as p (p.code)}
                <label class="pitem" class:sensitive={p.sensitive} title={p.code}>
                  <input
                    type="checkbox"
                    checked={ePerms.has(p.code)}
                    disabled={!canManage}
                    onchange={() => togglePerm(p.code)}
                  />
                  {p.description || p.code}
                  {#if p.sensitive}<Badge tone="warning">sensitive</Badge>{/if}
                </label>
              {/each}
            </div>
          </div>
        {/each}
      </div>

      {#if canManage}
        <Button onclick={save} loading={saving} block>Save role</Button>
      {/if}
    </div>
  </Modal>
{/if}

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
  .rname {
    font-weight: 600;
  }
  .rdesc {
    font-size: 0.8rem;
    color: var(--color-text-muted);
  }
  .acts {
    display: inline-flex;
    gap: var(--space-2);
  }
  .eform {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    max-height: 70vh;
    overflow-y: auto;
  }
  .limits {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: var(--space-3);
  }
  .pgroup {
    border: 1px solid var(--color-border);
    border-radius: var(--radius-md);
    padding: var(--space-3);
  }
  .pgroup.off {
    opacity: 0.55;
  }
  .pghead {
    display: flex;
    justify-content: space-between;
    font-weight: 700;
    font-size: 0.85rem;
    margin-bottom: var(--space-2);
  }
  .mini-acts button {
    border: none;
    background: none;
    color: var(--accent, #38bdf8);
    cursor: pointer;
    font-size: 0.8rem;
  }
  .plist {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 4px var(--space-3);
  }
  .pitem {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    font-size: 0.85rem;
  }
  .dim {
    color: var(--color-text-muted);
    font-weight: 400;
  }
</style>
