/** Editable row shapes for ProductForm's repeating child lists. `variant`
 *  holds the variant *name* during editing — the server resolves it to an id. */
export interface VariantRow {
  name: string;
  sku: string;
  price: string;
}

export interface BarcodeRow {
  code: string;
  variant: string; // variant name ('' = whole product)
  pack_qty: string;
}

export interface ComponentRow {
  product_id: string;
  qty: string;
}

export interface AttrRow {
  key: string;
  value: string;
}

export interface SupplierRow {
  supplier_id: string;
  supplier_sku: string;
  cost: string;
  lead_time_days: string;
  is_preferred: boolean;
}

export interface ReorderRow {
  branch_id: string;
  variant_id: string; // variant public id ('' = whole product)
  min_qty: string;
  target_qty: string;
}
