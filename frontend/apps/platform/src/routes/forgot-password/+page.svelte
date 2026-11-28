<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import { Button, TextField } from '@mauzoretail/ui';
  import { resolve } from '$app/paths';
  import { api } from '#lib/api.ts';

  let email = $state('');
  let loading = $state(false);
  let sent = $state(false);
  let error = $state<string | null>(null);

  async function submit() {
    loading = true;
    error = null;
    try {
      await api.post('/api/v1/platform/auth/password/forgot', { identity: email.trim() });
      sent = true;
    } catch (e) {
      error = e instanceof ApiError ? e.message : 'Request failed.';
    } finally {
      loading = false;
    }
  }
</script>

<div class="wrap">
  <form
    class="card"
    onsubmit={(e) => {
      e.preventDefault();
      submit();
    }}
  >
    <h1>Reset your password</h1>
    {#if sent}
      <p class="muted">If that account exists we sent a reset link. Check your email.</p>
      <a class="link" href={resolve('/login')}>Back to sign in</a>
    {:else}
      <TextField label="Email" bind:value={email} required autocomplete="username" />
      {#if error}<p class="error">{error}</p>{/if}
      <Button type="submit" {loading} block>Send reset link</Button>
      <a class="link" href={resolve('/login')}>Back to sign in</a>
    {/if}
  </form>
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
    max-width: 380px;
    background: var(--color-surface);
    border: 1px solid var(--color-border);
    border-radius: var(--radius-lg);
    padding: var(--space-6);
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
    font-size: 0.85rem;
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
