// One working-cart line — shared by the till orchestrator and its panes.
export interface CartLine {
  key: string;
  product_id: string;
  variant_id?: string;
  description: string;
  sku: string;
  qty: string;
  unit_price: string;
  discount_pct?: string;
  overridden?: boolean;
  serialized?: boolean;
  serials: string[];
}
