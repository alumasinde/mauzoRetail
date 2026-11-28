<script lang="ts">
  // Business types & profile templates — the profile-engine catalogue tenants
  // pick at onboarding (guide.md §7). Profiles are defaults, not cages.
  import { onMount } from 'svelte';
  import { fly } from 'svelte/transition';
  import { Badge, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';

  const P = '/api/v1/platform';

  interface BType {
    code: string;
    name: string;
  }
  interface ProfileDef {
    modules: string[];
    categories: string[];
    settings: Record<string, unknown>;
    receipt_template: string;
    pos_layout: Record<string, unknown>;
  }
  interface Profile {
    id: string;
    business_type: string;
    name: string;
    is_default: boolean;
    definition: ProfileDef;
    updated_at: string;
  }

  let types = $state<BType[]>([]);
  let profiles = $state<Profile[]>([]);
  let sel = $state('');
  let loading = $state(true);

  const shown = $derived(sel ? profiles.filter((p) => p.business_type === sel) : profiles);
  const typeName = $derived((code: string) => types.find((t) => t.code === code)?.name ?? code);

  onMount(async () => {
    try {
      [types, profiles] = await Promise.all([
        api.get<BType[]>(`${P}/business-types`),
        api.get<Profile[]>(`${P}/business-profiles`),
      ]);
    } catch (e) {
      toast.error(e instanceof Error ? e.message : 'Load failed');
    } finally {
      loading = false;
    }
  });
</script>

<svelte:head><title>Modules & profiles — Mauzo Retail</title></svelte:head>

<div class="page">
  <header>
    <div>
      <h1>Business profiles</h1>
      <p class="sub">Templates that seed a tenant's modules, categories and settings</p>
    </div>
  </header>

  <div class="tabs">
    <button class:active={sel === ''} onclick={() => (sel = '')}>All <em>{profiles.length}</em></button>
    {#each types as t (t.code)}
      <button class:active={sel === t.code} onclick={() => (sel = t.code)}>{t.name}</button>
    {/each}
  </div>

  {#if loading}
    <p class="empty">Loading…</p>
  {:else}
    <div class="cards">
      {#each shown as p (p.id)}
        <div class="card" in:fly={{ y: 8, duration: 150 }}>
          <header>
            <strong>{p.name}</strong>
            {#if p.is_default}<Badge tone="info">Default</Badge>{/if}
          </header>
          <span class="type">{typeName(p.business_type)}</span>
          <div class="chips">
            {#each p.definition.modules as m (m)}<span class="chip">{m}</span>{/each}
          </div>
          <p class="muted">Categories: {p.definition.categories.join(', ') || '—'}</p>
          <p class="muted">Receipt: {p.definition.receipt_template}</p>
        </div>
      {:else}
        <p class="empty">No profiles for this type.</p>
      {/each}
    </div>
  {/if}
</div>

<style>
  .page {
    max-width: 1000px;
  }
  h1 {
    margin: 0;
    font-size: 1.4rem;
  }
  .sub {
    margin: 0.2rem 0 1.25rem;
    color: var(--color-text-muted, #64748b);
    font-size: 0.85rem;
  }
  .tabs {
    display: flex;
    gap: 0.25rem;
    flex-wrap: wrap;
    border-bottom: 1px solid var(--color-border, #e2e8f0);
    margin-bottom: 1.25rem;
  }
  .tabs button {
    border: 0;
    background: none;
    padding: 0.55rem 0.9rem;
    font-size: 0.85rem;
    cursor: pointer;
    color: var(--color-text-muted, #64748b);
    border-bottom: 2px solid transparent;
  }
  .tabs button.active {
    color: var(--color-primary, #2563eb);
    border-bottom-color: var(--color-primary, #2563eb);
    font-weight: 600;
  }
  .tabs em {
    font-style: normal;
    font-size: 0.7rem;
    background: var(--color-surface-2, #f1f5f9);
    padding: 0.1rem 0.4rem;
    border-radius: 999px;
    margin-left: 0.3rem;
  }
  .cards {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
    gap: 1rem;
  }
  .card {
    background: var(--color-surface, #fff);
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 0.75rem;
    padding: 1rem 1.15rem;
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }
  .card header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  .type {
    font-size: 0.72rem;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--color-primary, #2563eb);
    font-weight: 700;
  }
  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: 0.3rem;
  }
  .chip {
    font-size: 0.7rem;
    background: var(--color-surface-2, #f1f5f9);
    padding: 0.15rem 0.5rem;
    border-radius: 999px;
    color: var(--color-text-muted, #475569);
  }
  .muted {
    margin: 0;
    font-size: 0.78rem;
    color: var(--color-text-muted, #64748b);
  }
  .empty {
    color: var(--color-text-muted, #64748b);
    padding: 2rem 0;
  }
</style>
