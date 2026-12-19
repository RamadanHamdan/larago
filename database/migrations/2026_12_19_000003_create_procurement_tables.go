package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createProcurementTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
CREATE TABLE procurements (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  code text NOT NULL UNIQUE,
  title text NOT NULL,
  institution text,
  sph_number text UNIQUE REFERENCES quotations(number),
  status text NOT NULL DEFAULT 'BELUM' CHECK (status IN ('BELUM','NEGOSIASI','DEAL','BATAL')),
  other_cost numeric(18,2) NOT NULL DEFAULT 0,
  contract_number text, contract_date date,
  version int NOT NULL DEFAULT 1,       -- optimistic locking
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  updated_by text
);
CREATE TABLE procurement_items (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  procurement_id uuid NOT NULL REFERENCES procurements(id) ON DELETE CASCADE,
  item_key text NOT NULL,
  position int NOT NULL,
  name text NOT NULL, specification text,
  qty numeric(14,2) NOT NULL, unit text,
  sell_price numeric(18,2),             -- harga di SPH, tidak berubah
  reference_buy_price numeric(18,2),
  supplier_deal_price numeric(18,2),
  contract_price numeric(18,2),
  awarded_supplier_ref text,
  review_status text CHECK (review_status IN ('VALID','PERLU_PERBAIKAN')),
  review_comment text, reviewed_by text, reviewed_at timestamptz,
  UNIQUE (procurement_id, item_key)
);
CREATE TABLE procurement_offers (
  item_id uuid NOT NULL REFERENCES procurement_items(id) ON DELETE CASCADE,
  supplier_ref text NOT NULL,
  supplier_name text NOT NULL,
  buy_price numeric(18,2) NOT NULL,
  note text,
  PRIMARY KEY (item_id, supplier_ref)
);
CREATE TABLE price_requests (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  procurement_id uuid NOT NULL REFERENCES procurements(id) ON DELETE CASCADE,
  request_key text NOT NULL,
  item_id uuid NOT NULL REFERENCES procurement_items(id) ON DELETE CASCADE,
  requested_price numeric(18,2) NOT NULL,
  reason text,
  target text CHECK (target IN ('SUPPLIER')),   -- NULL = data lama, tidak bisa disetujui
  status text NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING','APPROVED','REJECTED','CANCELLED')),
  created_at timestamptz NOT NULL DEFAULT now(), created_by text,
  decided_at timestamptz, decided_by text, decision_note text,
  UNIQUE (procurement_id, request_key)
);
CREATE TABLE purchase_requisitions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  procurement_id uuid NOT NULL REFERENCES procurements(id) ON DELETE CASCADE,
  pr_number text NOT NULL,
  status text NOT NULL DEFAULT 'DRAFT'
    CHECK (status IN ('DRAFT','MENUNGGU_PERSETUJUAN','DISETUJUI','DITOLAK','DIBATALKAN')),
  reason text, needed_on date, ship_to text,
  created_at timestamptz NOT NULL DEFAULT now(), created_by text,
  submitted_at timestamptz,
  decided_at timestamptz, decided_by text, decision_note text,
  UNIQUE (procurement_id, pr_number)
);
CREATE TABLE purchase_requisition_items (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  requisition_id uuid NOT NULL REFERENCES purchase_requisitions(id) ON DELETE CASCADE,
  item_key text NOT NULL, name text NOT NULL,
  qty numeric(14,2) NOT NULL, unit text,
  supplier_name text, estimated_cost numeric(18,2)
);
CREATE TABLE procurement_history (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  procurement_id uuid NOT NULL REFERENCES procurements(id) ON DELETE CASCADE,
  at timestamptz NOT NULL DEFAULT now(),
  actor_name text, item_name text,
  kind text NOT NULL CHECK (kind IN ('HARGA_BELI','HARGA_JUAL','TAKE_DOWN','TAYANG','STATUS',
    'BIAYA_LAIN','DEAL_PRICE','COSTING','VALIDASI','HARGA_KHUSUS','KONTRAK','HARGA_KONTRAK',
    'PR','PILIH_SUPPLIER')),
  old_value text, new_value text, note text
);
`)

	return err
}
