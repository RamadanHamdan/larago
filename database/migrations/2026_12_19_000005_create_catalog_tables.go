package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createCatalogTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
CREATE TABLE suppliers (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  company text NOT NULL, name text NOT NULL, year text NOT NULL DEFAULT '',
  category text,                         -- ELEKTRONIK|MEUBELAIR|MAIN PRODUCT|LAINNYA
  address text, phone text, pic_name text, source text,
  is_top boolean NOT NULL DEFAULT false, top_year text,
  created_at timestamptz NOT NULL DEFAULT now(), created_by text,
  updated_at timestamptz NOT NULL DEFAULT now(), updated_by text,
  deleted_at timestamptz, deleted_by text,
  UNIQUE (company, name, year)
);
CREATE INDEX suppliers_list_idx ON suppliers (deleted_at, created_at DESC);
CREATE INDEX suppliers_top_idx ON suppliers (is_top, top_year DESC);
CREATE TABLE supplier_history (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  supplier_id uuid NOT NULL REFERENCES suppliers(id) ON DELETE CASCADE,
  version int NOT NULL,
  action text NOT NULL,
  changed_fields text[] NOT NULL DEFAULT '{}',
  snapshot jsonb NOT NULL,
  actor_name text,
  at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (supplier_id, version)
);

CREATE TABLE catalog_products (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  name text NOT NULL, specification text,
  category text, sub_category text, brand text, product_type text, sku text, unit text,
  price numeric(18,2), cost_price numeric(18,2), partner_price numeric(18,2),
  tax text, tax_percent numeric(6,2), price_after_tax numeric(18,2),
  mabel_link text, ardit_link text, tkdn_bmp numeric(6,2),
  is_preorder boolean NOT NULL DEFAULT false, preorder_duration int, preorder_status text,
  min_order int, stock int, sold int NOT NULL DEFAULT 0,
  stock_history jsonb NOT NULL DEFAULT '[]',
  label_type text, provider_type text, provider_name text, provider_location text, shipped_from text,
  main_photo_url text, other_photo_urls text[] NOT NULL DEFAULT '{}',
  is_draft boolean NOT NULL DEFAULT false, source text,
  extra_specs jsonb NOT NULL DEFAULT '{}',   -- atribut spesifikasi dinamis
  created_by uuid REFERENCES users(id), created_by_name text,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX catalog_products_cat_idx ON catalog_products (category, sub_category, brand);
CREATE TABLE catalog_product_photos (
  product_id uuid NOT NULL REFERENCES catalog_products(id) ON DELETE CASCADE,
  photo_key text NOT NULL,
  thumb_key text,
  position int NOT NULL DEFAULT 0,
  PRIMARY KEY (product_id, photo_key)
);
CREATE INDEX catalog_photo_key_idx ON catalog_product_photos (photo_key);

CREATE TABLE product_categories (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  code text NOT NULL UNIQUE,
  name text NOT NULL, description text, icon_bg text,
  super_admin_only boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE product_documents (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  category_id uuid NOT NULL REFERENCES product_categories(id),
  name text NOT NULL, file_type text, size_bytes bigint, url text NOT NULL,
  is_locked boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
`)

	return err
}
