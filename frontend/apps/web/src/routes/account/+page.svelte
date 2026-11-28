<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import { Badge, Button, DataTable, Modal, TextField, toast } from '@mauzoretail/ui';
  import type { Column } from '@mauzoretail/ui';
  import type { AuthSession, HistoryEntry, MFAEnableResponse, MFASetupResponse } from '@mauzoretail/types';
  import { onMount } from 'svelte';
  import { api } from '#lib/api.ts';
  import { auth } from '#lib/auth.svelte.ts';

  const AUTH = '/api/v1/t/auth';
  const sessCols: Column[] = [
    { key: 'current', label: '' },
    { key: 'ip_address', label: 'IP' },
    { key: 'user_agent', label: 'Device' },
    { key: 'created_at', label: 'Signed in' },
    { key: 'last_used_at', label: 'Last used' },
    { key: 'actions', label: '', align: 'right' },
  ];
  const histCols: Column[] = [
    { key: 'created_at', label: 'When' },
    { key: 'success', label: 'Result' },
    { key: 'identity', label: 'Identity' },
    { key: 'ip_address', label: 'IP' },
  ];

  let sessions = $state<AuthSession[]>([]);
  let history = $state<HistoryEntry[]>([]);
  let loading = $state(true);

  // MFA flow state.
  let mfaOpen = $state(false);
  let mfaSetup = $state<MFASetupResponse | null>(null);
  let mfaCode = $state('');
  let mfaPassword = $state('');
  let recovery = $state<string[] | null>(null);
  let mfaBusy = $state(false);

  onMount(load);

  async function load() {
    loading = true;
    try {
      const [s, h] = await Promise.all([
        api.get<AuthSession[]>(`${AUTH}/sessions`),
        api.get<HistoryEntry[]>(`${AUTH}/history`),
      ]);
      sessions = s;
      history = h;
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Could not load account data.');
    } finally {
      loading = false;
    }
  }

  async function startMFA() {
    mfaBusy = true;
    try {
      mfaSetup = await api.post<MFASetupResponse>(`${AUTH}/mfa/setup`);
      recovery = null;
      mfaOpen = true;
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'MFA setup failed.');
    } finally {
      mfaBusy = false;
    }
  }

  async function enableMFA() {
    mfaBusy = true;
    try {
      const res = await api.post<MFAEnableResponse>(`${AUTH}/mfa/enable`, { code: mfaCode.trim() });
      recovery = res.recovery_codes;
      await auth.refresh();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Verification failed.');
    } finally {
      mfaBusy = false;
    }
  }

  async function disableMFA() {
    mfaBusy = true;
    try {
      await api.post(`${AUTH}/mfa/disable`, { password: mfaPassword });
      toast.success('Two-factor authentication disabled.');
      mfaPassword = '';
      await auth.refresh();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Disable failed.');
    } finally {
      mfaBusy = false;
    }
  }

  async function revokeSession(s: AuthSession) {
    try {
      await api.del(`${AUTH}/sessions/${s.id}`);
      toast.error('Session signed out.');
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Revoke failed.');
    }
  }

  function fmt(dt?: string): string {
    return dt ? new Date(dt).toLocaleString() : '—';
  }
</script>

