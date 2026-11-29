<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/state';
  import { ApiError } from '@mauzoretail/api-client';
  import type {
    Branch,
    GoodsReceipt,
    Payable,
    Product,
    PurchaseDocItem,
    PurchaseOrder,
    Requisition,
    Supplier,
    SupplierCreditNote,
    SupplierInvoice,
    SupplierPayment,
    SupplierReturn,
  } from '@mauzoretail/types';
  import { Button, PageHeader, Pager, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';
  import { auth } from '#lib/auth.svelte.ts';
  import PoModal from '#lib/purchasing/PoModal.svelte';
  import GrnModal from '#lib/purchasing/GrnModal.svelte';
  import InvoiceModal from '#lib/purchasing/InvoiceModal.svelte';
  import PaymentModal from '#lib/purchasing/PaymentModal.svelte';
  import CreditModal from '#lib/purchasing/CreditModal.svelte';
  import ReturnModal from '#lib/purchasing/ReturnModal.svelte';
  import DocDetail from '#lib/purchasing/DocDetail.svelte';
  import ReqModal from '#lib/purchasing/ReqModal.svelte';
  import RequisitionsPanel from '#lib/purchasing/RequisitionsPanel.svelte';
  import OrdersPanel from '#lib/purchasing/OrdersPanel.svelte';
  import DocsPanels from '#lib/purchasing/DocsPanels.svelte';
  import PricesPanel from '#lib/purchasing/PricesPanel.svelte';
  import { fmtDate, fmtMoney } from '#lib/purchasing/util.ts';

  const PER_PAGE = 25;
  type Tab =
    | 'requisitions'
    | 'orders'
    | 'receipts'
    | 'invoices'
    | 'payments'
    | 'credits'
    | 'returns'
    | 'payables'
    | 'prices';
  const TABS: Tab[] = [
    'requisitions',
    'orders',
    'receipts',
    'invoices',
    'payments',
    'credits',
    'returns',
    'payables',
    'prices',
  ];
  const labels: Record<Tab, string> = {
    requisitions: 'Requisitions',
    orders: 'Purchase orders',
    receipts: 'Goods receipts',
    invoices: 'Invoices',
    payments: 'Payments',
    credits: 'Credit notes',
    returns: 'Returns',
    payables: 'Payables',
    prices: 'Price compare',
  };
  const urlTab = (): Tab => {
    const t = page.url.searchParams.get('tab');
    return TABS.includes(t as Tab) ? (t as Tab) : 'orders';
  };

  let tab = $state<Tab>(urlTab());
  let branches = $state<Branch[]>([]);
  let suppliers = $state<Supplier[]>([]);
  let products = $state<Product[]>([]);
  let branchFilter = $state('');
  let statusFilter = $state('');
  let loading = $state(true);
  let pageNum = $state(1);
  let total = $state(0);
  let busy = $state<string | null>(null);

  let requisitions = $state<Requisition[]>([]);
  let orders = $state<PurchaseOrder[]>([]);
  let receipts = $state<GoodsReceipt[]>([]);
  let invoices = $state<SupplierInvoice[]>([]);
  let payments = $state<SupplierPayment[]>([]);
  let credits = $state<SupplierCreditNote[]>([]);
  let returns_ = $state<SupplierReturn[]>([]);
  let payables = $state<Payable[]>([]);

  const canCreate = $derived(auth.can('purchasing.po.create'));
  const canApprove = $derived(auth.can('purchasing.po.approve'));
  const canGrn = $derived(auth.can('purchasing.grn.create'));
  const canInvoice = $derived(auth.can('purchasing.invoice.manage'));
  const canPay = $derived(auth.can('purchasing.payment.create'));

  // modals
  let reqOpen = $state(false);
  let poOpen = $state(false);
  let poEdit = $state<PurchaseOrder | null>(null);
  let grnOpen = $state(false);
  let grnPo = $state<PurchaseOrder | null>(null);
  let invOpen = $state(false);
  let payOpen = $state(false);
  let paySupplier = $state('');
  let creditOpen = $state(false);
  let creditApply = $state<SupplierCreditNote | null>(null);
  let retOpen = $state(false);
  // detail viewer
  let detailOpen = $state(false);
  let detailTitle = $state('');
  let detailFields = $state<[string, string][]>([]);
  let detailItems = $state<PurchaseDocItem[]>([]);

  async function loadBase() {
    try {
      const [b, s] = await Promise.all([
        api.get<Branch[]>('/api/v1/t/branches'),
        api.get<Supplier[]>('/api/v1/t/catalog/suppliers'),
      ]);
      branches = b;
      suppliers = s;
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Failed to load');
    }
  }

  async function ensureProducts() {
    if (products.length === 0) {
      const res = await api.list<Product>('/api/v1/t/catalog/products', { per_page: 200 });
      products = res.data;
    }
  }

  async function load() {
    loading = true;
    const q = { page: pageNum, per_page: PER_PAGE, branch_id: branchFilter, status: statusFilter };
    try {
      if (tab === 'requisitions') {
        const res = await api.list<Requisition>('/api/v1/t/purchasing/requisitions', q);
        requisitions = res.data;
        total = res.meta.total;
      } else if (tab === 'orders') {
        const res = await api.list<PurchaseOrder>('/api/v1/t/purchasing/orders', q);
        orders = res.data;
        total = res.meta.total;
      } else if (tab === 'receipts') {
        const res = await api.list<GoodsReceipt>('/api/v1/t/purchasing/receipts', q);
        receipts = res.data;
        total = res.meta.total;
      } else if (tab === 'invoices') {
        const res = await api.list<SupplierInvoice>('/api/v1/t/purchasing/invoices', q);
        invoices = res.data;
        total = res.meta.total;
      } else if (tab === 'payments') {
        const res = await api.list<SupplierPayment>('/api/v1/t/purchasing/payments', q);
        payments = res.data;
        total = res.meta.total;
      } else if (tab === 'credits') {
        const res = await api.list<SupplierCreditNote>('/api/v1/t/purchasing/credit-notes', q);
        credits = res.data;
        total = res.meta.total;
      } else if (tab === 'returns') {
        const res = await api.list<SupplierReturn>('/api/v1/t/purchasing/returns', q);
        returns_ = res.data;
        total = res.meta.total;
      } else if (tab === 'payables') {
        payables = await api.get<Payable[]>('/api/v1/t/purchasing/payables');
        total = payables.length;
      } else {
        await ensureProducts();
        total = 0;
      }
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Failed to load');
    } finally {
      loading = false;
    }
  }

  function switchTab(t: Tab) {
    tab = t;
    pageNum = 1;
    statusFilter = '';
    load();
  }

  async function act(path: string, done = 'Done') {
    busy = path;
    try {
      await api.post(path);
      toast.success(done);
      load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Failed');
    } finally {
      busy = null;
    }
  }

  function viewReq(req: Requisition) {
    detailTitle = `Requisition · ${req.branch_name}`;
    detailFields = [
      ['Status', req.status],
      ['Needed by', fmtDate(req.needed_by)],
      ['Note', req.note || '—'],
      ['Created', fmtDate(req.created_at)],
    ];
    detailItems = req.items;
    detailOpen = true;
  }

  function viewPo(po: PurchaseOrder) {
    detailTitle = `Order · ${po.supplier_name}`;
    detailFields = [
      ['Status', po.status],
      ['Branch', po.branch_name],
      ['Expected', fmtDate(po.expected_date)],
      ['Total', fmtMoney(po.total, po.currency)],
      ['Reference', po.reference || '—'],
      ['Created', fmtDate(po.created_at)],
    ];
    detailItems = po.items;
    detailOpen = true;
  }

  function viewDoc(title: string, d: GoodsReceipt | SupplierReturn) {
    detailTitle = title;
    detailFields = [
      ['Supplier', d.supplier_name],
      ['Branch', d.branch_name],
      ['Posted', fmtDate(d.created_at)],
    ];
    if ('reason' in d) {
      detailFields.push(['Reason', d.reason], ['Credit value', fmtMoney(d.total)]);
    }
    detailItems = d.items;
    detailOpen = true;
  }

  function viewInvoice(inv: SupplierInvoice) {
    detailTitle = `Invoice ${inv.invoice_no} · ${inv.supplier_name}`;
    detailFields = [
      ['Status', inv.status],
      ['Total', fmtMoney(inv.total, inv.currency)],
      ['Paid', fmtMoney(inv.amount_paid, inv.currency)],
      ['Balance', fmtMoney(inv.balance, inv.currency)],
      ['Invoice date', fmtDate(inv.invoice_date)],
      ['Due', fmtDate(inv.due_date)],
    ];
    detailItems = inv.items;
    detailOpen = true;
  }

  onMount(async () => {
    await loadBase();
    await load();
  });
</script>

<PageHeader title="Purchasing" sub="Orders, receipts, supplier bills and payments" icon="cart-in">
  {#snippet actions()}
    {#if canGrn}
      <Button
        variant="ghost"
        onclick={async () => {
          await ensureProducts();
          retOpen = true;
        }}
      >
        Return goods
      </Button>
    {/if}
    {#if canCreate}
      <Button
        onclick={async () => {
          poEdit = null;
          await ensureProducts();
          poOpen = true;
        }}
      >
        New order
      </Button>
    {/if}
  {/snippet}
</PageHeader>

<div class="tabs">
  {#each TABS as t (t)}
    <button class:active={tab === t} onclick={() => switchTab(t)}>{labels[t]}</button>
  {/each}
</div>

{#if tab !== 'payables' && tab !== 'prices'}
  <div class="filters">
    {#if tab === 'requisitions' || tab === 'orders' || tab === 'receipts' || tab === 'returns'}
      <select
        bind:value={branchFilter}
        onchange={() => {
          pageNum = 1;
          load();
        }}
      >
        <option value="">All branches</option>
        {#each branches as b (b.id)}<option value={b.id}>{b.name}</option>{/each}
      </select>
    {/if}
    {#if tab === 'requisitions' || tab === 'orders' || tab === 'invoices' || tab === 'credits'}
      <select
        bind:value={statusFilter}
        onchange={() => {
          pageNum = 1;
          load();
        }}
      >
        <option value="">All statuses</option>
        {#if tab === 'requisitions'}
          {#each ['draft', 'submitted', 'approved', 'rejected', 'converted', 'cancelled'] as s (s)}
            <option value={s}>{s}</option>
          {/each}
        {:else if tab === 'orders'}
          {#each ['draft', 'approved', 'partial', 'received', 'closed', 'cancelled'] as s (s)}
            <option value={s}>{s}</option>
          {/each}
        {:else if tab === 'invoices'}
          {#each ['open', 'part_paid', 'paid', 'void'] as s (s)}
            <option value={s}>{s.replace('_', ' ')}</option>
          {/each}
        {:else}
          {#each ['open', 'applied', 'void'] as s (s)}<option value={s}>{s}</option>{/each}
        {/if}
      </select>
    {/if}
    <span class="spacer"></span>
    {#if tab === 'requisitions' && canCreate}
      <Button
        size="sm"
        onclick={async () => {
          await ensureProducts();
          reqOpen = true;
        }}
      >
        New requisition
      </Button>
    {/if}
    {#if tab === 'invoices' && canInvoice}
      <Button size="sm" onclick={() => (invOpen = true)}>Record invoice</Button>
    {/if}
    {#if tab === 'payments' && canPay}
      <Button
        size="sm"
        onclick={() => {
          paySupplier = '';
          payOpen = true;
        }}
      >
        Pay supplier
      </Button>
    {/if}
    {#if tab === 'credits' && canInvoice}
      <Button
        size="sm"
        onclick={() => {
          creditApply = null;
          creditOpen = true;
        }}
      >
        New credit note
      </Button>
    {/if}
  </div>
{/if}

{#if tab === 'requisitions'}
  <RequisitionsPanel
    rows={requisitions}
    {suppliers}
    {loading}
    {busy}
    {canCreate}
    {canApprove}
    onview={viewReq}
    onact={act}
    onconverted={load}
  />
{:else if tab === 'prices'}
  <PricesPanel {products} {loading} />
{:else if tab === 'orders'}
  <OrdersPanel
    rows={orders}
    {loading}
    {busy}
    {canCreate}
    {canApprove}
    {canGrn}
    onview={viewPo}
    onedit={async (po) => {
      poEdit = po;
      await ensureProducts();
      poOpen = true;
    }}
    onreceive={async (po) => {
      grnPo = po;
      await ensureProducts();
      grnOpen = true;
    }}
    onact={act}
  />
{:else}
  <DocsPanels
    {tab}
    {loading}
    {busy}
    {receipts}
    {invoices}
    {payments}
    {credits}
    {returns_}
    {payables}
    {canInvoice}
    {canPay}
    onviewDoc={viewDoc}
    onviewInvoice={viewInvoice}
    onpay={(id) => {
      paySupplier = id;
      payOpen = true;
    }}
    onapply={(cn) => {
      creditApply = cn;
      creditOpen = true;
    }}
    onact={act}
  />
{/if}

{#if tab !== 'payables' && total > PER_PAGE}
  <Pager
    page={pageNum}
    perPage={PER_PAGE}
    {total}
    onpage={(p) => {
      pageNum = p;
      load();
    }}
  />
{/if}

<ReqModal bind:open={reqOpen} {branches} {products} onsaved={load} />
<PoModal bind:open={poOpen} {branches} {suppliers} {products} doc={poEdit} onsaved={load} />
<GrnModal bind:open={grnOpen} po={grnPo} onsaved={load} />
<InvoiceModal bind:open={invOpen} branchId="" {suppliers} {orders} onsaved={load} />
<PaymentModal bind:open={payOpen} {suppliers} supplierId={paySupplier} onsaved={load} />
<CreditModal
  bind:open={creditOpen}
  {suppliers}
  mode={creditApply ? 'apply' : 'create'}
  note_doc={creditApply}
  onsaved={load}
/>
<ReturnModal bind:open={retOpen} {branches} {suppliers} {products} onsaved={load} />
<DocDetail bind:open={detailOpen} title={detailTitle} fields={detailFields} items={detailItems} />

<style>
  .tabs {
    display: flex;
    gap: 4px;
    margin-bottom: 12px;
    border-bottom: 1px solid var(--color-border, #ddd);
  }
  .tabs button {
    background: none;
    border: none;
    padding: 8px 12px;
    font: inherit;
    font-size: var(--text-sm, 13px);
    color: var(--color-text-muted, #777);
    cursor: pointer;
    border-bottom: 2px solid transparent;
    margin-bottom: -1px;
  }
  .tabs button.active {
    color: var(--color-accent, #2563eb);
    border-bottom-color: var(--color-accent, #2563eb);
    font-weight: 600;
  }
  .filters {
    display: flex;
    gap: 8px;
    align-items: center;
    margin-bottom: 10px;
  }
  .filters select {
    padding: 6px 9px;
    border: 1px solid var(--border, #ddd);
    border-radius: 6px;
    background: var(--bg, #fff);
    color: var(--fg, #222);
  }
  .spacer {
    flex: 1;
  }
</style>
