<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import type { CustomerGroup } from '@mauzoretail/types';
  import { Button, Modal, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';

  interface Props {
    open: boolean;
    doc?: CustomerGroup | null;
    onclose?: () => void;
    onsaved?: () => void;
  }
  let { open = $bindable(), doc = null, onclose, onsaved }: Props = $props();

  let name = $state('');
  let description = $state('');
  let discountPct = $state('0');
  let saving = $state(false);

  $effect(() => {
    if (open) {
      name = doc?.name ?? '';
      description = doc?.description ?? '';
      discountPct = doc?.discount_pct ?? '0';
    }
  });

  async function save() {
    if (!name.trim()) {
      toast.error('Group name is required');
      return;
    }
    saving = true;
    try {
      const body = { name: name.trim(), description, discount_pct: discountPct || '0' };
      if (doc) await api.patch(`/api/v1/t/customers/groups/${doc.id}`, body);
      else await api.post('/api/v1/t/customers/groups', body);
      toast.success('Group saved');
      open = false;
      onsaved?.();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Save failed');
    } finally {
      saving = false;
    }
  }
</script>

<Modal bind:open title={doc ? 'Edit group' : 'New group'} {onclose}>
  <div class="grid">
    <label class="wide">Name<input bind:value={name} placeholder="Wholesale" /></label>
    <label class="wide">
      Description<input bind:value={description} placeholder="Trade customers, contractors…" />
    </label>
    <label>
      Default discount %
      <input bind:value={discountPct} inputmode="decimal" />
      <span class="hint">Applied when the group has no price-list row for a product.</span>
    </label>
  </div>
  {#snippet footer()}
    <Button variant="ghost" onclick={() => (open = false)}>Cancel</Button>
    <Button onclick={save} disabled={saving}>{saving ? 'Saving…' : 'Save'}</Button>
  {/snippet}
</Modal>

<style>
  .grid {
    display: grid;
    gap: 10px;
  }
  .wide {
    grid-column: 1 / -1;
  }
  label {
    display: flex;
    flex-direction: column;
    gap: 4px;
    font-size: 0.85rem;
  }
  input {
    padding: 7px 9px;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 6px;
    font-size: 0.95rem;
  }
  .hint {
    font-size: 0.75rem;
    color: var(--muted, #6b7280);
  }
</style>
