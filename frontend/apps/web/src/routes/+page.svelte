<script lang="ts">
  import { onMount } from 'svelte';
  import { StatusDot, Spinner } from '@mauzoretail/ui';
  import type { HealthStatus } from '@mauzoretail/types';
  import { api } from '#lib/api.ts';

  let health = $state<HealthStatus | null>(null);
  let error = $state<string | null>(null);

  onMount(async () => {
    try {
      health = await api.get<HealthStatus>('/readyz');
    } catch {
      error = 'API unreachable — is the backend running on :8080?';
    }
  });
</script>

<h1>Dashboard</h1>
<p class="muted">Owner/manager KPIs arrive with the dashboard module (Phase 12).</p>

<section class="card">
  <h2>API status</h2>
  {#if error}
    <StatusDot status="error" label={error} />
  {:else if !health}
    <Spinner />
  {:else}
    <StatusDot status={health.status === 'ok' ? 'ok' : 'warn'} label="API v{health.version}" />
    {#if health.checks}
      <ul>
        {#each Object.entries(health.checks) as [name, s] (name)}
          <li>{name}: {s}</li>
        {/each}
      </ul>
    {/if}
  {/if}
</section>

<style>
  h1 {
    margin: 0 0 var(--space-2, 0.5rem);
  }
  .muted {
    color: var(--text-muted, #64748b);
  }
  .card {
    background: #fff;
    border-radius: 8px;
    padding: var(--space-4, 1rem);
    max-width: 480px;
    box-shadow: 0 1px 3px rgb(0 0 0 / 8%);
  }
  h2 {
    font-size: 1rem;
    margin-top: 0;
  }
</style>
