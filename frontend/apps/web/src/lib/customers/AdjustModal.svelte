<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import type { Customer } from '@mauzoretail/types';
  import { Button, Modal, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';

  // Balance adjustment — recorded in the ledger with the actor's name, never
  // silently edits a total. Credit = owed to the customer (lowers balance),
  // debit = extra owed by the customer.
  interface Props {
    open: boolean;
    doc: Customer | null;
    onclose?: () => void;
    onsaved?: () => void;
  }
  let { open = $bindable(), doc = null, onclose, onsaved }: Props = $props();

  let kind = $state<'credit' | 'debit'>('credit');
  let amount = $state('');
  let reason = $state('');
  let saving = $state(false);

  $effect(() => {
    if (open) {
      kind = 'credit';
      amount = '';
      reason = '';
    }
  });

  async function save() {
    if (!doc) return;
    if (!amount || Number(amount) <= 0) {
      toast.error('Amount must be positive');
      return;
    }
    if (!reason.trim()) {
      toast.error('Reason is required');
      return;
    }
    saving = true;
    try {
      await api.post(`/api/v1/t/customers/${doc.id}/adjust`, { kind, amount, reason: reason.trim() });
      toast.success('Adjustment recorded');
      open = false;
      onsaved?.();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Adjustment failed');
    } finally {
      saving = false;
    }
  }
</script>

<Modal bind:open title={`Adjust balance — ${doc?.name ?? ''}`} {onclose}>
  <div class="grid">
    <div class="row">
      <label class="opt">
        <input type="radio" bind:group={kind} value="credit" />
        Credit <span class="hint">(customer owes less)</span>
      </label>
      <label class="opt">
        <input type="radio" bind:group={kind} value="debit" />
        Debit <span class="hint">(customer owes more)</span>
      </label>
    </div>
    <label>Amount<input bind:value={amount} inputmode="decimal" /></label>
    <label>
      Reason
      <input bind:value={reason} placeholder="Price-match refund, write-off, correction…" />
    </label>
  </div>
  {#snippet footer()}
    <Button variant="ghost" onclick={() => (open = false)}>Cancel</Button>
    <Button onclick={save} disabled={saving}>{saving ? 'Saving…' : 'Record'}</Button>
  {/snippet}
</Modal>

<style>
  .grid {
    display: grid;
    gap: 12px;
  }
  .row {
    display: flex;
    gap: 18px;
  }
  .opt {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 0.9rem;
  }
  .hint {
    font-size: 0.78rem;
    color: var(--muted, #6b7280);
  }
  label {
    display: flex;
    flex-direction: column;
    gap: 4px;
    font-size: 0.85rem;
  }
  input:not([type='radio']) {
    padding: 7px 9px;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 6px;
    font-size: 0.95rem;
  }
</style>
