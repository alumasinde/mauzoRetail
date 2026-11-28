<script lang="ts">
  import type {
    Branch,
    Brand,
    Category,
    ProductDetail,
    ProductKind,
    SellBy,
    Supplier,
    TaxCategory,
    TrackingMode,
    Unit,
  } from '@mauzoretail/types';
  import { Button, Modal, Switch, TextField, toast } from '@mauzoretail/ui';
  import { ApiError } from '@mauzoretail/api-client';
  import RowSection from './RowSection.svelte';
  import type { AttrRow, BarcodeRow, ComponentRow, ReorderRow, SupplierRow, VariantRow } from './rows.ts';

  interface Props {
    open: boolean;
    product: ProductDetail | null;
    categories: Category[];
    brands: Brand[];
    units: Unit[];
    suppliers: Supplier[];
    branches: Branch[];
    /** Active products for the composite-component picker. */
    products: { id: string; sku: string; name: string }[];
    onsaved: () => void;
    save: (body: unknown) => Promise<unknown>;
    /** Persists reorder levels for a saved product (PUT /reorder). */
    saveReorder?: (productId: string, levels: unknown) => Promise<unknown>;
  }

  let {
    open = $bindable(),
    product,
    categories,
    brands,
    units,
    suppliers,
    branches,
    products,
    onsaved,
    save,
    saveReorder,
  }: Props = $props();

  const KINDS: { value: ProductKind; label: string }[] = [
    { value: 'standard', label: 'Standard' },
    { value: 'service', label: 'Service' },
    { value: 'packaged', label: 'Packaged' },
    { value: 'composite', label: 'Composite (made of other products)' },
  ];

  const TAX: { value: TaxCategory; label: string }[] = [
    { value: 'standard', label: 'Standard-rated (VAT)' },
    { value: 'zero_rated', label: 'Zero-rated (0% VAT)' },
    { value: 'exempt', label: 'Exempt (no VAT)' },
  ];

  const TRACKING: { value: TrackingMode | ''; label: string }[] = [
    { value: '', label: 'Auto — derived from the choices above' },
    { value: 'quantity', label: 'Quantity (counted stock)' },
    { value: 'variant', label: 'Per variant' },
    { value: 'serialized', label: 'Serialised (serial / IMEI per unit)' },
    { value: 'batch', label: 'Batch / lot with expiry' },
  ];

  let sku = $state('');
  let name = $state('');
  let description = $state('');
  let kind = $state<ProductKind>('standard');
  let sellBy = $state<SellBy>('unit');
  let categoryId = $state('');
  let brandId = $state('');
  let unitCode = $state('');
  let price = $state('');
  let cost = $state('');
  let vatRate = $state('');
  let taxCategory = $state<TaxCategory>('standard');
  let trackingMode = $state<TrackingMode | ''>('');
  let deposit = $state('');
  let trackStock = $state(true);
  let variants = $state<VariantRow[]>([]);
  let barcodes = $state<BarcodeRow[]>([]);
  let components = $state<ComponentRow[]>([]);
  let supplierRows = $state<SupplierRow[]>([]);
  let reorderRows = $state<ReorderRow[]>([]);
  let attrs = $state<AttrRow[]>([]);
  let saving = $state(false);
  let errors = $state<Record<string, string>>({});

  const isService = $derived(kind === 'service');
  const isComposite = $derived(kind === 'composite');
  const measured = $derived(sellBy === 'weight' || sellBy === 'length');
  const measuredKind = $derived(sellBy === 'weight' ? 'mass' : sellBy === 'length' ? 'length' : '');
  // Units filtered to the measured kind when selling by weight/length.
  const unitOptions = $derived(measuredKind ? units.filter((u) => u.kind === measuredKind) : units);
  // The tracking mode the server will store, given auto/derived rules.
  const effectiveTracking = $derived<TrackingMode>(
    isComposite
      ? 'composite'
      : sellBy === 'weight'
        ? 'weighted'
        : sellBy === 'length'
          ? 'length'
          : trackingMode || (variants.some((v) => v.name.trim()) ? 'variant' : 'quantity'),
  );

  // Populate the form when `product` changes (null → blank create form).
  $effect(() => {
    if (!open) return;
    const p = product;
    sku = p?.sku ?? '';
    name = p?.name ?? '';
    kind = p?.kind ?? 'standard';
    sellBy = p?.sell_by ?? 'unit';
    categoryId = p?.category_id ?? '';
    brandId = p?.brand_id ?? '';
    unitCode = p?.unit_code ?? '';
    price = p?.price ?? '';
    cost = p?.cost ?? '';
    vatRate = p?.vat_rate ?? '';
    taxCategory = p?.tax_category ?? 'standard';
    trackingMode = derivedToUser(p?.tracking_mode);
    deposit = p?.deposit ?? '';
    trackStock = p?.track_stock ?? true;
    variants = p?.variants.map((v) => ({ name: v.name, sku: v.sku ?? '', price: v.price ?? '' })) ?? [];
    barcodes =
      p?.barcodes.map((b) => ({
        code: b.code,
        variant: p.variants.find((v) => v.id === b.variant_id)?.name ?? '',
        pack_qty: b.pack_qty,
      })) ?? [];
    components = p?.components.map((c) => ({ product_id: c.product_id, qty: c.qty })) ?? [];
    supplierRows =
      p?.suppliers.map((s) => ({
        supplier_id: s.supplier_id,
        supplier_sku: s.supplier_sku,
        cost: s.cost ?? '',
        lead_time_days: s.lead_time_days ? String(s.lead_time_days) : '',
        is_preferred: s.is_preferred,
      })) ?? [];
    reorderRows =
      p?.reorder_levels.map((r) => ({
        branch_id: r.branch_id,
        variant_id: r.variant_id ?? '',
        min_qty: r.min_qty,
        target_qty: r.target_qty,
      })) ?? [];
    attrs = Object.entries(p?.attributes ?? {}).map(([key, value]) => ({ key, value }));
    description = '';
    errors = {};
  });

  // Modes the server derives (weighted/length/composite) are sent as auto —
  // the user-selectable list only carries the free choices.
  function derivedToUser(m: TrackingMode | undefined): TrackingMode | '' {
    if (!m || m === 'weighted' || m === 'length' || m === 'composite') return '';
    return m;
  }

  function body() {
    const attributes: Record<string, string> = {};
    for (const a of attrs) if (a.key.trim()) attributes[a.key.trim()] = a.value;
    return {
      sku: sku.trim(),
      name: name.trim(),
      description,
      kind,
      tracking_mode: trackingMode || undefined,
      sell_by: sellBy,
      category_id: categoryId || null,
      brand_id: brandId || null,
      unit_code: unitCode,
      price,
      cost,
      vat_rate: vatRate,
      tax_category: taxCategory,
      deposit,
      track_stock: trackStock,
      attributes: Object.keys(attributes).length ? attributes : undefined,
      variants: variants
        .filter((v) => v.name.trim())
        .map((v) => ({ name: v.name.trim(), sku: v.sku.trim(), price: v.price || null })),
      barcodes: barcodes
        .filter((b) => b.code.trim())
        .map((b) => ({
          code: b.code.trim(),
          variant_id: b.variant || null, // name during create — server resolves
          pack_qty: b.pack_qty || '1',
        })),
      components: isComposite
        ? components.filter((c) => c.product_id).map((c) => ({ product_id: c.product_id, qty: c.qty }))
        : [],
      suppliers: supplierRows
        .filter((s) => s.supplier_id)
        .map((s) => ({
          supplier_id: s.supplier_id,
          supplier_sku: s.supplier_sku.trim(),
          cost: s.cost || undefined,
          lead_time_days: s.lead_time_days ? Number(s.lead_time_days) : undefined,
          is_preferred: s.is_preferred,
        })),
    };
  }

  function reorderBody() {
    return {
      levels: reorderRows
        .filter((r) => r.branch_id)
        .map((r) => ({
          branch_id: r.branch_id,
          variant_id: r.variant_id || undefined,
          min_qty: r.min_qty || '0',
          target_qty: r.target_qty || undefined,
        })),
    };
  }

  async function submit() {
    saving = true;
    errors = {};
    try {
      const saved = (await save(body())) as ProductDetail | undefined;
      // Reorder levels live on their own endpoint; save them when the form
      // carries any (or had levels before and they were cleared).
      if (saveReorder && saved?.id && (reorderRows.length > 0 || (product?.reorder_levels.length ?? 0) > 0)) {
        await saveReorder(saved.id, reorderBody());
      }
      toast.success(product ? 'Product updated' : 'Product created');
      open = false;
      onsaved();
    } catch (e) {
      if (e instanceof ApiError && e.details) errors = e.details as Record<string, string>;
      else toast.error(e instanceof ApiError ? e.message : 'Save failed');
    } finally {
      saving = false;
    }
  }
