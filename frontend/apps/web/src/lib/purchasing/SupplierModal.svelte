<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import type { Supplier } from '@mauzoretail/types';
  import { Button, Modal, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';

  interface Props {
    open: boolean;
    doc?: Supplier | null;
    onclose?: () => void;
    onsaved?: () => void;
  }
  let { open = $bindable(), doc = null, onclose, onsaved }: Props = $props();

  let name = $state('');
  let phone = $state('');
  let email = $state('');
  let taxPin = $state('');
  let terms = $state('');
  let creditLimit = $state('');
  let address = $state('');
  let notes = $state('');
  let saving = $state(false);

  $effect(() => {
    if (open) {
      name = doc?.name ?? '';
      phone = doc?.phone ?? '';
      email = doc?.email ?? '';
      taxPin = doc?.tax_pin ?? '';
      terms = doc?.payment_terms ?? '';
      creditLimit = doc?.credit_limit ?? '';
      address = doc?.address ?? '';
      notes = doc?.notes ?? '';
    }
  });

  async function save() {
    if (!name.trim()) {
      toast.error('Name is required');
      return;
    }
    saving = true;
    try {
      const body = {
        name,
        phone,
        email,
        tax_pin: taxPin,
        payment_terms: terms,
        credit_limit: creditLimit || undefined,
        address,
        notes,
      };
      if (doc) await api.patch(`/api/v1/t/catalog/suppliers/${doc.id}`, body);
      else await api.post('/api/v1/t/catalog/suppliers', body);
      toast.success('Supplier saved');
      open = false;
      onsaved?.();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Save failed');
    } finally {
      saving = false;
    }
  }
</script>

<Modal bind:open title={doc ? 'Edit supplier' : 'New supplier'} locked={saving} {onclose}>
  <label class="f"><span>Name *</span><input bind:value={name} /></label>
  <div class="grid2">
    <label class="f"><span>Phone</span><input bind:value={phone} placeholder="07xx xxx xxx" /></label>
    <label class="f"><span>Email</span><input type="email" bind:value={email} /></label>
  </div>
  <div class="grid2">
    <label class="f"><span>KRA PIN</span><input bind:value={taxPin} placeholder="P051234567A" /></label>
    <label class="f"><span>Payment terms</span><input bind:value={terms} placeholder="e.g. Net 30" /></label>
  </div>
  <div class="grid2">
    <label class="f">
      <span>Credit limit (KES)</span><input type="number" step="any" min="0" bind:value={creditLimit} />
    </label>
    <label class="f"><span>Address</span><input bind:value={address} /></label>
  </div>
  <label class="f"><span>Notes</span><input bind:value={notes} /></label>
  {#snippet footer()}
    <Button variant="ghost" onclick={() => (open = false)} disabled={saving}>Cancel</Button>
    <Button onclick={save} disabled={saving}>{saving ? 'Saving…' : 'Save'}</Button>
  {/snippet}
</Modal>

<style>
  .grid2 {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 10px;
  }
  .f {
    display: flex;
    flex-direction: column;
    gap: 4px;
    margin-bottom: 10px;
  }
  .f span {
    font-size: var(--text-xs, 11px);
    color: var(--color-text-muted, #777);
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }
  .f input {
    padding: 7px 9px;
    border: 1px solid var(--border, #ddd);
    border-radius: 6px;
    background: var(--bg, #fff);
    color: var(--fg, #222);
  }
</style>
