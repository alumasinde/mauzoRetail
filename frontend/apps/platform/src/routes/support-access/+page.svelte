<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import { Badge, Button, DataTable, Modal, TextField, toast } from '@mauzoretail/ui';
  import type { Column } from '@mauzoretail/ui';
  import type { SupportGrant, SupportOpenResponse, Tenant } from '@mauzoretail/types';
  import { onMount } from 'svelte';
  import { api } from '#lib/api.ts';
  import { auth } from '#lib/auth.svelte.ts';

  const P = '/api/v1/platform/support-access';
  const cols: Column[] = [
    { key: 'tenant_name', label: 'Tenant' },
    { key: 'reason', label: 'Reason' },
    { key: 'granted_at', label: 'Granted' },
    { key: 'expires_at', label: 'Expires' },
    { key: 'live', label: 'State' },
    { key: 'actions', label: '', align: 'right' },
  ];

  let rows = $state<SupportGrant[]>([]);
  let tenants = $state<Tenant[]>([]);
  let loading = $state(true);
  let canRequest = $derived(auth.can('platform.support_access.request'));

  let createOpen = $state(false);
  let tenantId = $state('');
  let reason = $state('');
  let minutes = $state(60);
  let busy = $state(false);

  let openedToken = $state<string | null>(null);
  let tokenOpen = $state(false);

  onMount(async () => {
    await load();
    try {
      const t = await api.list<Tenant>('/api/v1/platform/tenants', { per_page: 100 });
      tenants = t.data;
      if (tenants[0]) tenantId = tenants[0].id;
    } catch {
      tenants = [];
    }
  });

  async function load() {
    loading = true;
    try {
      rows = await api.get<SupportGrant[]>(P);
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Could not load grants.');
    } finally {
      loading = false;
    }
  }

  async function create() {
    busy = true;
    try {
      await api.post(P, { tenant: tenantId, reason: reason.trim(), minutes });
      toast.success('Grant created.');
      createOpen = false;
      reason = '';
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Create failed.');
    } finally {
      busy = false;
    }
  }

  async function openSession(g: SupportGrant) {
    try {
      const res = await api.post<SupportOpenResponse>(`${P}/${g.id}/open`);
      openedToken = res.token;
      tokenOpen = true;
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Open failed.');
    }
  }

  async function revoke(g: SupportGrant) {
    try {
      await api.del(`${P}/${g.id}`);
      toast.error('Grant revoked — session closed.');
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Revoke failed.');
    }
  }

  async function copyToken() {
    try {
      await navigator.clipboard.writeText(openedToken ?? '');
      toast.error('Token copied.');
    } catch {
      toast.error('Copy failed — select and copy manually.');
    }
  }

  function fmt(dt: string): string {
    return new Date(dt).toLocaleString();
  }
</script>

<div class="page">
  <div class="head">
    <h1>Support access</h1>
    {#if canRequest}<Button onclick={() => (createOpen = true)}>New grant</Button>{/if}
  </div>
  <p class="muted">
    Grants open a time-boxed, read-only session inside a tenant — every open and read is audited. Access is
    never implicit.
  </p>

  <DataTable columns={cols} {rows} rowKey={(g) => g.id} {loading} empty="No grants yet.">
    {#snippet cell(g: SupportGrant, col: Column)}
      {#if col.key === 'granted_at' || col.key === 'expires_at'}
        {fmt(col.key === 'granted_at' ? g.granted_at : g.expires_at)}
      {:else if col.key === 'live'}
        <Badge tone={g.live ? 'success' : 'neutral'}>{g.live ? 'live' : 'closed'}</Badge>
      {:else if col.key === 'actions' && g.live && canRequest}
        <span class="acts">
          <Button variant="ghost" onclick={() => openSession(g)}>Open session</Button>
          <Button variant="ghost" onclick={() => revoke(g)}>Revoke</Button>
        </span>
      {:else}
        {(g as unknown as Record<string, unknown>)[col.key] ?? ''}
      {/if}
    {/snippet}
  </DataTable>
</div>

<Modal bind:open={createOpen} title="New support grant">
  <form
    class="form"
    onsubmit={(e) => {
      e.preventDefault();
      create();
    }}
  >
    <label class="field">
      <span>Tenant</span>
      <select bind:value={tenantId} required>
        {#each tenants as t (t.id)}<option value={t.id}>{t.name} ({t.slug})</option>{/each}
      </select>
    </label>
    <TextField
      label="Reason (audited)"
      bind:value={reason}
      required
      hint="e.g. ticket #1234 — can't print receipts"
    />
    <label class="field">
      <span>Duration (minutes, max 480)</span>
      <input type="number" min="15" max="480" bind:value={minutes} />
    </label>
    <Button type="submit" loading={busy} block>Create grant</Button>
  </form>
</Modal>

<Modal bind:open={tokenOpen} title="Support session opened">
  <p class="muted">
    This token opens a <strong>read-only</strong> session in the tenant's web app. Present it as
    <code>Authorization: Bearer</code> on <code>/api/v1/t/*</code> — it dies with the grant.
  </p>
  <code class="token">{openedToken}</code>
  <Button block onclick={copyToken}>Copy token</Button>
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
    margin: 0;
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
  .field select,
  .field input {
    font: inherit;
    padding: var(--space-2);
    border: 1px solid var(--color-border);
    border-radius: var(--radius-md);
  }
  .token {
    display: block;
    word-break: break-all;
    padding: var(--space-3);
    background: var(--color-surface-muted);
    border-radius: 6px;
    font-size: 0.8rem;
    margin-bottom: var(--space-3);
  }
</style>
