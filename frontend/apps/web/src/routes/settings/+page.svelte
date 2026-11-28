<script lang="ts">
  // Tenant settings — grouped key/value editor backed by /t/settings. Every
  // key is JSON-schema validated server-side; the UI shows friendly controls.
  import { onMount } from 'svelte';
  import { Button, TextField, toast } from '@mauzoretail/ui';
  import { settings, type SettingEntry } from '#lib/org.ts';

  let entries = $state<SettingEntry[]>([]);
  let loading = $state(true);
  let busy = $state<string | null>(null);
  const val = $derived(
    (key: string, fallback: unknown) => entries.find((e) => e.key === key)?.value ?? fallback,
  );

  let methods = $state<string[]>(['cash', 'mpesa']);
  let vat = $state(16);
  let includeVat = $state(true);
  let footer = $state('');
  let paper = $state(80);
  let autoPrint = $state(false);
  let copies = $state(1);
  let openDrawer = $state(true);
  let till = $state('');
  let paybill = $state('');
  let mpesaAcct = $state('');
  let allowNegative = $state(false);

  onMount(async () => {
    try {
      entries = await settings.list();
      methods = (val('payments.methods', ['cash', 'mpesa']) as string[]).slice();
      vat = Number(val('tax.default_rate', 16));
      includeVat = Boolean(val('tax.prices_include_vat', true));
      footer = String(val('receipt.footer', ''));
      paper = Number(val('receipt.paper_width', 80));
      autoPrint = Boolean(val('receipt.auto_print', false));
      copies = Number(val('receipt.copies', 1));
      openDrawer = Boolean(val('receipt.open_drawer', true));
      till = String(val('receipt.mpesa_till', ''));
      paybill = String(val('receipt.mpesa_paybill', ''));
      mpesaAcct = String(val('receipt.mpesa_account', ''));
      allowNegative = Boolean(val('inventory.allow_negative_stock', false));
    } catch (e) {
      toast.error(e instanceof Error ? e.message : 'Load failed');
    } finally {
      loading = false;
    }
  });

  async function save(key: string, value: unknown) {
    busy = key;
    try {
      const e = await settings.set(key, value);
      entries = [...entries.filter((x) => x.key !== key), e];
      toast.success('Saved');
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Save failed');
    } finally {
      busy = null;
    }
  }

  function toggleMethod(m: string) {
    methods = methods.includes(m) ? methods.filter((x) => x !== m) : [...methods, m];
  }
  const METHODS = ['cash', 'mpesa', 'card', 'bank', 'credit'];
</script>

<svelte:head><title>Settings — Mauzo Retail</title></svelte:head>

