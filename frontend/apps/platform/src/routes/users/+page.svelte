<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import { Badge, Button, DataTable, Modal, Pager, TextField, toast } from '@mauzoretail/ui';
  import type { Column } from '@mauzoretail/ui';
  import type { PlatformUser } from '@mauzoretail/types';
  import { onMount } from 'svelte';
  import { api } from '#lib/api.ts';
  import { auth } from '#lib/auth.svelte.ts';

  const P = '/api/v1/platform/users';
  const ROLES = [
    { code: 'super_admin', label: 'Super admin' },
    { code: 'support', label: 'Support' },
    { code: 'billing', label: 'Billing' },
  ];
  const cols: Column[] = [
    { key: 'name', label: 'Name' },
    { key: 'email', label: 'Email' },
    { key: 'role', label: 'Role' },
    { key: 'status', label: 'Status' },
    { key: 'last_login_at', label: 'Last sign-in' },
    { key: 'actions', label: '', align: 'right' },
  ];

  let rows = $state<PlatformUser[]>([]);
  let total = $state(0);
  let p = $state(1);
  let loading = $state(true);
  let canManage = $derived(auth.can('platform.staff.manage'));

  let createOpen = $state(false);
  let firstName = $state('');
  let middleName = $state('');
  let lastName = $state('');
  let email = $state('');
  let password = $state('');
  let role = $state('support');
  let busy = $state(false);

  let pwTarget = $state<PlatformUser | null>(null);
  let pwOpen = $state(false);
  let newPw = $state('');

  onMount(load);

  async function load() {
    loading = true;
    try {
      const res = await api.list<PlatformUser>(P, { page: p, per_page: 25 });
      rows = res.data;
      total = res.meta.total;
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Could not load staff.');
    } finally {
      loading = false;
    }
  }

  async function create() {
    busy = true;
    try {
      await api.post(P, {
        first_name: firstName.trim(),
        middle_name: middleName.trim(),
        last_name: lastName.trim(),
        email: email.trim(),
        password,
        role,
      });
      toast.success(`${firstName.trim()} ${lastName.trim()} added.`);
      createOpen = false;
      firstName = middleName = lastName = email = password = '';
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Create failed.');
    } finally {
      busy = false;
    }
  }

  async function setStatus(u: PlatformUser, status: 'active' | 'disabled') {
    try {
      await api.post(`${P}/${u.id}/${status === 'active' ? 'enable' : 'disable'}`);
      toast.error(`${u.name} ${status === 'active' ? 'enabled' : 'disabled'}.`);
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Status change failed.');
    }
  }

  async function setPassword() {
    if (!pwTarget) return;
    busy = true;
    try {
      await api.post(`${P}/${pwTarget.id}/password`, { password: newPw });
      toast.error(`Password reset for ${pwTarget.name}.`);
      pwOpen = false;
      pwTarget = null;
      newPw = '';
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Reset failed.');
    } finally {
      busy = false;
    }
  }

  function fmt(dt?: string): string {
    return dt ? new Date(dt).toLocaleString() : '—';
  }
</script>

<div class="page">
  <div class="head">
    <h1>Platform staff</h1>
    {#if canManage}<Button onclick={() => (createOpen = true)}>New operator</Button>{/if}
  </div>

  <DataTable columns={cols} {rows} rowKey={(u) => u.id} {loading} empty="No operators yet.">
    {#snippet cell(u: PlatformUser, col: Column)}
      {#if col.key === 'role'}
        {ROLES.find((r) => r.code === u.role)?.label ?? u.role}
      {:else if col.key === 'status'}
        <Badge tone={u.status === 'active' ? 'success' : 'danger'}>{u.status}</Badge>
      {:else if col.key === 'last_login_at'}
        {fmt(u.last_login_at)}
      {:else if col.key === 'actions' && canManage && u.id !== auth.user?.id}
        <span class="acts">
          <Button
            variant="ghost"
            onclick={() => {
              pwTarget = u;
              pwOpen = true;
            }}
          >
            Reset password
          </Button>
          {#if u.status === 'active'}
            <Button variant="ghost" onclick={() => setStatus(u, 'disabled')}>Disable</Button>
          {:else}
            <Button variant="ghost" onclick={() => setStatus(u, 'active')}>Enable</Button>
          {/if}
        </span>
      {:else}
        {(u as unknown as Record<string, unknown>)[col.key] ?? ''}
      {/if}
    {/snippet}
  </DataTable>

  <Pager
    page={p}
    perPage={25}
    {total}
    onpage={(n) => {
      p = n;
      load();
    }}
  />
</div>

<Modal bind:open={createOpen} title="New platform operator">
  <form
    class="form"
    onsubmit={(e) => {
      e.preventDefault();
      create();
    }}
  >
    <TextField label="First name" bind:value={firstName} required />
    <TextField label="Middle name (optional)" bind:value={middleName} />
    <TextField label="Last name" bind:value={lastName} required />
    <TextField label="Email" type="email" bind:value={email} required />
    <TextField
      label="Temporary password"
      type="password"
      bind:value={password}
      required
      autocomplete="new-password"
    />
    <label class="field">
      <span>Role</span>
      <select bind:value={role}>
        {#each ROLES as r (r.code)}<option value={r.code}>{r.label}</option>{/each}
      </select>
    </label>
    <Button type="submit" loading={busy} block>Create operator</Button>
  </form>
</Modal>

<Modal bind:open={pwOpen} title="Reset password — {pwTarget?.name}">
  {#if pwTarget}
    <form
      class="form"
      onsubmit={(e) => {
        e.preventDefault();
        setPassword();
      }}
    >
      <TextField
        label="New password"
        type="password"
        bind:value={newPw}
        required
        autocomplete="new-password"
      />
      <Button type="submit" loading={busy} block>Set password</Button>
    </form>
  {/if}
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
  .acts {
    display: inline-flex;
    gap: var(--space-2);
  }
  .form {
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
</style>
