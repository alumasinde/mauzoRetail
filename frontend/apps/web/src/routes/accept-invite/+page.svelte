<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import { Button, TextField } from '@mauzoretail/ui';
  import { onMount } from 'svelte';
  import { page } from '$app/state';
  import { resolve } from '$app/paths';
  import { api } from '#lib/api.ts';

  interface Preview {
    email: string;
    name: string;
    role: string;
    tenant: string;
  }

  let preview = $state<Preview | null>(null);
  let password = $state('');
  let confirm = $state('');
  let loading = $state(false);
  let done = $state(false);
  let error = $state<string | null>(null);

  const token = $derived(page.url.searchParams.get('token') ?? '');

  onMount(async () => {
    if (!token) return;
    try {
      preview = await api.get<Preview>(`/api/v1/t/auth/invitations/${token}`);
    } catch (e) {
      error = e instanceof ApiError ? e.message : 'This invitation link is invalid or has expired.';
    }
  });

  async function submit() {
    if (password !== confirm) {
      error = 'Passwords do not match.';
      return;
    }
    loading = true;
    error = null;
    try {
      await api.post('/api/v1/t/auth/invitations/accept', { token, password });
      done = true;
    } catch (e) {
      error = e instanceof ApiError ? e.message : 'Could not accept the invitation.';
    } finally {
      loading = false;
    }
  }
</script>

<div class="wrap">
  <div class="card">
    <h1>Join your team</h1>
    {#if done}
      <p class="muted">
        You're in. Sign in with <strong>{preview?.email}</strong> and your new password.
      </p>
      <a class="link" href={resolve('/login')}>Sign in</a>
    {:else if error && !preview}
      <p class="error">{error}</p>
      <a class="link" href={resolve('/login')}>Back to sign in</a>
    {:else if !preview}
      <p class="muted">Loading invitation…</p>
    {:else}
      <p class="muted">
        <strong>{preview.name}</strong>, you've been invited to
        <strong>{preview.tenant}</strong> as <strong>{preview.role}</strong>. Set a password to activate your
        account.
      </p>
      <form
        class="form"
        onsubmit={(e) => {
          e.preventDefault();
          submit();
        }}
      >
        <TextField
          label="Password"
          type="password"
          bind:value={password}
          required
          autocomplete="new-password"
        />
        <TextField
          label="Confirm password"
          type="password"
          bind:value={confirm}
          required
          autocomplete="new-password"
        />
        {#if error}<p class="error">{error}</p>{/if}
        <Button type="submit" {loading} block>Accept invitation</Button>
      </form>
    {/if}
  </div>
</div>

<style>
  .wrap {
    display: grid;
    place-items: center;
    min-height: 100vh;
    padding: var(--space-4);
  }
  .card {
    width: 100%;
    max-width: 400px;
    background: var(--color-surface);
    border: 1px solid var(--color-border);
    border-radius: var(--radius-lg);
    padding: var(--space-6);
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
  }
  .form {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
  }
  h1 {
    font-size: 1.1rem;
    margin: 0;
  }
  .muted {
    color: var(--color-text-muted, #64748b);
    font-size: 0.9rem;
    margin: 0;
  }
  .error {
    color: var(--color-danger, #dc2626);
    font-size: 0.85rem;
    margin: 0;
  }
  .link {
    align-self: center;
    color: var(--accent, #0284c7);
    font-size: 0.85rem;
    text-decoration: none;
  }
</style>
