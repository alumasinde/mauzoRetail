<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import { Badge, Button, DataTable, Modal, TextField, toast } from '@mauzoretail/ui';
  import type { Column } from '@mauzoretail/ui';
  import type { Invitation, Member } from '@mauzoretail/types';
  import { onMount } from 'svelte';
  import { SvelteSet } from 'svelte/reactivity';
  import { api } from '#lib/api.ts';
  import { auth } from '#lib/auth.svelte.ts';
  import { rbac, type Role, type BranchGroup } from '#lib/rbac.ts';
  import type { Branch } from '#lib/onboarding.ts';

  const memberCols: Column[] = [
    { key: 'name', label: 'Name' },
    { key: 'email', label: 'Email' },
    { key: 'role', label: 'Role' },
    { key: 'scope', label: 'Branch access' },
    { key: 'status', label: 'Status' },
    { key: 'last_login_at', label: 'Last sign-in' },
    { key: 'actions', label: '', align: 'right' },
  ];
  const inviteCols: Column[] = [
    { key: 'email', label: 'Email' },
    { key: 'name', label: 'Name' },
    { key: 'role', label: 'Role' },
    { key: 'status', label: 'Status' },
    { key: 'expires_at', label: 'Expires' },
    { key: 'actions', label: '', align: 'right' },
  ];

  let members = $state<Member[]>([]);
  let invitations = $state<Invitation[]>([]);
  let roles = $state<Role[]>([]);
  let branches = $state<Branch[]>([]);
  let groups = $state<BranchGroup[]>([]);
  let loading = $state(true);
  let canManage = $derived(auth.can('users.user.manage'));

  let inviteOpen = $state(false);
  let invEmail = $state('');
  let invFirst = $state('');
  let invMiddle = $state('');
  let invLast = $state('');
  let invRole = $state('cashier');
  let inviting = $state(false);

  // Branch-access editor state.
  let accessMember = $state<Member | null>(null);
  let accAll = $state(true);
  let accBranches = new SvelteSet<string>();
  let accGroups = new SvelteSet<string>();
  let savingAccess = $state(false);

  const assignableRoles = $derived(roles.filter((r) => r.code !== 'owner'));

  onMount(load);

  async function load() {
    loading = true;
    try {
      const [m, i, r] = await Promise.all([
        api.list<Member>('/api/v1/t/users'),
        api.list<Invitation>('/api/v1/t/users/invitations'),
        rbac.roles(),
      ]);
      members = m.data;
      invitations = i.data;
      roles = r;
      if (canManage) {
        const [b, g] = await Promise.all([api.list<Branch>('/api/v1/t/branches'), rbac.groups()]);
        branches = b.data;
        groups = g;
      }
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Could not load staff.');
    } finally {
      loading = false;
    }
  }

  async function invite() {
    inviting = true;
    try {
      await api.post('/api/v1/t/users/invitations', {
        email: invEmail.trim(),
        first_name: invFirst.trim(),
        middle_name: invMiddle.trim(),
        last_name: invLast.trim(),
        role: invRole,
      });
      toast.success(`Invitation sent to ${invEmail.trim()}.`);
      inviteOpen = false;
      invEmail = invFirst = invMiddle = invLast = '';
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Invite failed.');
    } finally {
      inviting = false;
    }
  }

  async function revokeInvite(id: string) {
    try {
      await api.del(`/api/v1/t/users/invitations/${id}`);
      toast.success('Invitation revoked.');
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Revoke failed.');
    }
  }

  async function setRole(m: Member, role: string) {
    try {
      await rbac.setMemberRole(m.id, role);
      toast.success(`${m.name} is now ${roleLabel(role)}.`);
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Role change failed.');
    }
  }

  async function setStatus(m: Member, status: 'active' | 'disabled') {
    try {
      await api.post(`/api/v1/t/users/${m.id}/${status === 'active' ? 'enable' : 'disable'}`);
      toast.success(`${m.name} ${status === 'active' ? 'enabled' : 'disabled'}.`);
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Status change failed.');
    }
  }

  function openAccess(m: Member) {
    accessMember = m;
    accAll = m.all_branches;
    accBranches.clear();
    accGroups.clear();
    for (const id of m.branch_ids ?? []) accBranches.add(id);
    for (const id of m.group_ids ?? []) accGroups.add(id);
  }

  function toggle(set: SvelteSet<string>, id: string) {
    if (set.has(id)) set.delete(id);
    else set.add(id);
  }

  async function saveAccess() {
    if (!accessMember) return;
    savingAccess = true;
    try {
      await rbac.setMemberAccess(accessMember.id, {
        all_branches: accAll,
        branch_ids: accAll ? [] : [...accBranches],
        group_ids: accAll ? [] : [...accGroups],
      });
      toast.success(`${accessMember.name}'s branch access updated.`);
      accessMember = null;
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Could not update access.');
    } finally {
      savingAccess = false;
    }
  }

  function scopeLabel(m: Member): string {
    if (m.all_branches) return 'All branches';
    const n = (m.branch_ids?.length ?? 0) + (m.group_ids?.length ?? 0);
    return n === 0 ? 'No branches' : `${n} scope${n > 1 ? 's' : ''}`;
  }

  function roleLabel(code: string): string {
    return roles.find((r) => r.code === code)?.name ?? code;
  }
  function fmt(dt?: string): string {
    return dt ? new Date(dt).toLocaleString() : '—';
  }