</script>

<Modal bind:open title={product ? 'Edit product' : 'New product'} size="lg">
  <div class="grid">
    <TextField label="SKU *" bind:value={sku} error={errors.sku} />
    <TextField label="Name *" bind:value={name} error={errors.name} />
    <label class="field">
      <span>Kind</span>
      <select bind:value={kind}>
        {#each KINDS as k (k.value)}<option value={k.value}>{k.label}</option>{/each}
      </select>
    </label>
    <label class="field">
      <span>Sell by</span>
      <select bind:value={sellBy} disabled={isService}>
        <option value="unit">Unit / each</option>
        <option value="weight">Weight (price per kg)</option>
        <option value="length">Length (price per metre)</option>
      </select>
    </label>
    <label class="field">
      <span>Stock tracking</span>
      <select bind:value={trackingMode} disabled={isComposite || measured || isService}>
        {#each TRACKING as t (t.value)}<option value={t.value}>{t.label}</option>{/each}
      </select>
      <small class="hint">Effective: {effectiveTracking}</small>
    </label>
    <label class="field">
      <span>Tax category</span>
      <select bind:value={taxCategory}>
        {#each TAX as t (t.value)}<option value={t.value}>{t.label}</option>{/each}
      </select>
    </label>
    <label class="field">
      <span>Category</span>
      <select bind:value={categoryId}>
        <option value="">—</option>
        {#each categories as c (c.id)}<option value={c.id}>{c.name}</option>{/each}
      </select>
    </label>
    <label class="field">
      <span>Brand</span>
      <select bind:value={brandId}>
        <option value="">—</option>
        {#each brands as b (b.id)}<option value={b.id}>{b.name}</option>{/each}
      </select>
    </label>
    <label class="field">
      <span>Unit{measured ? ' *' : ''}</span>
      <select bind:value={unitCode}>
        <option value="">—</option>
        {#each unitOptions as u (u.id)}<option value={u.code}>{u.name} ({u.code})</option>{/each}
      </select>
      {#if errors.unit_code}<small class="err">{errors.unit_code}</small>{/if}
    </label>
    <TextField
      label={measured ? 'Price per unit *' : 'Price *'}
      bind:value={price}
      error={errors.price}
      placeholder="0.00"
    />
    <TextField label="Cost" bind:value={cost} placeholder="0.00" />
    <TextField label="VAT rate %" bind:value={vatRate} placeholder="16" />
    <TextField label="Deposit (e.g. bottle)" bind:value={deposit} placeholder="0.00" />
    <div class="switch">
      <Switch
        checked={trackStock}
        label="Track stock"
        disabled={isService}
        onchange={(v) => (trackStock = v)}
      />
    </div>
  </div>

  <RowSection
    title="Barcodes"
    items={barcodes}
    cols="1fr 1fr 100px"
    onadd={() => (barcodes = [...barcodes, { code: '', variant: '', pack_qty: '1' }])}
    onremove={(i) => (barcodes = barcodes.filter((_, j) => j !== i))}
  >
    {#snippet row(b: BarcodeRow)}
      <input placeholder="Scan or type code" bind:value={b.code} />
      <select bind:value={b.variant}>
        <option value="">Whole product</option>
        {#each variants.filter((v) => v.name.trim()) as v (v.name)}<option value={v.name}>
            {v.name}
          </option>{/each}
      </select>
      <input class="qty" placeholder="Pack qty" bind:value={b.pack_qty} />
    {/snippet}
  </RowSection>

  <RowSection
    title="Variants"
    items={variants}
    cols="1fr 1fr 110px"
    onadd={() => (variants = [...variants, { name: '', sku: '', price: '' }])}
    onremove={(i) => (variants = variants.filter((_, j) => j !== i))}
  >
    {#snippet row(v: VariantRow)}
      <input placeholder="Name (e.g. 500ml, Red, Crate of 24)" bind:value={v.name} />
      <input placeholder="SKU" bind:value={v.sku} />
      <input class="qty" placeholder="Price (− same)" bind:value={v.price} />
    {/snippet}
  </RowSection>

  {#if isComposite}
    <RowSection
      title="Components *"
      items={components}
      cols="1fr 100px"
      onadd={() => (components = [...components, { product_id: '', qty: '1' }])}
      onremove={(i) => (components = components.filter((_, j) => j !== i))}
    >
      {#snippet row(c: ComponentRow)}
        <select bind:value={c.product_id}>
          <option value="">Choose product…</option>
          {#each products.filter((p) => p.sku !== sku) as p (p.id)}<option value={p.id}>
              {p.name} ({p.sku})
            </option>{/each}
        </select>
        <input class="qty" placeholder="Qty" bind:value={c.qty} />
      {/snippet}
    </RowSection>
  {/if}

  <RowSection
    title="Suppliers"
    items={supplierRows}
    cols="1.4fr 1fr 90px 80px 60px"
    onadd={() =>
      (supplierRows = [
        ...supplierRows,
        { supplier_id: '', supplier_sku: '', cost: '', lead_time_days: '', is_preferred: false },
      ])}
    onremove={(i) => (supplierRows = supplierRows.filter((_, j) => j !== i))}
  >
    {#snippet row(s: SupplierRow)}
      <select bind:value={s.supplier_id}>
        <option value="">Choose supplier…</option>
        {#each suppliers as sup (sup.id)}<option value={sup.id}>{sup.name}</option>{/each}
      </select>
      <input placeholder="Their SKU" bind:value={s.supplier_sku} />
      <input class="qty" placeholder="Cost" bind:value={s.cost} />
      <input class="qty" placeholder="Lead days" bind:value={s.lead_time_days} />
      <label class="pref"><input type="checkbox" bind:checked={s.is_preferred} /> Pref</label>
    {/snippet}
  </RowSection>

  {#if trackStock && !isService}
    <RowSection
      title="Reorder points"
      items={reorderRows}
      cols="1.4fr 1fr 100px 100px"
      onadd={() =>
        (reorderRows = [...reorderRows, { branch_id: '', variant_id: '', min_qty: '', target_qty: '' }])}
      onremove={(i) => (reorderRows = reorderRows.filter((_, j) => j !== i))}
    >
      {#snippet row(r: ReorderRow)}
        <select bind:value={r.branch_id}>
          <option value="">Choose branch…</option>
          {#each branches as b (b.id)}<option value={b.id}>{b.name}</option>{/each}
        </select>
        <select bind:value={r.variant_id}>
          <option value="">Whole product</option>
          {#each product?.variants ?? [] as v (v.id)}<option value={v.id}>{v.name}</option>{/each}
        </select>
        <input class="qty" placeholder="Min qty" bind:value={r.min_qty} />
        <input class="qty" placeholder="Target qty" bind:value={r.target_qty} />
      {/snippet}
    </RowSection>
  {/if}

  <RowSection
    title="Attributes"
    items={attrs}
    cols="1fr 1fr"
    onadd={() => (attrs = [...attrs, { key: '', value: '' }])}
    onremove={(i) => (attrs = attrs.filter((_, j) => j !== i))}
  >
    {#snippet row(a: AttrRow)}
      <input placeholder="Key (e.g. cut, origin)" bind:value={a.key} />
      <input placeholder="Value" bind:value={a.value} />
    {/snippet}
  </RowSection>

  {#snippet footer()}
    <Button variant="ghost" onclick={() => (open = false)}>Cancel</Button>
    <Button onclick={submit} disabled={saving}>{saving ? 'Saving…' : 'Save product'}</Button>
  {/snippet}
</Modal>

<style>
  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
    gap: 0.75rem;
  }
  .field {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
    font-size: 0.85rem;
  }
  .field span {
    font-weight: 500;
    color: var(--text-muted, #667);
  }
  select,
  input {
    padding: 0.45rem 0.6rem;
    border: 1px solid var(--border, #d8dce3);
    border-radius: 6px;
    font: inherit;
    background: var(--surface, #fff);
  }
  .err {
    color: var(--danger, #c0392b);
    font-size: 0.75rem;
  }
  .hint {
    color: var(--text-muted, #667);
    font-size: 0.72rem;
  }
  .pref {
    display: flex;
    align-items: center;
    gap: 0.3rem;
    font-size: 0.8rem;
    color: var(--text-muted, #667);
  }
  .switch {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.85rem;
    margin-top: 1.2rem;
  }
</style>
