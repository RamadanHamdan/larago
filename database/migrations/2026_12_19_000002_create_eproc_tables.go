package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createEprocTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
CREATE TABLE eproc_requests (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  request_number text NOT NULL UNIQUE,
  source text,                          -- 'SALES_PROPOSAL' = tidak masuk antrean Admin
  requestor text, requester_name text, location text, segment text, klpd text,
  ring_status text, flag text, company text,
  deadline date, submitted_on text, note text, admin_note text,
  status text,                          -- Masuk|Drafting|Done|Cancel|Hold (data lama: 'Proses')
  final_status text, sales_request_status text, follow_up text,
  created_by uuid REFERENCES users(id),
  assigned_to uuid REFERENCES users(id),
  taken_by uuid REFERENCES users(id),
  taken_at timestamptz, drafting_started_at timestamptz, resolved_at timestamptz,
  contract_value numeric(18,2), payment_value numeric(18,2),
  contract_date date, payment_date date,
  sph_terms text[] NOT NULL DEFAULT '{}',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX eproc_requests_created_idx ON eproc_requests (created_at DESC);
CREATE INDEX eproc_requests_creator_idx ON eproc_requests (created_by, created_at DESC);
CREATE INDEX eproc_requests_assignee_idx ON eproc_requests (assigned_to, created_at DESC);
CREATE INDEX eproc_requests_taker_idx ON eproc_requests (taken_by, taken_at DESC);

CREATE TABLE eproc_items (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  request_id uuid NOT NULL REFERENCES eproc_requests(id) ON DELETE CASCADE,
  item_key text NOT NULL,               -- items[].id
  position int NOT NULL,
  category text, sub_category text, brand text,
  qty numeric(14,2) NOT NULL DEFAULT 0,
  specification text,
  ceiling_price numeric(18,2), listed_price numeric(18,2),
  inaproc_link text, ecommerce_link text,
  admin_company text, admin_vendor text, admin_status_listed text,
  admin_status text CHECK (admin_status IN ('Todo','Progress','Hold','Cancel','Partial','Done')),
  submitted_realization numeric(18,2), offer_price numeric(18,2),
  processed_on date, done_on date, admin_note text,
  UNIQUE (request_id, item_key)
);
CREATE TABLE eproc_claims (
  request_id uuid NOT NULL REFERENCES eproc_requests(id) ON DELETE CASCADE,
  category_key text NOT NULL REFERENCES specialist_categories(key),
  user_id uuid NOT NULL REFERENCES users(id),
  user_name text NOT NULL,
  status text,
  taken_at timestamptz NOT NULL,
  drafting_started_at timestamptz,
  PRIMARY KEY (request_id, category_key)
);
CREATE TABLE eproc_brand_photos (
  request_id uuid NOT NULL REFERENCES eproc_requests(id) ON DELETE CASCADE,
  brand text NOT NULL,
  photo_key text NOT NULL,
  thumb_key text,
  PRIMARY KEY (request_id, brand)
);
CREATE TABLE eproc_history (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  request_id uuid NOT NULL REFERENCES eproc_requests(id) ON DELETE CASCADE,
  action text NOT NULL,
  actor_name text,
  details text[] NOT NULL DEFAULT '{}',
  follow_up text, sales_request_status text, note text,
  at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX eproc_history_request_idx ON eproc_history (request_id, at DESC);

CREATE TABLE sales_proposals (
  request_id uuid PRIMARY KEY REFERENCES eproc_requests(id) ON DELETE CASCADE,
  letter_number text, letter_date date,
  company text NOT NULL, segment text, requester_name text, location text,
  price_mode text,
  show_tkdn boolean NOT NULL DEFAULT false,
  show_link boolean NOT NULL DEFAULT false,
  show_listed_price boolean NOT NULL DEFAULT false,
  show_total boolean NOT NULL DEFAULT true,
  image_location text, attachment_columns int,
  terms text[] NOT NULL DEFAULT '{}',
  sales_id uuid REFERENCES users(id), sales_name text,
  revision int NOT NULL DEFAULT 0,
  created_by uuid REFERENCES users(id), created_by_name text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE sales_proposal_items (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  request_id uuid NOT NULL REFERENCES sales_proposals(request_id) ON DELETE CASCADE,
  item_key text NOT NULL,
  position int NOT NULL,
  product_ref text,                     -- id produk katalog bila bukan manual
  is_manual boolean NOT NULL DEFAULT false,
  name text NOT NULL, specification text, tkdn text, link text,
  qty numeric(14,2) NOT NULL, uom text,
  stock_status text CHECK (stock_status IN ('Ready','Limited','Indent','Unavailable')),
  indent_days text,
  option_type text,                     -- 'utama' | 'alternatif'
  listed_price numeric(18,2), price numeric(18,2),
  UNIQUE (request_id, item_key)
);
CREATE TABLE sales_proposal_photos (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  item_id uuid NOT NULL REFERENCES sales_proposal_items(id) ON DELETE CASCADE,
  kind text NOT NULL CHECK (kind IN ('main','attachment')),
  url text, caption text, photo_key text, thumb_key text,
  position int NOT NULL DEFAULT 0
);

-- Nomor SPH terbit
CREATE TABLE quotations (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  request_id uuid NOT NULL REFERENCES eproc_requests(id),
  company text NOT NULL,                -- SPH Sales: 'sales:<perusahaan>'
  seq bigint NOT NULL,
  number text NOT NULL UNIQUE,
  issued_at timestamptz NOT NULL DEFAULT now(),
  issued_by uuid REFERENCES users(id),
  leader_approved_by uuid REFERENCES users(id),
  leader_approved_name text,
  leader_approved_at timestamptz,
  UNIQUE (request_id, company)
);
`)

	return err
}