<div class="page">
  <h1>Settings</h1>
  <p class="sub">Business-wide configuration — every change is validated and audited.</p>

  {#if loading}
    <p class="empty">Loading…</p>
  {:else}
    <section class="group">
      <h2>Payments</h2>
      <div class="chips">
        {#each METHODS as m (m)}
          <button class="chip" class:on={methods.includes(m)} onclick={() => toggleMethod(m)}>
            {m}{methods.includes(m) ? ' ✓' : ''}
          </button>
        {/each}
      </div>
      <Button loading={busy === 'payments.methods'} onclick={() => save('payments.methods', methods)}>
        Save methods
      </Button>
      <div class="row">
        <TextField label="M-Pesa Till" bind:value={till} />
        <TextField label="M-Pesa Paybill" bind:value={paybill} />
        <TextField label="Paybill account ref" bind:value={mpesaAcct} />
      </div>
      <Button
        loading={busy === 'mpesa'}
        onclick={() => {
          void save('receipt.mpesa_till', till);
          void save('receipt.mpesa_paybill', paybill);
          void save('receipt.mpesa_account', mpesaAcct);
        }}
      >
        Save M-Pesa
      </Button>
    </section>

    <section class="group">
      <h2>Tax</h2>
      <div class="row">
        <div class="field">
          <label for="vr">Default VAT rate</label>
          <select id="vr" bind:value={vat}>
            <option value={16}>16%</option>
            <option value={0}>0% (exempt)</option>
          </select>
        </div>
        <label class="check"><input type="checkbox" bind:checked={includeVat} /> Prices include VAT</label>
      </div>
      <Button
        loading={busy === 'tax'}
        onclick={() => {
          void save('tax.default_rate', vat);
          void save('tax.prices_include_vat', includeVat);
        }}
      >
        Save tax
      </Button>
    </section>

    <section class="group">
      <h2>Inventory</h2>
      <label class="check">
        <input type="checkbox" bind:checked={allowNegative} />
        Allow stock to go below zero
      </label>
      <p class="hint">
        Blocked by default — sales, wastage and dispatches that would overdraw a location are rejected. Enable
        only if you want stock to run negative and reconcile later.
      </p>
      <Button
        loading={busy === 'inventory.allow_negative_stock'}
        onclick={() => save('inventory.allow_negative_stock', allowNegative)}
      >
        Save inventory policy
      </Button>
    </section>

    <section class="group">
      <h2>Receipts</h2>
      <div class="row">
        <div class="field">
          <label for="pw">Paper width</label>
          <select id="pw" bind:value={paper}>
            <option value={80}>80 mm</option>
            <option value={58}>58 mm</option>
          </select>
        </div>
        <div class="field">
          <label for="cp">Copies</label>
          <select id="cp" bind:value={copies}>
            <option value={1}>1</option><option value={2}>2</option><option value={3}>3</option>
          </select>
        </div>
      </div>
      <TextField label="Footer message" bind:value={footer} hint="Printed at the bottom of every receipt" />
      <div class="row">
        <label class="check"><input type="checkbox" bind:checked={autoPrint} /> Auto-print after sale</label>
        <label class="check"><input type="checkbox" bind:checked={openDrawer} /> Open cash drawer</label>
      </div>
      <Button
        loading={busy === 'receipt'}
        onclick={() => {
          void save('receipt.paper_width', paper);
          void save('receipt.copies', copies);
          void save('receipt.footer', footer);
          void save('receipt.auto_print', autoPrint);
          void save('receipt.open_drawer', openDrawer);
        }}
      >
        Save receipts
      </Button>
    </section>
  {/if}
</div>

<style>
  .page {
    max-width: 720px;
    color: var(--color-text, #1e293b);
  }
  h1 {
    margin: 0;
    font-size: 1.4rem;
  }
  .sub {
    color: var(--color-text-muted, #64748b);
    margin: 0.2rem 0 1.5rem;
    font-size: 0.85rem;
  }
  .group {
    background: var(--color-surface, #fff);
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 0.75rem;
    padding: 1.25rem 1.4rem;
    margin-bottom: 1.1rem;
    display: flex;
    flex-direction: column;
    gap: 1rem;
    align-items: flex-start;
  }
  h2 {
    margin: 0;
    font-size: 1rem;
  }
  .row {
    display: flex;
    gap: 1.25rem;
    flex-wrap: wrap;
    align-items: center;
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
  .check {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.88rem;
  }
  .hint {
    margin: -0.5rem 0 0;
    font-size: 0.78rem;
    color: var(--color-text-muted, #64748b);
    max-width: 34rem;
  }
  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: 0.45rem;
  }
  .chip {
    border: 1.5px solid var(--color-border, #cbd5e1);
    background: #fff;
    border-radius: 999px;
    padding: 0.35rem 0.85rem;
    font-size: 0.82rem;
    cursor: pointer;
  }
  .chip.on {
    border-color: var(--color-primary, #2563eb);
    background: rgb(37 99 235 / 0.08);
    color: var(--color-primary, #1d4ed8);
    font-weight: 600;
  }
  .empty {
    color: var(--color-text-muted, #64748b);
    padding: 2rem 0;
  }
</style>