</script>

<div class="page">
  <div class="head">
    <h1>Staff</h1>
    {#if canManage}
      <Button onclick={() => (inviteOpen = true)}>Invite staff</Button>
    {/if}
  </div>

  <DataTable columns={memberCols} rows={members} rowKey={(m) => m.id} {loading} empty="No staff yet.">
    {#snippet cell(m: Member, col: Column)}
      {#if col.key === 'role'}
        {roleLabel(m.role)}{#if m.is_owner}
          <Badge>Owner</Badge>{/if}
      {:else if col.key === 'scope'}
        {scopeLabel(m)}
      {:else if col.key === 'status'}
        <Badge tone={m.status === 'active' ? 'success' : 'danger'}>{m.status}</Badge>
      {:else if col.key === 'last_login_at'}
        {fmt(m.last_login_at)}
      {:else if col.key === 'actions' && canManage && !m.is_owner && m.id !== auth.user?.id}
        <span class="acts">
          <select
            class="mini"
            value={m.role}
            onchange={(e) => setRole(m, e.currentTarget.value)}
            aria-label="Change role"
          >
            {#each assignableRoles as r (r.code)}<option value={r.code}>{r.name}</option>{/each}
          </select>
          <Button variant="ghost" onclick={() => openAccess(m)}>Access</Button>
          {#if m.status === 'active'}
            <Button variant="ghost" onclick={() => setStatus(m, 'disabled')}>Disable</Button>
          {:else}
            <Button variant="ghost" onclick={() => setStatus(m, 'active')}>Enable</Button>
          {/if}
        </span>
      {:else}
        {(m as unknown as Record<string, unknown>)[col.key] ?? ''}
      {/if}
    {/snippet}
  </DataTable>

  {#if invitations.length > 0}
    <h2>Pending invitations</h2>
    <DataTable columns={inviteCols} rows={invitations} rowKey={(i) => i.id}>
      {#snippet cell(i: Invitation, col: Column)}
        {#if col.key === 'role'}
          {roleLabel(i.role)}
        {:else if col.key === 'status'}
          <Badge>{i.status}</Badge>
        {:else if col.key === 'expires_at'}
          {fmt(i.expires_at)}
        {:else if col.key === 'actions' && canManage && i.status === 'pending'}
          <Button variant="ghost" onclick={() => revokeInvite(i.id)}>Revoke</Button>
        {:else}
          {(i as unknown as Record<string, unknown>)[col.key] ?? ''}
        {/if}
      {/snippet}
    </DataTable>
  {/if}
</div>

<Modal bind:open={inviteOpen} title="Invite staff">
  <form
    class="iform"
    onsubmit={(e) => {
      e.preventDefault();
      invite();
    }}
  >
    <TextField label="Email" type="email" bind:value={invEmail} required />
    <TextField label="First name" bind:value={invFirst} required />
    <TextField label="Middle name (optional)" bind:value={invMiddle} />
    <TextField label="Last name" bind:value={invLast} required />
    <label class="field">
      <span>Role</span>
      <select bind:value={invRole}>
        {#each assignableRoles as r (r.code)}<option value={r.code}>{r.name}</option>{/each}
      </select>
    </label>
    <Button type="submit" loading={inviting} block>Send invitation</Button>
  </form>
</Modal>

{#if accessMember}
  <Modal open={true} title="Branch access — {accessMember?.name ?? ''}" onclose={() => (accessMember = null)}>
    <div class="iform">
      <label class="chk">
        <input type="checkbox" checked={accAll} onchange={() => (accAll = !accAll)} />
        All branches (including future ones)
      </label>
      {#if !accAll}
        {#if groups.length > 0}
          <div class="sub">Branch groups</div>
          {#each groups as g (g.id)}
            <label class="chk">
              <input type="checkbox" checked={accGroups.has(g.id)} onchange={() => toggle(accGroups, g.id)} />
              {g.name} <span class="dim">({g.branches.join(', ') || 'no branches'})</span>
            </label>
          {/each}
        {/if}
        <div class="sub">Individual branches</div>
        {#each branches as b (b.id)}
          <label class="chk">
            <input
              type="checkbox"
              checked={accBranches.has(b.id)}
              onchange={() => toggle(accBranches, b.id)}
            />
            {b.name}
          </label>
        {/each}
      {/if}
      <Button onclick={saveAccess} loading={savingAccess} block>Save access</Button>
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
  h2 {
    margin: var(--space-4) 0 0;
    font-size: 1rem;
  }
  .acts {
    display: inline-flex;
    gap: var(--space-2);
    align-items: center;
  }
  .mini {
    font: inherit;
    padding: 2px 6px;
    border: 1px solid var(--color-border);
    border-radius: 6px;
  }
  .iform {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }
  .field {
    display: flex;
    flex-direction: column;
    gap: 4px;
    font-size: 0.85rem;
  }
  .field select {
    font: inherit;
    padding: var(--space-2);
    border: 1px solid var(--color-border);
    border-radius: var(--radius-md);
  }
  .chk {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    font-size: 0.9rem;
  }
  .sub {
    font-size: 0.75rem;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--color-text-muted);
    margin-top: var(--space-2);
  }
  .dim {
    color: var(--color-text-muted);
    font-size: 0.8rem;
  }
</style>
