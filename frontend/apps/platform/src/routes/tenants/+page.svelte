<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import { Badge, Button, DataTable, Modal, Pager, TextField, toast } from '@mauzoretail/ui';
  import type { Column } from '@mauzoretail/ui';
  import type { Tenant } from '@mauzoretail/types';
  import { onMount } from 'svelte';
  import { api } from '#lib/api.ts';
  import { auth } from '#lib/auth.svelte.ts';

  const P = '/api/v1/platform';
  const cols: Column[] = [
    { key: 'name', label: 'Business' },
    { key: 'slug', label: 'Code' },
    { key: 'status', label: 'Status' },
    { key: 'created_at', label: 'Created' },
    { key: 'actions', label: '', align: 'right' },
  ];

  let rows = $state<Tenant[]>([]);
  let total = $state(0);
  let p = $state(1);
  let loading = $state(true);
  let canManage = $derived(auth.can('platform.tenant.manage'));

  let createOpen = $state(false);
  let name = $state('');
  let slug = $state('');
  let email = $state('');
  let phone = $state('');
  let busy = $state(false);

  let suspendTarget = $state<Tenant | null>(null);
  let suspendOpen = $state(false);
  let suspendReason = $state('');

  onMount(load);

  async function load() {
    loading = true;
    try {
      const res = await api.list<Tenant>(`${P}/tenants`, { page: p, per_page: 25 });
      rows = res.data;
      total = res.meta.total;
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Could not load tenants.');
    } finally {
      loading = false;
    }
  }

  async function create() {
    busy = true;
    try {
      await api.post(`${P}/tenants`, {
        name: name.trim(),
        slug: slug.trim().toLowerCase(),
        email: email.trim(),
        phone: phone.trim(),
      });
      toast.success(`${name.trim()} created.`);
      createOpen = false;
      name = slug = email = phone = '';
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Create failed.');
    } finally {
      busy = false;
    }
  }

  async function suspend() {
    if (!suspendTarget) return;
    busy = true;
    try {
      await api.post(`${P}/tenants/${suspendTarget.id}/suspend`, { reason: suspendReason.trim() });
      toast.error(`${suspendTarget.name} suspended.`);
      suspendTarget = null;
      suspendOpen = false;
      suspendReason = '';
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Suspend failed.');
    } finally {
      busy = false;
    }
  }

  async function reactivate(t: Tenant) {
    try {
      await api.post(`${P}/tenants/${t.id}/reactivate`);
      toast.error(`${t.name} reactivated.`);
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Reactivate failed.');
    }
  }
</script>

<div class="page">
  <div class="head">
    <h1>Tenants</h1>
    {#if canManage}<Button onclick={() => (createOpen = true)}>New tenant</Button>{/if}
  </div>

  <DataTable columns={cols} {rows} rowKey={(t) => t.id} {loading} empty="No tenants yet.">
    {#snippet cell(t: Tenant, col: Column)}
      {#if col.key === 'status'}
        <Badge tone={t.status === 'active' ? 'success' : 'danger'}>{t.status}</Badge>
      {:else if col.key === 'created_at'}
        {new Date(t.created_at).toLocaleDateString()}
      {:else if col.key === 'actions' && canManage}
        {#if t.status === 'active'}
          <Button
            variant="ghost"
            onclick={() => {
              suspendTarget = t;
              suspendOpen = true;
            }}
          >
            Suspend
          </Button>
        {:else}
          <Button variant="ghost" onclick={() => reactivate(t)}>Reactivate</Button>
        {/if}
      {:else}
        {(t as unknown as Record<string, unknown>)[col.key] ?? ''}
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

<Modal bind:open={createOpen} title="New tenant">
  <form
    class="form"
    onsubmit={(e) => {
      e.preventDefault();
      create();
    }}
  >
    <TextField label="Business name" bind:value={name} required />
    <TextField
      label="Code (slug)"
      bind:value={slug}
      required
      autocapitalize="off"
      hint="lowercase, digits, hyphens — e.g. demo-shop"
    />
    <TextField label="Contact email (optional)" type="email" bind:value={email} />
    <TextField label="Contact phone (optional)" bind:value={phone} />
    <Button type="submit" loading={busy} block>Create tenant</Button>
  </form>
</Modal>

<Modal bind:open={suspendOpen} title="Suspend {suspendTarget?.name}">
  {#if suspendTarget}
    <p class="muted">
      Suspending signs out every session for this business and blocks sign-in. Staff see "account suspended".
    </p>
    <form
      class="form"
      onsubmit={(e) => {
        e.preventDefault();
        suspend();
      }}
    >
      <TextField label="Reason (shown in audit log)" bind:value={suspendReason} required />
      <Button type="submit" variant="danger" loading={busy} block>Suspend tenant</Button>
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
  .muted {
    color: var(--color-text-muted, #64748b);
    font-size: 0.85rem;
    margin: 0 0 var(--space-3);
  }
  .form {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }
</style>
