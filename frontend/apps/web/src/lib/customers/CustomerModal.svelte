<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import type { Customer, CustomerGroup } from '@mauzoretail/types';
  import { Button, Modal, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';
  import { auth } from '#lib/auth.svelte.ts';

  interface Props {
    open: boolean;
    doc?: Customer | null;
    onclose?: () => void;
    onsaved?: () => void;
  }
  let { open = $bindable(), doc = null, onclose, onsaved }: Props = $props();

  // Editing the credit limit is gated separately (customers.credit.approve).
  const canApproveCredit = $derived(auth.can('customers.credit.approve'));

  let firstName = $state('');
  let middleName = $state('');
  let lastName = $state('');
  let businessName = $state('');
  let groupId = $state('');
  let groups = $state<CustomerGroup[]>([]);
  let phone = $state('');
  let email = $state('');
  let kraPin = $state('');
  let creditLimit = $state('');
  let notes = $state('');
  let saving = $state(false);

  $effect(() => {
    if (open) {
      firstName = doc?.first_name ?? '';
      middleName = doc?.middle_name ?? '';
      lastName = doc?.last_name ?? '';
      businessName = doc?.business_name ?? '';
      groupId = doc?.group_id ?? '';
      phone = doc?.phone ?? '';
      email = doc?.email ?? '';
      kraPin = doc?.kra_pin ?? '';
      creditLimit = doc?.credit_limit ?? '';
      notes = doc?.notes ?? '';
      api
        .get<CustomerGroup[]>('/api/v1/t/customers/groups?status=active&per_page=200')
        .then((gs) => (groups = gs))
        .catch(() => (groups = []));
    }
  });

  async function save() {
    if (!firstName.trim() || !lastName.trim()) {
      toast.error('First and last name are required');
      return;
    }
    if (!phone.trim()) {
      toast.error('Phone is required');
      return;
    }
    saving = true;
    try {
      const body = {
        first_name: firstName,
        middle_name: middleName || undefined,
        last_name: lastName,
        business_name: businessName || undefined,
        group_id: groupId || undefined,
        phone,
        email: email || undefined,
        kra_pin: kraPin || undefined,
        credit_limit: creditLimit || undefined,
        notes: notes || undefined,
      };
      if (doc) await api.patch(`/api/v1/t/customers/${doc.id}`, body);
      else await api.post('/api/v1/t/customers', body);
      toast.success('Customer saved');
      open = false;
      onsaved?.();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Save failed');
    } finally {
      saving = false;
    }
  }
</script>

<Modal bind:open title={doc ? 'Edit customer' : 'New customer'} {onclose}>
  <div class="grid">
    <label>First name<input bind:value={firstName} /></label>
    <label>Middle name<input bind:value={middleName} /></label>
    <label>Last name<input bind:value={lastName} /></label>
    <label>Business<input bind:value={businessName} /></label>
    <label>
      Group
      <select bind:value={groupId}>
        <option value="">None</option>
        {#each groups as g (g.id)}
          <option value={g.id}>{g.name}</option>
        {/each}
      </select>
    </label>
    <label>Phone<input bind:value={phone} placeholder="+254…" /></label>
    <label>Email<input bind:value={email} type="email" /></label>
    <label>KRA PIN<input bind:value={kraPin} /></label>
    <label>
      Credit limit
      <input bind:value={creditLimit} inputmode="decimal" disabled={!!doc && !canApproveCredit} />
    </label>
    <label class="wide">Notes<input bind:value={notes} /></label>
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
  .wide {
    grid-column: 1 / -1;
  }
  label {
    display: flex;
    flex-direction: column;
    gap: 4px;
    font-size: 0.85rem;
  }
  input,
  select {
    padding: 7px 9px;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 6px;
    font-size: 0.95rem;
  }
  input:disabled {
    opacity: 0.55;
  }
</style>
