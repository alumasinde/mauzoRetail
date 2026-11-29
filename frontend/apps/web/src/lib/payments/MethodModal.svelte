<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import type { PaymentMethod } from '@mauzoretail/types';
  import { Button, Modal, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';

  interface Props {
    open: boolean;
    doc?: PaymentMethod | null;
    onclose?: () => void;
    onsaved?: () => void;
  }
  let { open = $bindable(), doc = null, onclose, onsaved }: Props = $props();

  const KINDS = ['cash', 'mobile_money', 'card', 'bank', 'other'] as const;

  let code = $state('');
  let kind = $state<(typeof KINDS)[number]>('cash');
  let label = $state('');
  let requiresRef = $state(false);
  let enabled = $state(true);
  let sortOrder = $state(0);
  let saving = $state(false);

  $effect(() => {
    if (open) {
      code = doc?.code ?? '';
      kind = (doc?.kind as (typeof KINDS)[number]) ?? 'cash';
      label = doc?.label ?? '';
      requiresRef = doc?.requires_reference ?? false;
      enabled = doc?.enabled ?? true;
      sortOrder = doc?.sort_order ?? 0;
    }
  });

  async function save() {
    if (!code.trim() || !label.trim()) {
      toast.error('Code and label are required');
      return;
    }
    saving = true;
    try {
      await api.put('/api/v1/t/payments/methods', {
        code: code.trim().toLowerCase(),
        kind,
        label,
        requires_reference: requiresRef,
        enabled,
        sort_order: sortOrder,
      });
      toast.success('Method saved');
      open = false;
      onsaved?.();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Save failed');
    } finally {
      saving = false;
    }
  }
</script>

<Modal bind:open title={doc ? `Edit ${doc.label}` : 'New payment method'} {onclose}>
  <div class="grid">
    <label>Code<input bind:value={code} placeholder="mpesa_till" disabled={!!doc} /></label>
    <label>
      Kind
      <select bind:value={kind}>
        {#each KINDS as k (k)}<option value={k}>{k.replace('_', ' ')}</option>{/each}
      </select>
    </label>
    <label>Label<input bind:value={label} placeholder="M-Pesa (till)" /></label>
    <label>Sort order<input type="number" bind:value={sortOrder} /></label>
    <label class="check"><input type="checkbox" bind:checked={requiresRef} /> Requires reference</label>
    <label class="check"><input type="checkbox" bind:checked={enabled} /> Enabled</label>
  </div>
  {#snippet footer()}
    <Button variant="ghost" onclick={() => (open = false)}>Cancel</Button>
    <Button onclick={save} disabled={saving}>{saving ? 'Saving…' : 'Save'}</Button>
  {/snippet}
</Modal>

<style>
  .grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 10px;
  }
  label {
    display: flex;
    flex-direction: column;
    gap: 4px;
    font-size: 0.85rem;
  }
  .check {
    flex-direction: row;
    align-items: center;
    gap: 8px;
    align-self: end;
    padding-bottom: 6px;
  }
  input,
  select {
    padding: 7px 9px;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 6px;
    font-size: 0.95rem;
  }
  input[type='checkbox'] {
    width: auto;
  }
</style>
