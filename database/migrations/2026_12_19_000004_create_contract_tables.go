package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createContractTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
CREATE TABLE contracts (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  contract_number text NOT NULL UNIQUE,
  company text, folder_name text, institution text, procurement_name text,
  contract_date date, handover_date date, end_date date,
  value numeric(18,2),
  physical_doc text, scan_doc text,
  marketing text, pic text, flag text, sales_doc text,
  billing_amount numeric(18,2), billing_start date, billing_end date,
  link text, description text, note text, status text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX contracts_company_idx ON contracts (company);
CREATE INDEX contracts_end_idx ON contracts (end_date);
CREATE INDEX contracts_date_idx ON contracts (contract_date);
CREATE INDEX contracts_marketing_idx ON contracts (marketing);
CREATE INDEX contracts_pic_idx ON contracts (pic);
CREATE INDEX contracts_flag_idx ON contracts (flag);
CREATE INDEX contracts_created_idx ON contracts (created_at DESC, contract_number);

CREATE TABLE contract_requests (
  contract_id uuid NOT NULL REFERENCES contracts(id) ON DELETE CASCADE,
  request_number text NOT NULL,
  PRIMARY KEY (contract_id, request_number)
);
CREATE TABLE contract_payments (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  contract_id uuid NOT NULL REFERENCES contracts(id) ON DELETE CASCADE,
  payment_key text NOT NULL,
  paid_on date NOT NULL,
  amount numeric(18,2) NOT NULL,
  description text,
  created_at timestamptz NOT NULL DEFAULT now(), created_by text,
  UNIQUE (contract_id, payment_key)
);
CREATE TABLE contract_payment_audit (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  contract_id uuid NOT NULL REFERENCES contracts(id) ON DELETE CASCADE,
  action text NOT NULL, payment_key text NOT NULL,
  at timestamptz NOT NULL DEFAULT now(),
  actor_name text, actor_role text, reason text,
  old_data jsonb, new_data jsonb
);
CREATE TABLE contract_history (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  contract_id uuid NOT NULL REFERENCES contracts(id) ON DELETE CASCADE,
  at timestamptz NOT NULL DEFAULT now(),
  actor_name text, actor_role text, action text NOT NULL,
  changes jsonb NOT NULL DEFAULT '[]'    -- [{field,label,oldValue,newValue}]
);

CREATE TABLE project_documentations (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  contract_number text NOT NULL,         -- tanpa FK: verifikasi boleh gagal cocok
  version int NOT NULL DEFAULT 1,
  sales_name text NOT NULL, report_date date NOT NULL,
  city text, flag text, contract_date date, entity_project text,
  procurement_value numeric(18,2), admin_pic text,
  sph_request_numbers text[] NOT NULL DEFAULT '{}',
  verification_status text NOT NULL DEFAULT 'PERLU_DIPERIKSA',
  auto_check_passed boolean NOT NULL DEFAULT false,
  verification_issues jsonb NOT NULL DEFAULT '[]',
  checked_at timestamptz,
  archived boolean NOT NULL DEFAULT false, archived_at timestamptz, archived_by text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX one_active_documentation ON project_documentations (contract_number) WHERE NOT archived;
CREATE INDEX documentation_archive_idx ON project_documentations (archived, archived_at);
CREATE TABLE project_documentation_items (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  documentation_id uuid NOT NULL REFERENCES project_documentations(id) ON DELETE CASCADE,
  product_unit text, brand text, model text,
  unit_count numeric(14,2) NOT NULL DEFAULT 0,
  condition text, issue text,
  handover_photo_url text, item_photo_url text, item_video_url text
);
`)

	return err
}
