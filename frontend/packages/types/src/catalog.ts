// ---- Catalog (Phase 4) -----------------------------------------------------

export interface Category {
  id: string;
  parent_id: string | null;
  name: string;
  sort: number;
  product_count: number;
  created_at: string;
}

export interface Brand {
  id: string;
  name: string;
  product_count: number;
}

export type UnitKind = 'count' | 'mass' | 'volume' | 'length' | 'time';

export interface Unit {
  id: string;
  code: string;
  name: string;
  kind: UnitKind;
  base_code: string | null;
  factor: string | null;
  built_in: boolean;
}

export type ProductKind = 'standard' | 'service' | 'packaged' | 'composite';
export type SellBy = 'unit' | 'weight' | 'length';
export type TrackingMode =
  'quantity' | 'variant' | 'serialized' | 'batch' | 'weighted' | 'length' | 'composite';
export type TaxCategory = 'standard' | 'zero_rated' | 'exempt';

export interface ProductVariant {
  id: string;
  sku: string | null;
  name: string;
  price: string | null;
  attributes: Record<string, string> | null;
}

export interface ProductBarcode {
  code: string;
  variant_id: string | null;
  pack_qty: string;
}

export interface ProductComponent {
  product_id: string;
  sku: string;
  name: string;
  qty: string;
}

export interface ProductImage {
  id: number;
  url: string;
  sort: number;
}

export interface Supplier {
  id: string;
  name: string;
  phone: string;
  email: string;
  tax_pin?: string;
  payment_terms?: string;
  credit_limit?: string;
  address?: string;
  notes?: string;
  status: string;
  product_count: number;
  contacts?: SupplierContact[];
}

/** A named person at the supplier (Phase 6). */
export interface SupplierContact {
  id: number;
  name: string;
  first_name: string;
  last_name: string;
  phone?: string;
  email?: string;
  role?: string;
  is_primary: boolean;
}

export interface ProductSupplier {
  supplier_id: string;
  supplier_name: string;
  supplier_sku: string;
  cost: string | null;
  lead_time_days: number;
  is_preferred: boolean;
}

export interface ReorderLevel {
  branch_id: string;
  branch_name: string;
  variant_id: string | null;
  min_qty: string;
  target_qty: string;
}

export interface Product {
  id: string;
  sku: string;
  name: string;
  kind: ProductKind;
  tracking_mode: TrackingMode;
  category_id: string | null;
  brand_id: string | null;
  unit_code: string | null;
  sell_by: SellBy;
  price: string;
  cost: string | null;
  vat_rate: string | null;
  tax_category: TaxCategory;
  deposit: string | null;
  track_stock: boolean;
  attributes: Record<string, string> | null;
  status: string;
  category_name: string | null;
  brand_name: string | null;
  image_url: string | null;
  stock: string | null;
  low_stock: boolean;
  updated_at: string;
}

/** GET /t/catalog/overview — KPI cards on the products page. */
export interface CatalogOverview {
  total: number;
  active: number;
  archived: number;
  low_stock: number;
  added_30d: number;
  delta_pct: number | null;
  delta_active: number | null;
  trend_total: number[];
  trend_active: number[];
  trend_archived: number[];
  trend_low_stock: number[];
}

export interface ProductDetail extends Product {
  variants: ProductVariant[];
  barcodes: ProductBarcode[];
  components: ProductComponent[];
  images: ProductImage[];
  suppliers: ProductSupplier[];
  reorder_levels: ReorderLevel[];
}

export interface ImportReport {
  created: number;
  updated: number;
  errors: { row: number; message: string }[];
}

export interface Label {
  product_id: string;
  name: string;
  price: string;
  barcode: string;
  pattern: boolean[];
}
