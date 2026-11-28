<script lang="ts">
  import { StatusDot } from '@mauzoretail/ui';
  import type { PosRuntime } from './runtime';

  // Placeholder till surface (Phase 7 builds the real checkout). It proves the
  // one-UI-two-runtimes seam: the same screen renders inside MauzoRetailPOS.exe
  // (WailsRuntime) and the back-office /pos module (HttpRuntime).
  let { runtime }: { runtime: PosRuntime } = $props();
</script>

<div class="till">
  <header>
    <h1>Mauzo Retail — POS</h1>
    <StatusDot
      status={runtime.capabilities.offline_sales ? 'ok' : 'warn'}
      label={runtime.surface === 'exe' ? 'Offline-capable' : 'Online only'}
    />
  </header>
  <p class="surface">
    Surface: <strong>{runtime.surface === 'exe' ? 'MauzoRetailPOS.exe' : 'web module'}</strong>
  </p>
</div>

<style>
  .till {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 100vh;
    gap: var(--space-4, 1rem);
    color: var(--text, #1a1a1a);
  }
  header {
    display: flex;
    align-items: center;
    gap: var(--space-3, 0.75rem);
  }
</style>
