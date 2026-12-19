package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createMarketingTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
CREATE TABLE outreach_trackings (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  channel text NOT NULL CHECK (channel IN ('BROADCAST','CALL')),
  source_ref text, code text,
  company_name text, entity_type text, type text, business_field text,
  segment text, segmentation text, province text, city text, address text,
  product text, listed_brand text, brand_owner text, product_link text, store_link text,
  pic text, position text, phone text, email text,
  data_month text, source_date text, data_source text, other_source text,
  entered_by text, sent_to_sales text, sent_at timestamptz,
  status text,                           -- status_wa / status_call
  update_detail text,
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz
);
CREATE INDEX outreach_status_idx ON outreach_trackings (channel, status);
CREATE INDEX outreach_sales_idx ON outreach_trackings (sent_to_sales);
CREATE INDEX outreach_code_idx ON outreach_trackings (code, created_at DESC);
CREATE INDEX outreach_source_idx ON outreach_trackings (source_ref, created_at DESC);

CREATE TABLE sales_validations (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  source_ref text,
  company_name text, address text, province text, city text,
  pic text, position text, phone text, contact_type text,
  product text, relevant_product text, provider_type text, internal_sales text,
  status text, wa_status text, validation text, validation_detail text, note text,
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz
);
CREATE TABLE telemarketing_contacts (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  company text, product text, province text, city text, address text,
  pic_name text, pic_phone text, pic_position text,
  data_source text, wa_status text, to_sales text,
  submitter_id uuid REFERENCES users(id), submitter_name text,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE digital_reports (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  report_date date NOT NULL, platform text, account text, kind text, format text,
  content_title text, link text, pic text,
  report_status text NOT NULL DEFAULT 'Sudah Report',
  submitter_id uuid REFERENCES users(id), submitter_name text,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE digital_performance (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  period text, start_date date, end_date date, platform text, account text,
  followers int NOT NULL DEFAULT 0, dm_product int NOT NULL DEFAULT 0, dm_price int NOT NULL DEFAULT 0,
  views int NOT NULL DEFAULT 0, likes int NOT NULL DEFAULT 0, comments int NOT NULL DEFAULT 0,
  shares int NOT NULL DEFAULT 0, reach int NOT NULL DEFAULT 0,
  submitter_id uuid REFERENCES users(id), submitter_name text,
  created_at timestamptz NOT NULL DEFAULT now()
);
`)

	return err
}
