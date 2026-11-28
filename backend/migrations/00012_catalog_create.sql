-- +goose Up
-- Phase 4: catalogue — categories, brands, units, products, variants,
-- barcodes, suppliers, supplier codes, reorder levels, images.

CREATE TABLE categories (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id  BIGINT UNSIGNED NOT NULL,
    public_id  CHAR(26)        NOT NULL,
    parent_id  BIGINT UNSIGNED NULL,
    name       VARCHAR(120)    NOT NULL,
    sort       INT             NOT NULL DEFAULT 0,
    created_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_categories_pub (tenant_id, public_id),
    UNIQUE KEY uq_categories_name (tenant_id, parent_id, name),
    KEY ix_categories_parent (tenant_id, parent_id),
    CONSTRAINT fk_categories_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_categories_parent FOREIGN KEY (parent_id) REFERENCES categories (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE brands (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id  BIGINT UNSIGNED NOT NULL,
    public_id  CHAR(26)        NOT NULL,
    name       VARCHAR(120)    NOT NULL,
    created_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_brands_pub (tenant_id, public_id),
    UNIQUE KEY uq_brands_name (tenant_id, name),
    CONSTRAINT fk_brands_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Units of measure. tenant_id NULL rows are shared built-ins; factor-to-base
-- converts inside a kind (qty_in_base = qty * factor). pkg/unitconv does the
-- arithmetic; per-product packaging conversions live on product_barcodes.
CREATE TABLE units (
    id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id    BIGINT UNSIGNED NULL,
    code         VARCHAR(30)     NOT NULL,
    name         VARCHAR(60)     NOT NULL,
    kind         ENUM('count','mass','volume','length','time') NOT NULL,
    base_unit_id BIGINT UNSIGNED NULL,
    factor       DECIMAL(24,8)   NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_units_code (tenant_id, code),
    CONSTRAINT fk_units_base FOREIGN KEY (base_unit_id) REFERENCES units (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO units (tenant_id, code, name, kind, base_unit_id, factor) VALUES
    (NULL, 'pc',    'Piece',      'count',  NULL, 1),
    (NULL, 'dozen', 'Dozen',      'count',  NULL, 12),
    (NULL, 'box25', 'Box of 25',  'count',  NULL, 25),
    (NULL, 'kg',    'Kilogram',   'mass',   NULL, 1),
    (NULL, 'g',     'Gram',       'mass',   NULL, 0.001),
    (NULL, 'l',     'Litre',      'volume', NULL, 1),
    (NULL, 'ml',    'Millilitre', 'volume', NULL, 0.001),
    (NULL, 'm',     'Metre',      'length', NULL, 1),
    (NULL, 'cm',    'Centimetre', 'length', NULL, 0.01),
    (NULL, 'hr',    'Hour',       'time',   NULL, 1),
    (NULL, 'min',   'Minute',     'time',   NULL, 0.016666667);

UPDATE units SET base_unit_id = (SELECT id FROM (SELECT id FROM units WHERE code = 'pc') t)  WHERE tenant_id IS NULL AND kind = 'count'  AND code <> 'pc';
UPDATE units SET base_unit_id = (SELECT id FROM (SELECT id FROM units WHERE code = 'kg') t)  WHERE tenant_id IS NULL AND kind = 'mass'   AND code <> 'kg';
UPDATE units SET base_unit_id = (SELECT id FROM (SELECT id FROM units WHERE code = 'l')  t)  WHERE tenant_id IS NULL AND kind = 'volume' AND code <> 'l';
UPDATE units SET base_unit_id = (SELECT id FROM (SELECT id FROM units WHERE code = 'm')  t)  WHERE tenant_id IS NULL AND kind = 'length' AND code <> 'm';
UPDATE units SET base_unit_id = (SELECT id FROM (SELECT id FROM units WHERE code = 'hr') t)  WHERE tenant_id IS NULL AND kind = 'time'   AND code <> 'hr';

-- tracking_mode is per-product: how Phase 5 inventory tracks this item.
--   quantity    plain counted stock (default)
--   variant     stock per variant row (fashion sizes/colours)
--   serialized  one row per serial / dual-IMEI unit (electronics)
--   batch       lot-tracked with expiry (FEFO)
--   weighted    sold by measured mass (butchery, produce, scale barcodes)
--   length      sold by measured length (hardware: cable, fabric, steel)
--   composite   assembled from components; stock derives from parts
-- No industry columns on products — vertical data lives in extension tables.
CREATE TABLE products (
    id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id     BIGINT UNSIGNED NOT NULL,
    public_id     CHAR(26)        NOT NULL,
    sku           VARCHAR(64)     NOT NULL,
    name          VARCHAR(180)    NOT NULL,
    description   TEXT            NULL,
    kind          ENUM('standard','service','packaged','composite') NOT NULL DEFAULT 'standard',
    tracking_mode ENUM('quantity','variant','serialized','batch','weighted','length','composite') NOT NULL DEFAULT 'quantity',
    category_id   BIGINT UNSIGNED NULL,
    brand_id      BIGINT UNSIGNED NULL,
    unit_id       BIGINT UNSIGNED NULL,
    sell_by       ENUM('unit','weight','length') NOT NULL DEFAULT 'unit',
    price         DECIMAL(15,2)   NOT NULL DEFAULT 0,
    cost          DECIMAL(15,2)   NULL,
    vat_rate      DECIMAL(5,2)    NULL,
    tax_category  ENUM('standard','zero_rated','exempt') NOT NULL DEFAULT 'standard',
    deposit       DECIMAL(15,2)   NULL,
    track_stock   TINYINT(1)      NOT NULL DEFAULT 1,
    attributes    JSON            NULL,
    status        ENUM('active','archived') NOT NULL DEFAULT 'active',
    created_at    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_products_pub (tenant_id, public_id),
    UNIQUE KEY uq_products_sku (tenant_id, sku),
    KEY ix_products_name (tenant_id, name),
    KEY ix_products_category (tenant_id, category_id),
    CONSTRAINT fk_products_tenant   FOREIGN KEY (tenant_id)   REFERENCES tenants (id),
    CONSTRAINT fk_products_category FOREIGN KEY (category_id) REFERENCES categories (id),
    CONSTRAINT fk_products_brand    FOREIGN KEY (brand_id)    REFERENCES brands (id),
    CONSTRAINT fk_products_unit     FOREIGN KEY (unit_id)     REFERENCES units (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE product_variants (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id  BIGINT UNSIGNED NOT NULL,
    product_id BIGINT UNSIGNED NOT NULL,
    public_id  CHAR(26)        NOT NULL,
    sku        VARCHAR(64)     NULL,
    name       VARCHAR(120)    NOT NULL,
    price      DECIMAL(15,2)   NULL,
    attributes JSON            NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_variants_pub (tenant_id, public_id),
    UNIQUE KEY uq_variants_sku (tenant_id, sku),
    KEY ix_variants_product (product_id),
    CONSTRAINT fk_variants_tenant  FOREIGN KEY (tenant_id)  REFERENCES tenants (id),
    CONSTRAINT fk_variants_product FOREIGN KEY (product_id) REFERENCES products (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE product_barcodes (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id  BIGINT UNSIGNED NOT NULL,
    product_id BIGINT UNSIGNED NOT NULL,
    variant_id BIGINT UNSIGNED NULL,
    barcode    VARCHAR(64)     NOT NULL,
    pack_qty   DECIMAL(15,3)   NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    UNIQUE KEY uq_barcodes_code (tenant_id, barcode),
    KEY ix_barcodes_product (product_id),
    CONSTRAINT fk_barcodes_tenant  FOREIGN KEY (tenant_id)  REFERENCES tenants (id),
    CONSTRAINT fk_barcodes_product FOREIGN KEY (product_id) REFERENCES products (id) ON DELETE CASCADE,
    CONSTRAINT fk_barcodes_variant FOREIGN KEY (variant_id) REFERENCES product_variants (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE product_components (
    product_id   BIGINT UNSIGNED NOT NULL,
    component_id BIGINT UNSIGNED NOT NULL,
    qty          DECIMAL(15,3)   NOT NULL,
    PRIMARY KEY (product_id, component_id),
    CONSTRAINT fk_components_product   FOREIGN KEY (product_id)   REFERENCES products (id) ON DELETE CASCADE,
    CONSTRAINT fk_components_component FOREIGN KEY (component_id) REFERENCES products (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Supplier registry (the `suppliers` module). Phase 7 purchasing extends this
-- with payment terms, contacts and documents.
CREATE TABLE suppliers (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id  BIGINT UNSIGNED NOT NULL,
    public_id  CHAR(26)        NOT NULL,
    name       VARCHAR(160)    NOT NULL,
    phone      VARCHAR(20)     NULL,
    email      VARCHAR(160)    NULL,
    status     ENUM('active','archived') NOT NULL DEFAULT 'active',
    created_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_suppliers_pub (tenant_id, public_id),
    UNIQUE KEY uq_suppliers_name (tenant_id, name),
    CONSTRAINT fk_suppliers_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- The supplier's own product codes: reordering uses THEIR sku, not ours.
CREATE TABLE product_suppliers (
    product_id     BIGINT UNSIGNED NOT NULL,
    supplier_id    BIGINT UNSIGNED NOT NULL,
    supplier_sku   VARCHAR(64)     NOT NULL,
    cost           DECIMAL(15,2)   NULL,
    lead_time_days INT             NOT NULL DEFAULT 0,
    is_preferred   TINYINT(1)      NOT NULL DEFAULT 0,
    PRIMARY KEY (product_id, supplier_id),
    CONSTRAINT fk_psup_product  FOREIGN KEY (product_id)  REFERENCES products (id) ON DELETE CASCADE,
    CONSTRAINT fk_psup_supplier FOREIGN KEY (supplier_id) REFERENCES suppliers (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Per-branch reorder points; Phase 5 compares them to stock_balances.
CREATE TABLE reorder_levels (
    tenant_id  BIGINT UNSIGNED NOT NULL,
    branch_id  BIGINT UNSIGNED NOT NULL,
    product_id BIGINT UNSIGNED NOT NULL,
    variant_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
    min_qty    DECIMAL(16,4)   NOT NULL DEFAULT 0,
    target_qty DECIMAL(16,4)   NOT NULL DEFAULT 0,
    PRIMARY KEY (tenant_id, branch_id, product_id, variant_id),
    CONSTRAINT fk_rl_tenant  FOREIGN KEY (tenant_id)  REFERENCES tenants (id),
    CONSTRAINT fk_rl_branch  FOREIGN KEY (branch_id)  REFERENCES branches (id),
    CONSTRAINT fk_rl_product FOREIGN KEY (product_id) REFERENCES products (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE product_images (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    product_id BIGINT UNSIGNED NOT NULL,
    path       VARCHAR(255)    NOT NULL,
    sort       INT             NOT NULL DEFAULT 0,
    created_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY ix_images_product (product_id),
    CONSTRAINT fk_images_product FOREIGN KEY (product_id) REFERENCES products (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- +goose Down
DROP TABLE IF EXISTS product_images;
DROP TABLE IF EXISTS reorder_levels;
DROP TABLE IF EXISTS product_suppliers;
DROP TABLE IF EXISTS suppliers;
DROP TABLE IF EXISTS product_components;
DROP TABLE IF EXISTS product_barcodes;
DROP TABLE IF EXISTS product_variants;
DROP TABLE IF EXISTS products;
DROP TABLE IF EXISTS units;
DROP TABLE IF EXISTS brands;
DROP TABLE IF EXISTS categories;
