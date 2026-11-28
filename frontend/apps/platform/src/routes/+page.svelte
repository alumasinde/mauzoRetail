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

<h1>Platform overview</h1>
<p class="muted">Tenant analytics and platform KPIs arrive in Phase 1.</p>
{#if error}<StatusDot status="error" label={error} />{:else if !health}<Spinner />{:else}<StatusDot
    status={health.status === 'ok' ? 'ok' : 'warn'}
    label="API v{health.version}"
  />{/if}

<style>
  .muted {
    color: var(--text-muted, #64748b);
  }
</style>
