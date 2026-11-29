<script lang="ts">
  import { Till } from '@mauzoretail/pos-ui';
  import { createHttpRuntime } from '#lib/pos/httpRuntime.ts';
  import { api } from '#lib/api.ts';
  import { auth } from '#lib/auth.svelte.ts';
  import { branch } from '#lib/branch.svelte.ts';

  // The POS nav module: same shared screens as MauzoRetailPOS.exe, running on
  // the HttpRuntime (online-first — offline selling is exe-only, ADR 0002).
  //
  // Every browser install registers its own terminal identity; the device key
  // is a stable per-install secret kept in localStorage.
  const KEY = 'mauzo.pos.device_key';

  function deviceKey(): string {
    let k = localStorage.getItem(KEY);
    if (!k) {
      k = 'web-' + crypto.randomUUID();
      localStorage.setItem(KEY, k);
    }
    return k;
  }

  const runtime = createHttpRuntime(api, () => branch.current?.id);
</script>

{#if branch.current}
  <Till
    {runtime}
    branch={{ id: branch.current.id, name: branch.current.name }}
    deviceKey={deviceKey()}
    terminalName="Browser till"
    can={(p) => auth.can(p)}
  />
{:else}
  <div class="pick">Pick a branch to open the till.</div>
{/if}

<style>
  .pick {
    display: grid;
    place-items: center;
    min-height: 60vh;
    color: var(--muted, #6b7280);
  }
</style>
