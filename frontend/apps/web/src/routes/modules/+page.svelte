<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import { Badge, Button, DataTable, toast } from '@mauzoretail/ui';
  import type { Column } from '@mauzoretail/ui';
  import { onMount } from 'svelte';
  import { auth } from '#lib/auth.svelte.ts';
  import { rbac, type ModuleState } from '#lib/rbac.ts';
  import { sidebar } from '#lib/shell/routes.svelte.ts';

  const cols: Column[] = [
    { key: 'name', label: 'Module' },
    { key: 'depends', label: 'Depends on' },
    { key: 'status', label: 'Status' },
    { key: 'actions', label: '', align: 'right' },
  ];

  let rows = $state<ModuleState[]>([]);
  let loading = $state(true);
  let busy = $state('');
  let canManage = $derived(auth.can('settings.module.manage'));

  onMount(load);

  async function load() {
    loading = true;
    try {
      rows = await rbac.modules();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Could not load modules.');
    } finally {
      loading = false;
    }
  }

  async function toggle(m: ModuleState) {
    busy = m.code;
    try {
      await rbac.toggleModule(m.code, !m.enabled);
      toast.success(`${m.name} ${m.enabled ? 'disabled' : 'enabled'}.`);
      await load();
      void sidebar.load(); // nav reflects the change immediately
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Toggle failed.');
    } finally {
      busy = '';
    }
  }

  const visible = $derived(rows.filter((r) => !r.core));
</script>

<div class="page">
  <div class="head"><h1>Modules</h1></div>
  <p class="hint">
    Enable the features your business uses. Dependencies are added automatically; disabling a module that
    others need cascades to them too.
  </p>
  <DataTable columns={cols} rows={visible} rowKey={(r) => r.code} {loading} empty="No modules.">
    {#snippet cell(r: ModuleState, col: Column)}
      {#if col.key === 'name'}
        <div class="mname">{r.name}</div>
        {#if r.description}<div class="mdesc">{r.description}</div>{/if}
      {:else if col.key === 'depends'}
        {(r.depends ?? []).join(', ') || '—'}
      {:else if col.key === 'status'}
        {#if r.effective}
          <Badge tone="success">On</Badge>
        {:else if r.enabled && r.reason}
          <Badge tone="warning">{r.reason}</Badge>
        {:else if !r.in_plan}
          <Badge>Not in plan</Badge>
        {:else}
          <Badge>Off</Badge>
        {/if}
        {#if r.source === 'platform'}<Badge tone="info">Platform</Badge>{/if}
      {:else if col.key === 'actions' && canManage && !r.core}
        <Button
          variant="ghost"
          loading={busy === r.code}
          disabled={!r.enabled && !r.in_plan}
          onclick={() => toggle(r)}
        >
          {r.enabled ? 'Disable' : 'Enable'}
        </Button>
      {/if}
    {/snippet}
  </DataTable>
</div>

<style>
  .page {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
  }
  h1 {
    margin: 0;
    font-size: 1.3rem;
  }
  .hint {
    margin: 0;
    color: var(--color-text-muted);
    font-size: 0.9rem;
    max-width: 65ch;
  }
  .mname {
    font-weight: 600;
  }
  .mdesc {
    font-size: 0.8rem;
    color: var(--color-text-muted);
  }
</style>
