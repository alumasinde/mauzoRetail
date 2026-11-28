<script lang="ts">
  // Organisation — branches, stock locations and POS terminals in one page.
  import { onMount } from 'svelte';
  import { SvelteSet } from 'svelte/reactivity';
  import { fly } from 'svelte/transition';
  import { Button, TextField, Badge, toast } from '@mauzoretail/ui';
  import { org } from '#lib/org.ts';
  import { rbac, type BranchGroup } from '#lib/rbac.ts';
  import { onboarding, type County, type Branch, type Location, type Terminal } from '#lib/onboarding.ts';

  let tab = $state<'branches' | 'locations' | 'terminals' | 'groups'>('branches');
  let branches = $state<Branch[]>([]);
  let locations = $state<Location[]>([]);
  let terminals = $state<Terminal[]>([]);
  let groups = $state<BranchGroup[]>([]);
  let counties = $state<County[]>([]);
  let loading = $state(true);
  let busy = $state(false);
  let adding = $state(false);

  let bForm = $state({ code: '', name: '', county_id: null as number | null, location: '', phone: '' });
  let lForm = $state({ branch_id: '', name: '', type: 'store' });
  let tForm = $state({ branch_id: '', name: '' });
  let gForm = $state({ name: '', branch_ids: new SvelteSet<string>() });

  function gToggle(id: string) {
    if (gForm.branch_ids.has(id)) gForm.branch_ids.delete(id);
    else gForm.branch_ids.add(id);
  }

  async function addGroup() {
    busy = true;
    try {
      groups = [
        ...groups,
        await rbac.createGroup({ name: gForm.name.trim(), branch_ids: [...gForm.branch_ids] }),
      ];
      adding = false;
      gForm.name = '';
      gForm.branch_ids.clear();
      toast.success('Group added');
    } catch (e) {
      toast.error(e instanceof Error ? e.message : 'Save failed');
    } finally {
      busy = false;
    }
  }

  async function removeGroup(g: BranchGroup) {
    try {
      await rbac.deleteGroup(g.id);
      groups = groups.filter((x) => x.id !== g.id);
      toast.success('Group removed');
    } catch (e) {
      toast.error(e instanceof Error ? e.message : 'Delete failed');
    }
  }

  const countyName = $derived((id?: number) => counties.find((c) => c.id === id)?.name ?? '—');

  onMount(async () => {
    try {
      [branches, locations, terminals, groups, counties] = await Promise.all([
        org.branches(),
        org.locations(),
        org.terminals(),
        rbac.groups(),
        onboarding.counties(),
      ]);
      if (branches[0]) {
        lForm.branch_id = branches[0].id;
        tForm.branch_id = branches[0].id;
      }
    } catch (e) {
      toast.error(e instanceof Error ? e.message : 'Load failed');
    } finally {
      loading = false;
    }
  });

  async function addBranch() {
    busy = true;
    try {
      branches = [...branches, await org.createBranch(bForm)];
      adding = false;
      bForm = { code: '', name: '', county_id: null, location: '', phone: '' };
      toast.success('Branch added');
    } catch (e) {
      toast.error(e instanceof Error ? e.message : 'Failed');
    } finally {
      busy = false;
    }
  }
  async function addLocation() {
    busy = true;
    try {
      locations = [...locations, await org.createLocation(lForm)];
      adding = false;
      lForm = { ...lForm, name: '' };
      toast.success('Location added');
    } catch (e) {
      toast.error(e instanceof Error ? e.message : 'Failed');
    } finally {
      busy = false;
    }
  }
  async function addTerminal() {
    busy = true;
    try {
      terminals = [...terminals, await org.createTerminal(tForm.branch_id, tForm.name)];
      adding = false;
      tForm = { ...tForm, name: '' };
      toast.success('Terminal registered');
    } catch (e) {
      toast.error(e instanceof Error ? e.message : 'Failed');
    } finally {
      busy = false;
    }
  }

  async function toggleBranch(b: Branch) {
    try {
      const st = b.status === 'active' ? 'closed' : 'active';
      const u = await org.updateBranch(b.id, { status: st });
      branches = branches.map((x) => (x.id === b.id ? { ...x, status: u.status } : x));
    } catch (e) {
      toast.error(e instanceof Error ? e.message : 'Failed');
    }
  }

  const TYPES = ['store', 'shop_floor', 'warehouse', 'damaged'];
</script>

<svelte:head><title>Organisation — Mauzo Retail</title></svelte:head>

