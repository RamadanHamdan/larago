package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createDirectoryTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
CREATE TABLE provinces (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  name text NOT NULL UNIQUE,
  created_at timestamptz NOT NULL DEFAULT now(), created_by text,
  updated_at timestamptz NOT NULL DEFAULT now(), updated_by text,
  deleted_at timestamptz, deleted_by text
);
CREATE TABLE cities (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  province_id uuid NOT NULL REFERENCES provinces(id),
  code text NOT NULL UNIQUE, name text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(), created_by text,
  updated_at timestamptz NOT NULL DEFAULT now(), updated_by text,
  deleted_at timestamptz, deleted_by text
);

-- Referensi KLPD (sekitar 127 ribu baris)
CREATE TABLE klpd_units (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  klpd text, institution text, work_unit text, city text
);
CREATE INDEX klpd_units_lookup_idx ON klpd_units (institution, klpd, city, work_unit);

CREATE TABLE companies (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  institution text, work_unit text, city text, klpd text, ring_status text,
  pic_name text, pic_phone text, pic_position text, pic_role text,
  approval_status text
);
CREATE INDEX companies_lookup_idx ON companies (institution, work_unit);
CREATE TABLE company_requests (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  institution text, work_unit text, city text, klpd text, ring_status text,
  pic_name text, pic_phone text, pic_position text, pic_role text,
  status text NOT NULL,
  requested_by uuid REFERENCES users(id), requested_by_name text, requested_at timestamptz,
  reviewed_by text, reviewed_at timestamptz,
  approved_company_id uuid REFERENCES companies(id), approved_at timestamptz,
  rejected_at timestamptz, reject_reason text
);
CREATE TABLE company_history (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  company_ref text NOT NULL,             -- id companies atau company_requests
  at timestamptz NOT NULL DEFAULT now(),
  action text NOT NULL, actor_name text, note text
);

-- Database prospek: gabungan database_b2b, database_b2g, input_database
CREATE TABLE prospect_entities (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  source text NOT NULL CHECK (source IN ('B2B','B2G','INPUT')),
  code text NOT NULL,                    -- code_input
  name text,                             -- nama_perusahaan / namaEntitas / satuanKerja
  institution text, entity_type text, business_field text, segment text, segmentation text,
  klpd text, ring text, province text, city text, address text,
  relevant_product text, listed_brand text, other_brand text, brand_owner text,
  data_source text, product_link text, store_link text,
  requestor text, assigned_to text, internal_sales text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (source, code)
);
CREATE INDEX prospect_entities_name_idx ON prospect_entities (name);
CREATE INDEX prospect_entities_area_idx ON prospect_entities (province, city);
CREATE TABLE prospect_contacts (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  entity_id uuid NOT NULL REFERENCES prospect_entities(id) ON DELETE CASCADE,
  name text, position text, role text, contact_type text, phone text, email text
);
CREATE INDEX prospect_contacts_phone_idx ON prospect_contacts (contact_type, phone);
CREATE TABLE prospect_revisions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  entity_id uuid NOT NULL REFERENCES prospect_entities(id) ON DELETE CASCADE,
  revised_by text, revised_at timestamptz NOT NULL DEFAULT now(),
  changed_fields jsonb NOT NULL DEFAULT '[]',
  snapshot_before jsonb
);
`)

	return err
}
