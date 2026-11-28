<script lang="ts">
  // Plans catalogue — the commercial tiers tenants pick at onboarding.
  import { onMount } from 'svelte';
  import { fly } from 'svelte/transition';
  import { Button, TextField, Badge, Modal, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';

  const P = '/api/v1/platform';

  interface Plan {
    id: string;
    name: string;
    description?: string;
    price_kes: string;
    billing_interval: string;
    modules: string[];
    max_branches: number | null;
    max_users: number | null;
    is_active: boolean;
    sort: number;
  }

  let plans = $state<Plan[]>([]);
  let loading = $state(true);
  let busy = $state(false);
  let editing = $state<Plan | null>(null);
  let form = $state({
    name: '',
    description: '',
    price_kes: '',
    interval: 'monthly',
    modules: '',
    branches: '',
    users: '',
    sort: '0',
  });

  onMount(load);
  async function load() {
    try {
      plans = await api.get<Plan[]>(`${P}/plans`);
    } catch (e) {
      toast.error(e instanceof Error ? e.message : 'Load failed');
    } finally {
      loading = false;
    }
  }

  function openNew() {
    editing = {
      id: '',
      name: '',
      price_kes: '',
      billing_interval: 'monthly',
      modules: [],
      max_branches: null,
      max_users: null,
      is_active: true,
      sort: 0,
    };
    form = {
      name: '',
      description: '',
      price_kes: '',
      interval: 'monthly',
      modules: '',
      branches: '',
      users: '',
      sort: '0',
    };
  }
  function openEdit(p: Plan) {
    editing = p;
    form = {
      name: p.name,
      description: p.description ?? '',
      price_kes: p.price_kes,
      interval: p.billing_interval,
      modules: p.modules.join(', '),
      branches: p.max_branches?.toString() ?? '',
      users: p.max_users?.toString() ?? '',
      sort: String(p.sort),
    };
  }

  async function save() {
    busy = true;
    try {
      const body = {
        name: form.name,
        description: form.description,
        price_kes: form.price_kes,
        billing_interval: form.interval,
        modules: form.modules
          .split(',')
          .map((m) => m.trim())
          .filter(Boolean),
        max_branches: form.branches ? Number(form.branches) : null,
        max_users: form.users ? Number(form.users) : null,
        is_active: true,
        sort: Number(form.sort) || 0,
      };
      if (editing?.id) await api.patch(`${P}/plans/${editing.id}`, body);
      else await api.post(`${P}/plans`, body);
      toast.success('Plan saved');
      editing = null;
      await load();
    } catch (e) {
      toast.error(e instanceof Error ? e.message : 'Save failed');
    } finally {
      busy = false;
    }
  }
</script>

<svelte:head><title>Subscriptions — Mauzo Retail</title></svelte:head>

<div class="page">
  <header>
    <div>
      <h1>Plans</h1>
      <p class="sub">Subscription tiers — modules and limits, never code paths</p>
    </div>
    <Button onclick={openNew}>+ New plan</Button>
  </header>

  {#if loading}
    <p class="empty">Loading…</p>
  {:else}
    <div class="plans">
      {#each plans as p (p.id)}
        <div class="plan" in:fly={{ y: 8, duration: 150 }}>
          <header>
            <strong>{p.name}</strong>
            {#if !p.is_active}<Badge tone="warning">inactive</Badge>{/if}
          </header>
          <span class="price">
            KES {Number(p.price_kes).toLocaleString()}<small>
              /{p.billing_interval === 'monthly' ? 'mo' : 'yr'}
            </small>
          </span>
          {#if p.description}<p class="muted">{p.description}</p>{/if}
          <ul>
            <li>{p.modules.length} modules</li>
            <li>{p.max_branches ? `up to ${p.max_branches} branches` : 'Unlimited branches'}</li>
            <li>{p.max_users ? `${p.max_users} users` : 'Unlimited users'}</li>
          </ul>
          <Button variant="secondary" onclick={() => openEdit(p)}>Edit</Button>
        </div>
      {/each}
    </div>
  {/if}
</div>

{#if editing}
  <Modal
    open={!!editing}
    title={editing.id ? `Edit ${editing.name}` : 'New plan'}
    onclose={() => (editing = null)}
  >
    <div class="fgrid">
      <TextField label="Name" bind:value={form.name} required />
      <TextField label="Price (KES)" bind:value={form.price_kes} required />
      <div class="field">
        <label for="iv">Billing</label>
        <select id="iv" bind:value={form.interval}>
          <option value="monthly">Monthly</option><option value="yearly">Yearly</option>
        </select>
      </div>
      <TextField label="Description" bind:value={form.description} />
      <TextField label="Max branches (blank = ∞)" bind:value={form.branches} />
      <TextField label="Max users (blank = ∞)" bind:value={form.users} />
      <TextField label="Sort order" bind:value={form.sort} />
    </div>
    <div class="field">
      <label for="mods">Modules (comma-separated)</label>
      <textarea id="mods" rows="4" bind:value={form.modules}></textarea>
    </div>
    <footer class="mfoot">
      <Button variant="ghost" onclick={() => (editing = null)}>Cancel</Button>
      <Button loading={busy} disabled={!form.name || !form.price_kes} onclick={save}>Save</Button>
    </footer>
  </Modal>
{/if}

<style>
  .page {
    max-width: 1000px;
  }
  .page > header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    margin-bottom: 1.25rem;
  }
  h1 {
    margin: 0;
    font-size: 1.4rem;
  }
  .sub {
    margin: 0.2rem 0 0;
    color: var(--color-text-muted, #64748b);
    font-size: 0.85rem;
  }
  .plans {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
    gap: 1rem;
  }
  .plan {
    background: var(--color-surface, #fff);
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 0.75rem;
    padding: 1.1rem 1.2rem;
    display: flex;
    flex-direction: column;
    gap: 0.55rem;
  }
  .plan header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  .price {
    font-size: 1.3rem;
    font-weight: 700;
  }
  .price small {
    font-size: 0.75rem;
    font-weight: 400;
    color: var(--color-text-muted, #64748b);
  }
  .muted {
    margin: 0;
    color: var(--color-text-muted, #64748b);
    font-size: 0.8rem;
  }
  ul {
    margin: 0;
    padding-left: 1.1rem;
    font-size: 0.8rem;
    color: var(--color-text-muted, #475569);
  }
  .empty {
    color: var(--color-text-muted, #64748b);
    padding: 2rem 0;
  }
  .fgrid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0.8rem 1rem;
  }
  .field {
    display: flex;
    flex-direction: column;
    gap: 0.3rem;
    margin-top: 0.8rem;
  }
  .fgrid .field {
    margin-top: 0;
  }
  .field > label {
    font-size: 0.8rem;
    font-weight: 600;
    color: var(--color-text-muted, #475569);
  }
  select,
  textarea {
    padding: 0.5rem 0.65rem;
    border: 1px solid var(--color-border, #cbd5e1);
    border-radius: 0.5rem;
    background: #fff;
    font: inherit;
  }
  .mfoot {
    display: flex;
    justify-content: flex-end;
    gap: 0.6rem;
    margin-top: 1.2rem;
  }
</style>