<div class="page">
  <h1>Account</h1>

  <section class="card">
    <h2>Profile</h2>
    <dl class="kv">
      <dt>Name</dt>
      <dd>{auth.user?.name}</dd>
      <dt>Email</dt>
      <dd>{auth.user?.identity}</dd>
      <dt>Role</dt>
      <dd>{auth.user?.role_name ?? auth.user?.role}</dd>
      <dt>Business</dt>
      <dd>{auth.user?.tenant?.name}</dd>
    </dl>
  </section>

  <section class="card">
    <h2>Two-factor authentication</h2>
    {#if auth.user?.mfa_enabled}
      <p class="muted">TOTP is enabled on this account.</p>
      <form
        class="row"
        onsubmit={(e) => {
          e.preventDefault();
          disableMFA();
        }}
      >
        <TextField label="Confirm with your password" type="password" bind:value={mfaPassword} required />
        <Button type="submit" variant="danger" loading={mfaBusy}>Disable MFA</Button>
      </form>
    {:else}
      <p class="muted">Add an authenticator app for a second sign-in step.</p>
      <Button loading={mfaBusy} onclick={startMFA}>Set up MFA</Button>
    {/if}
  </section>

  <section class="card">
    <h2>Sessions</h2>
    <DataTable columns={sessCols} rows={sessions} rowKey={(s) => s.id} {loading} empty="No sessions.">
      {#snippet cell(s: AuthSession, col: Column)}
        {#if col.key === 'current'}
          {#if s.current}<Badge tone="info">This device</Badge>{/if}
        {:else if col.key === 'created_at' || col.key === 'last_used_at'}
          {fmt(col.key === 'created_at' ? s.created_at : s.last_used_at)}
        {:else if col.key === 'actions' && !s.current}
          <Button variant="ghost" onclick={() => revokeSession(s)}>Sign out</Button>
        {:else}
          {(s as unknown as Record<string, unknown>)[col.key] ?? '—'}
        {/if}
      {/snippet}
    </DataTable>
  </section>

  <section class="card">
    <h2>Sign-in history</h2>
    <DataTable
      columns={histCols}
      rows={history}
      rowKey={(h) => h.created_at + h.identity}
      {loading}
      empty="No history."
    >
      {#snippet cell(h: HistoryEntry, col: Column)}
        {#if col.key === 'created_at'}
          {fmt(h.created_at)}
        {:else if col.key === 'success'}
          <Badge tone={h.success ? 'success' : 'danger'}>
            {h.success ? 'success' : (h.failure_reason ?? 'failed')}
          </Badge>
        {:else}
          {(h as unknown as Record<string, unknown>)[col.key] ?? '—'}
        {/if}
      {/snippet}
    </DataTable>
  </section>
</div>

<Modal bind:open={mfaOpen} title="Set up two-factor authentication">
  {#if recovery}
    <p class="muted">Save these recovery codes somewhere safe — each works once if you lose your device.</p>
    <ul class="codes">
      {#each recovery as c (c)}<li><code>{c}</code></li>{/each}
    </ul>
    <Button block onclick={() => (mfaOpen = false)}>Done</Button>
  {:else if mfaSetup}
    <p class="muted">Add this secret to your authenticator app (manual entry):</p>
    <code class="secret">{mfaSetup.secret}</code>
    <p class="muted small">Issuer: MauzoRetail · TOTP · 30-second codes</p>
    <form
      class="row"
      onsubmit={(e) => {
        e.preventDefault();
        enableMFA();
      }}
    >
      <TextField
        label="6-digit code"
        bind:value={mfaCode}
        required
        inputmode="numeric"
        autocomplete="one-time-code"
      />
      <Button type="submit" loading={mfaBusy}>Enable</Button>
    </form>
  {/if}
</Modal>

<style>
  .page {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    max-width: 900px;
  }
  h1 {
    margin: 0;
    font-size: 1.3rem;
  }
  h2 {
    margin: 0 0 var(--space-2);
    font-size: 1rem;
  }
  .card {
    background: var(--color-surface);
    border: 1px solid var(--color-border);
    border-radius: var(--radius-md);
    padding: var(--space-4);
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }
  .kv {
    display: grid;
    grid-template-columns: 120px 1fr;
    gap: var(--space-2) var(--space-4);
    margin: 0;
  }
  .kv dt {
    color: var(--color-text-muted, #64748b);
  }
  .kv dd {
    margin: 0;
    font-weight: 500;
  }
  .muted {
    color: var(--color-text-muted, #64748b);
    font-size: 0.85rem;
    margin: 0;
  }
  .row {
    display: flex;
    gap: var(--space-3);
    align-items: end;
  }
  .secret {
    align-self: center;
    font-size: 0.95rem;
    letter-spacing: 0.08em;
    padding: var(--space-2) var(--space-3);
    background: var(--color-surface-muted);
    border-radius: 6px;
  }
  .small {
    font-size: 0.75rem;
  }
  .codes {
    columns: 2;
    margin: 0;
    padding-left: var(--space-5);
  }
</style>
