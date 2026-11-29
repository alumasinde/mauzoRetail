<script lang="ts">
  import { onMount } from 'svelte';
  import { ApiError } from '@mauzoretail/api-client';
  import type { Payable, PurchaseHistoryRow, Supplier, SupplierContact } from '@mauzoretail/types';
  import { Badge, Button, DataTable, Modal, PageHeader, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';
  import { auth } from '#lib/auth.svelte.ts';
  import SupplierModal from '#lib/purchasing/SupplierModal.svelte';
  import { fmtDate, fmtMoney } from '#lib/purchasing/util.ts';

  const columns = [
    { key: 'name', label: 'Supplier' },
    { key: 'contact', label: 'Contact', width: '220px' },
    { key: 'terms', label: 'Terms', width: '110px' },
    { key: 'credit_limit', label: 'Credit limit', width: '120px', align: 'right' as const },
    { key: 'balance', label: 'Balance', width: '120px', align: 'right' as const },
    { key: 'status', label: 'Status', width: '90px' },
    { key: 'actions', label: '', width: '150px', align: 'right' as const },
  ];

  let rows = $state<Supplier[]>([]);
  let payables = $state<Map<string, Payable>>(new Map());
  let loading = $state(true);
  let showArchived = $state(false);

  const canManage = $derived(auth.can('suppliers.supplier.manage'));
  const canPurchasing = $derived(auth.can('purchasing.po.view'));

  // edit modal
  let editOpen = $state(false);
  let target = $state<Supplier | null>(null);

  // detail modal (contacts + terms)
  let detailOpen = $state(false);
  let detail = $state<Supplier | null>(null);
  let histRows = $state<PurchaseHistoryRow[]>([]);
  let histLoading = $state(false);
  let cFirst = $state('');
  let cLast = $state('');
  let cPhone = $state('');
  let cRole = $state('');
  let cSaving = $state(false);

  async function load() {
    loading = true;
    try {
      const reqs: Promise<unknown>[] = [
        api.get<Supplier[]>(`/api/v1/t/catalog/suppliers?status=${showArchived ? 'all' : ''}`),
      ];
      if (canPurchasing) reqs.push(api.get<Payable[]>('/api/v1/t/purchasing/payables'));
      const [sups, pays] = await Promise.all(reqs);
      rows = sups as Supplier[];
      payables = new Map(((pays as Payable[]) ?? []).map((p) => [p.supplier_id, p]));
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Failed to load suppliers');
    } finally {
      loading = false;
    }
  }

  async function openDetail(s: Supplier) {
    try {
      detail = await api.get<Supplier>(`/api/v1/t/catalog/suppliers/${s.id}`);
      detailOpen = true;
      if (canPurchasing) {
        histLoading = true;
        try {
          const res = await api.list<PurchaseHistoryRow>('/api/v1/t/purchasing/history', {
            supplier_id: s.id,
            per_page: 10,
          });
          histRows = res.data;
        } catch {
          histRows = [];
        } finally {
          histLoading = false;
        }
      }
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Failed to load supplier');
    }
  }

  async function addContact() {
    if (!detail || !cFirst.trim() || !cLast.trim()) {
      toast.error('First and last name are required');
      return;
    }
    cSaving = true;
    try {
      await api.post(`/api/v1/t/catalog/suppliers/${detail.id}/contacts`, {
        first_name: cFirst,
        last_name: cLast,
        phone: cPhone,
        role: cRole,
        is_primary: (detail.contacts?.length ?? 0) === 0,
      });
      cFirst = cLast = cPhone = cRole = '';
      await openDetail(detail);
      toast.success('Contact added');
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Failed');
    } finally {
      cSaving = false;
    }
  }

  async function removeContact(c: SupplierContact) {
    if (!detail || !confirm(`Remove contact ${c.name}?`)) return;
    try {
      await api.del(`/api/v1/t/catalog/suppliers/${detail.id}/contacts/${c.id}`);
      await openDetail(detail);
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Failed');
    }
  }

  async function archive(s: Supplier) {
    if (!confirm(`Archive supplier "${s.name}"? Their history is kept.`)) return;
    try {
      await api.del(`/api/v1/t/catalog/suppliers/${s.id}`);
      toast.success('Supplier archived');
      load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Archive failed');
    }
  }

  onMount(load);
</script>

<PageHeader title="Suppliers" sub="Vendors, terms and what you owe them" icon="truck">
  {#snippet actions()}
    {#if canManage}
      <Button
        onclick={() => {
          target = null;
          editOpen = true;
        }}
      >
        New supplier
      </Button>
    {/if}
  {/snippet}
</PageHeader>

<div class="filters">
  <label class="chk">
    <input type="checkbox" bind:checked={showArchived} onchange={load} />
    Show archived
  </label>
</div>

<DataTable {columns} {rows} rowKey={(r) => r.id} {loading} empty="No suppliers yet.">
  {#snippet cell(row, col)}
    {#if col.key === 'name'}
      <button class="link" onclick={() => openDetail(row)}>{row.name}</button>
      {#if row.tax_pin}<span class="sub">KRA {row.tax_pin}</span>{/if}
    {:else if col.key === 'contact'}
      {row.phone || '—'}{row.email ? ` · ${row.email}` : ''}
    {:else if col.key === 'terms'}
      {row.payment_terms || '—'}
    {:else if col.key === 'credit_limit'}
      {fmtMoney(row.credit_limit)}
    {:else if col.key === 'balance'}
      {@const p = payables.get(row.id)}
      {p ? fmtMoney(p.balance) : '—'}
      {#if p && Number(p.overdue) > 0}<span class="sub warn">overdue {fmtMoney(p.overdue)}</span>{/if}
    {:else if col.key === 'status'}
      <Badge tone={row.status === 'active' ? 'success' : 'danger'}>{row.status}</Badge>
    {:else if col.key === 'actions' && canManage}
      <Button
        size="sm"
        variant="ghost"
        onclick={() => {
          target = row;
          editOpen = true;
        }}
      >
        Edit
      </Button>
      <Button size="sm" variant="ghost" onclick={() => archive(row)}>Archive</Button>
    {/if}
  {/snippet}
</DataTable>

<SupplierModal bind:open={editOpen} doc={target} onsaved={load} />

<Modal bind:open={detailOpen} title={detail?.name ?? 'Supplier'} size="lg">
  {#if detail}
    <dl class="fields">
      <div>
        <dt>Phone</dt>
        <dd>{detail.phone || '—'}</dd>
      </div>
      <div>
        <dt>Email</dt>
        <dd>{detail.email || '—'}</dd>
      </div>
      <div>
        <dt>KRA PIN</dt>
        <dd>{detail.tax_pin || '—'}</dd>
      </div>
      <div>
        <dt>Terms</dt>
        <dd>{detail.payment_terms || '—'}</dd>
      </div>
      <div>
        <dt>Credit limit</dt>
        <dd>{fmtMoney(detail.credit_limit)}</dd>
      </div>
      <div>
        <dt>Address</dt>
        <dd>{detail.address || '—'}</dd>
      </div>
    </dl>
    {#if detail.notes}<p class="notes">{detail.notes}</p>{/if}

    <h3>Contacts</h3>
    {#if (detail.contacts?.length ?? 0) === 0}
      <p class="none">No contact people yet.</p>
    {:else}
      <table class="contacts">
        <tbody>
          {#each detail.contacts ?? [] as c (c.id)}
            <tr>
              <td>
                {c.name}{#if c.is_primary}<Badge tone="info">primary</Badge>{/if}
              </td>
              <td>{c.role || '—'}</td>
              <td>{c.phone || '—'}</td>
              <td>{c.email || '—'}</td>
              {#if canManage}
                <td class="r">
                  <Button size="sm" variant="ghost" onclick={() => removeContact(c)}>Remove</Button>
                </td>
              {/if}
            </tr>
          {/each}
        </tbody>
      </table>
    {/if}
    {#if canManage}
      <div class="addc">
        <input placeholder="First name" bind:value={cFirst} />
        <input placeholder="Last name" bind:value={cLast} />
        <input placeholder="Phone" bind:value={cPhone} />
        <input placeholder="Role" bind:value={cRole} />
        <Button size="sm" onclick={addContact} disabled={cSaving}>Add</Button>
      </div>
    {/if}

    {#if canPurchasing}
      <h3>Purchase history</h3>
      {#if histLoading}
        <p class="none">Loading…</p>
      {:else if histRows.length === 0}
        <p class="none">Nothing received from this supplier yet.</p>
      {:else}
        <table class="contacts">
          <tbody>
            {#each histRows as h (h.receipt_id + h.product_id)}
              <tr>
                <td>{fmtDate(h.received_at)}</td>
                <td>
                  {h.product_name}{#if h.variant_name}
                    · {h.variant_name}{/if}
                </td>
                <td>{h.branch_name}</td>
                <td class="r">×{h.qty}</td>
                <td class="r">{fmtMoney(h.unit_cost)}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      {/if}
    {/if}
  {/if}
</Modal>

<style>
  .filters {
    margin-bottom: 10px;
  }
  .chk {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: var(--text-sm, 13px);
    color: var(--color-text-muted, #777);
  }
  .link {
    background: none;
    border: none;
    padding: 0;
    color: var(--color-accent, #2563eb);
    cursor: pointer;
    font: inherit;
    font-weight: 600;
  }
  .sub {
    display: block;
    font-size: 11px;
    color: var(--color-text-muted, #777);
  }
  .sub.warn {
    color: var(--color-danger, #c0392b);
  }
  .fields {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 10px 16px;
    margin: 0 0 8px;
  }
  .fields dt {
    font-size: var(--text-xs, 11px);
    color: var(--color-text-muted, #777);
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }
  .fields dd {
    margin: 2px 0 0;
    font-weight: 500;
  }
  .notes {
    font-size: var(--text-sm, 13px);
    color: var(--color-text-muted, #777);
    margin: 0 0 12px;
  }
  h3 {
    margin: 14px 0 8px;
    font-size: var(--text-sm, 13px);
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--color-text-muted, #777);
  }
  .none {
    color: var(--color-text-muted, #777);
    font-size: var(--text-sm, 13px);
  }
  .contacts {
    width: 100%;
    border-collapse: collapse;
    font-size: var(--text-sm, 13px);
  }
  .contacts td {
    padding: 6px 8px;
    border-bottom: 1px solid var(--color-border, #eee);
  }
  .r {
    text-align: right;
  }
  .addc {
    display: grid;
    grid-template-columns: 1fr 1fr 140px 100px auto;
    gap: 6px;
    margin-top: 10px;
  }
  .addc input {
    padding: 6px 8px;
    border: 1px solid var(--border, #ddd);
    border-radius: 6px;
    background: var(--bg, #fff);
    color: var(--fg, #222);
    min-width: 0;
  }
</style>