<div class="page">
  <header>
    <div>
      <h1>Organisation</h1>
      <p class="sub">Branches, stock locations and tills</p>
    </div>
    <Button onclick={() => (adding = !adding)}>
      {adding
        ? 'Close'
        : tab === 'branches'
          ? '+ Branch'
          : tab === 'locations'
            ? '+ Location'
            : tab === 'groups'
              ? '+ Group'
              : '+ Terminal'}
    </Button>
  </header>

  <div class="tabs">
    {#each ['branches', 'locations', 'terminals', 'groups'] as t (t)}
      <button
        class:active={tab === t}
        onclick={() => {
          tab = t as typeof tab;
          adding = false;
        }}
      >
        {t.charAt(0).toUpperCase() + t.slice(1)}
        <em>
          {t === 'branches'
            ? branches.length
            : t === 'locations'
              ? locations.length
              : t === 'groups'
                ? groups.length
                : terminals.length}
        </em>
      </button>
    {/each}
  </div>

  {#if adding}
    <div class="form-card" in:fly={{ y: -8, duration: 150 }}>
      {#if tab === 'branches'}
        <div class="form-grid">
          <TextField label="Name" bind:value={bForm.name} required />
          <TextField label="Code" bind:value={bForm.code} required />
          <div class="field">
            <label for="fc">County</label>
            <select id="fc" bind:value={bForm.county_id}>
              <option value={null}>—</option>
              {#each counties as c (c.id)}<option value={c.id}>{c.name}</option>{/each}
            </select>
          </div>
          <TextField label="Phone" bind:value={bForm.phone} />
          <TextField label="Location" bind:value={bForm.location} />
        </div>
        <Button loading={busy} disabled={!bForm.name || !bForm.code} onclick={addBranch}>
          Create branch
        </Button>
      {:else if tab === 'locations'}
        <div class="form-grid">
          <div class="field">
            <label for="lb">Branch</label>
            <select id="lb" bind:value={lForm.branch_id}>
              {#each branches as b (b.id)}<option value={b.id}>{b.name}</option>{/each}
            </select>
          </div>
          <TextField label="Name" bind:value={lForm.name} required />
          <div class="field">
            <label for="lt">Type</label>
            <select id="lt" bind:value={lForm.type}>
              {#each TYPES as t (t)}<option value={t}>{t.replace('_', ' ')}</option>{/each}
            </select>
          </div>
        </div>
        <Button loading={busy} disabled={!lForm.name || !lForm.branch_id} onclick={addLocation}>
          Create location
        </Button>
      {:else if tab === 'terminals'}
        <div class="form-grid">
          <div class="field">
            <label for="tb">Branch</label>
            <select id="tb" bind:value={tForm.branch_id}>
              {#each branches as b (b.id)}<option value={b.id}>{b.name}</option>{/each}
            </select>
          </div>
          <TextField label="Terminal name" bind:value={tForm.name} required />
        </div>
        <Button loading={busy} disabled={!tForm.name || !tForm.branch_id} onclick={addTerminal}>
          Register terminal
        </Button>
      {:else if tab === 'groups'}
        <div class="form-grid">
          <TextField label="Group name" bind:value={gForm.name} required />
          <div class="field">
            <span>Branches in this group</span>
            {#each branches as b (b.id)}
              <label class="chk">
                <input type="checkbox" checked={gForm.branch_ids.has(b.id)} onchange={() => gToggle(b.id)} />
                {b.name}
              </label>
            {/each}
          </div>
        </div>
        <Button loading={busy} disabled={!gForm.name} onclick={addGroup}>Create group</Button>
      {/if}
    </div>
  {/if}

  {#if loading}
    <p class="empty">Loading…</p>
  {:else if tab === 'branches'}
    <div class="cards">
      {#each branches as b (b.id)}
        <div class="card" in:fly={{ y: 8, duration: 150 }}>
          <header>
            <strong>{b.name}</strong>
            {#if b.is_main}<Badge>Main</Badge>{/if}
            <Badge tone={b.status === 'active' ? 'success' : 'neutral'}>{b.status}</Badge>
          </header>
          <dl>
            <dt>Code</dt>
            <dd>{b.code}</dd>
            <dt>County</dt>
            <dd>{countyName(b.county_id)}</dd>
            {#if b.location}<dt>Location</dt>
              <dd>{b.location}</dd>{/if}
            {#if b.phone}<dt>Phone</dt>
              <dd>{b.phone}</dd>{/if}
          </dl>
          <footer>
            <span class="muted">
              {locations.filter((l) => l.branch_name === b.name).length} locations · {terminals.filter(
                (t) => t.branch_name === b.name,
              ).length} tills
            </span>
            {#if !b.is_main}
              <button class="link" onclick={() => toggleBranch(b)}>
                {b.status === 'active' ? 'Close' : 'Reopen'}
              </button>
            {/if}
          </footer>
        </div>
      {:else}
        <p class="empty">No branches yet — add your first one.</p>
      {/each}
    </div>
  {:else if tab === 'locations'}
    <div class="cards">
      {#each locations as l (l.id)}
        <div class="card" in:fly={{ y: 8, duration: 150 }}>
          <header>
            <strong>{l.name}</strong>
            {#if l.is_default}<Badge>Default</Badge>{/if}
            <Badge tone="neutral">{l.type.replace('_', ' ')}</Badge>
          </header>
          <dl>
            <dt>Branch</dt>
            <dd>{l.branch_name}</dd>
            <dt>Code</dt>
            <dd>{l.code}</dd>
          </dl>
        </div>
      {:else}
        <p class="empty">No locations yet.</p>
      {/each}
    </div>
  {:else if tab === 'terminals'}
    <div class="cards">
      {#each terminals as t (t.id)}
        <div class="card" in:fly={{ y: 8, duration: 150 }}>
          <header>
            <strong>{t.name}</strong>
            <Badge tone={t.status === 'active' ? 'success' : t.status === 'pending' ? 'warning' : 'neutral'}>
              {t.status}
            </Badge>
          </header>
          <dl>
            {#if t.branch_name}<dt>Branch</dt>
              <dd>{t.branch_name}</dd>{/if}
          </dl>
          <footer><span class="muted">{t.online ? '● online' : '○ offline'}</span></footer>
        </div>
      {:else}
        <p class="empty">No terminals yet.</p>
      {/each}
    </div>
  {:else}
    <div class="cards">
      {#each groups as g (g.id)}
        <div class="card" in:fly={{ y: 8, duration: 150 }}>
          <header>
            <strong>{g.name}</strong>
            <Badge tone="neutral">{g.branches.length} branches</Badge>
          </header>
          <p class="muted">{g.branches.join(', ') || 'No branches in this group.'}</p>
          <footer><button class="link" onclick={() => removeGroup(g)}>Remove</button></footer>
        </div>
      {:else}
        <p class="empty">No branch groups yet.</p>
      {/each}
    </div>
  {/if}
</div>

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
  .tabs {
    display: flex;
    gap: 0.25rem;
    border-bottom: 1px solid var(--color-border, #e2e8f0);
    margin-bottom: 1.25rem;
  }
  .tabs button {
    border: 0;
    background: none;
    padding: 0.6rem 1rem;
    font-size: 0.88rem;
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
  .form-card {
    background: var(--color-surface, #fff);
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 0.75rem;
    padding: 1.25rem;
    margin-bottom: 1.25rem;
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }
  .form-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
    gap: 0.8rem 1rem;
  }
  .field {
    display: flex;
    flex-direction: column;
    gap: 0.3rem;
  }
  .field > label {
    font-size: 0.8rem;
    font-weight: 600;
    color: var(--color-text-muted, #475569);
  }
  select {
    padding: 0.5rem 0.65rem;
    border: 1px solid var(--color-border, #cbd5e1);
    border-radius: 0.5rem;
    background: #fff;
  }
  .cards {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
    gap: 1rem;
  }
  .card {
    background: var(--color-surface, #fff);
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 0.75rem;
    padding: 1rem 1.1rem;
    display: flex;
    flex-direction: column;
    gap: 0.6rem;
  }
  .card header {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    flex-wrap: wrap;
  }
  .card dl {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: 0.2rem 0.8rem;
    margin: 0;
    font-size: 0.82rem;
  }
  .card dt {
    color: var(--color-text-muted, #64748b);
  }
  .card dd {
    margin: 0;
  }
  .card footer {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-top: auto;
  }
  .muted {
    color: var(--color-text-muted, #94a3b8);
    font-size: 0.75rem;
  }
  .link {
    border: 0;
    background: none;
    color: var(--color-primary, #2563eb);
    cursor: pointer;
    font-size: 0.8rem;
  }
  .empty {
    color: var(--color-text-muted, #64748b);
    padding: 2rem 0;
    text-align: center;
  }
  .chk {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    font-size: 0.9rem;
  }
  .link {
    border: none;
    background: none;
    color: var(--color-danger, #dc2626);
    cursor: pointer;
    font: inherit;
    font-size: 0.85rem;
    padding: 0;
  }
</style>
