<script lang="ts">
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import type { Branch } from '@mauzoretail/types';
  import { PageHeader } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';
  import AdjustmentsPanel from '#lib/inventory/AdjustmentsPanel.svelte';
  import TransfersPanel from '#lib/inventory/TransfersPanel.svelte';
  import CountsPanel from '#lib/inventory/CountsPanel.svelte';

  type Tab = 'adjustments' | 'transfers' | 'counts';
  const TABS: Tab[] = ['adjustments', 'transfers', 'counts'];
  const tabLabels: Record<Tab, string> = {
    adjustments: 'Adjustments',
    transfers: 'Transfers',
    counts: 'Stocktakes',
  };

  let branches = $state<Branch[]>([]);
  let reload = $state(0);
  let tab = $state<Tab>('adjustments');

  function switchTab(t: Tab) {
    // eslint-disable-next-line svelte/no-navigation-without-resolve -- query-only change on this page
    goto(`?tab=${t}`, { replace: true, reset: false });
  }

  $effect(() => {
    const t = page.url.searchParams.get('tab');
    if (TABS.includes(t as Tab)) tab = t as Tab;
  });

  onMount(async () => {
    try {
      branches = await api.get<Branch[]>('/api/v1/t/branches/accessible');
    } catch {
      /* branch picker optional */
    }
  });
</script>

<PageHeader title="Stock documents" sub="Adjustments, branch transfers and stocktakes." icon="clipboard" />

<div class="tabs" role="tablist">
  {#each TABS as t (t)}
    <button
      type="button"
      role="tab"
      aria-selected={tab === t}
      class:active={tab === t}
      onclick={() => switchTab(t)}
    >
      {tabLabels[t]}
    </button>
  {/each}
</div>

{#if tab === 'adjustments'}
  <AdjustmentsPanel {branches} {reload} />
{:else if tab === 'transfers'}
  <TransfersPanel {branches} {reload} />
{:else}
  <CountsPanel {branches} {reload} />
{/if}

<style>
  .tabs {
    display: flex;
    gap: 4px;
    margin-bottom: 16px;
    border-bottom: 1px solid var(--border, #e5e7eb);
  }
  .tabs button {
    padding: 8px 14px;
    border: none;
    background: none;
    font: inherit;
    color: var(--fg-muted, #6b7280);
    cursor: pointer;
    border-bottom: 2px solid transparent;
    margin-bottom: -1px;
  }
  .tabs button.active {
    color: var(--fg, #111827);
    border-bottom-color: var(--accent, #2563eb);
    font-weight: 600;
  }
</style>
