<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import { Button, TextField } from '@mauzoretail/ui';
  import { goto } from '$app/navigation';
  import { resolve } from '$app/paths';
  import { auth } from '#lib/auth.svelte.ts';
  import { onMount } from 'svelte';

  let slug = $state('');
  let identity = $state('');
  let password = $state('');
  let ticket = $state<string | null>(null);
  let code = $state('');
  let loading = $state(false);
  let error = $state<string | null>(null);

  onMount(() => {
    slug = auth.tenantSlug;
  });

  async function submit() {
    loading = true;
    error = null;
    try {
      const res = await auth.login(slug, identity, password);
      if (res.mfa_required && res.ticket) {
        ticket = res.ticket;
        return;
      }
      goto(resolve('/'));
    } catch (e) {
      error = e instanceof ApiError ? e.message : 'Sign-in failed.';
    } finally {
      loading = false;
    }
  }

  async function verify() {
    loading = true;
    error = null;
    try {
      await auth.verifyMFA(ticket!, code.trim());
      goto(resolve('/'));
    } catch (e) {
      error = e instanceof ApiError ? e.message : 'Verification failed.';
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
      if (ticket) verify();
      else submit();
    }}
  >
    <div class="brand">
      <strong>Mauzo<span>Retail</span></strong>
      <span>Back office</span>
    </div>

    {#if ticket === null}
      <h1>Sign in</h1>
      <TextField label="Company code" bind:value={slug} required autocapitalize="off" hint="e.g. demo" />
      <TextField label="Email" bind:value={identity} required autocomplete="username" />
      <TextField
        label="Password"
        type="password"
        bind:value={password}
        required
        autocomplete="current-password"
      />
      {#if error}<p class="error">{error}</p>{/if}
      <Button type="submit" {loading} block>Sign in</Button>
      <a class="link" href={resolve('/forgot-password')}>Forgot password?</a>
    {:else}
      <h1>Two-factor code</h1>
      <p class="muted">Enter the 6-digit code from your authenticator app, or a recovery code.</p>
      <TextField label="Code" bind:value={code} required inputmode="numeric" autocomplete="one-time-code" />
      {#if error}<p class="error">{error}</p>{/if}
      <Button type="submit" {loading} block>Verify</Button>
      <button
        class="link"
        type="button"
        onclick={() => {
          ticket = null;
          code = '';
          error = null;
        }}
      >
        Back
      </button>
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
    box-shadow: var(--shadow-md);
    padding: var(--space-6);
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
  }
  .brand {
    font-weight: 800;
    font-size: 1.2rem;
  }
  .brand strong span {
    color: var(--accent, #38bdf8);
  }
  .brand > span {
    display: block;
    font-size: 0.8rem;
    font-weight: 500;
    color: var(--color-text-muted, #64748b);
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
    background: none;
    border: 0;
    cursor: pointer;
    padding: 0;
  }
  .link:hover {
    text-decoration: underline;
  }
</style>
