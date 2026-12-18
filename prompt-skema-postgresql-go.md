# Prompt: Skema PostgreSQL MabelHub dengan Go

Salin seluruh isi dokumen ini ke asisten AI / tim di project tujuan.

---

## Peran dan tugas

Anda adalah backend engineer Go. Buat lapisan database PostgreSQL untuk aplikasi operasional internal **MabelHub** (penjualan B2G/B2B, e-procurement, SPH, kontrak, procurement, CRM, katalog). Sumber aslinya MongoDB; skema di bawah sudah dinormalisasi ke relasional.

## Teknologi

- Go 1.23+, PostgreSQL 16+
- Driver `github.com/jackc/pgx/v5` dengan `pgxpool`
- Query type-safe dengan `sqlc`, migrasi dengan `golang-migrate`
- Router HTTP bebas (default `net/http`)

## Hasil yang diharapkan

1. `migrations/NNNN_<nama>.up.sql` dan `.down.sql`, dipecah per modul sesuai urutan di bawah.
2. `sqlc.yaml` dan `internal/db/queries/<modul>.sql`: get, list (pagination + filter), create, update, delete sesuai aturan modul.
3. `internal/db` (hasil sqlc), `internal/<modul>` (model, repository, service), koneksi pool dari env `DATABASE_URL`.
4. Test integrasi untuk aturan bisnis di bagian "Aturan bisnis".
5. `cmd/migrate-mongo`: importer dari ekspor MongoDB (JSON lines) memakai peta di bagian "Peta migrasi". Harus aman dijalankan ulang (upsert berdasarkan `legacy_id`).

Jangan menambah tabel atau field di luar dokumen ini tanpa bertanya.

## Konvensi

- Primary key `uuid` (`gen_random_uuid()`). Tabel hasil migrasi punya `legacy_id text unique` berisi `_id` MongoDB.
- Nama tabel dan kolom `snake_case` bahasa Inggris; istilah domain (SPH, KLPD, Ring, satuan kerja, TKDN) dipertahankan.
- Waktu `timestamptz`, tanggal saja `date`, uang `numeric(18,2)` (rupiah). Di Go jangan pakai `float64` untuk uang (gunakan `pgtype.Numeric` atau `shopspring/decimal`).
- Status memakai `text` + `CHECK`, bukan tipe enum PostgreSQL, supaya mudah ditambah.
- Kolom `created_by_name`, `actor_name` menyimpan salinan nama saat kejadian (riwayat tidak berubah bila user diubah).
- Pesan error untuk pengguna berbahasa Indonesia.

## Skema

### 0001 — User, tim, sistem

```sql
CREATE TABLE users (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  full_name text NOT NULL,
  email text NOT NULL,
  username text NOT NULL,
  password_hash text NOT NULL,
  role text NOT NULL CHECK (role IN ('SUPERADMIN','ADMIN','LEADER_PROJECT','LEADER_SALES',
    'LEADER_SPECIALIST','SALES','TELEMARKETING','ADMIN_SALES','ADMIN_SPECIALIST',
    'ADMIN_PROCUREMENT','ADMIN_PURCHASING','PURCHASING')),
  is_active boolean NOT NULL DEFAULT true,
  sales_code text,
  last_login_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_email_key ON users (lower(email));
CREATE UNIQUE INDEX users_username_key ON users (lower(username));
CREATE INDEX users_role_idx ON users (role);

CREATE TABLE teams (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  name text NOT NULL UNIQUE,
  leader_id uuid NOT NULL UNIQUE REFERENCES users(id),
  specialist_leader_id uuid UNIQUE REFERENCES users(id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE team_members (
  team_id uuid NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  PRIMARY KEY (team_id, user_id)
);
CREATE INDEX team_members_user_idx ON team_members (user_id);

-- Kategori spesialis: bawaan + tambahan
CREATE TABLE specialist_categories (
  key text PRIMARY KEY,
  created_at timestamptz NOT NULL DEFAULT now()
);
INSERT INTO specialist_categories (key) VALUES
  ('MEUBELAIR'),('ELEKTRONIK_HOME_USE'),('ELEKTRONIK_OFFICE'),
  ('ELEKTRONIK_INSTALASI'),('MAIN_PRODUCT_DAN_LAINNYA');

CREATE TABLE user_specialist_categories (
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  category_key text NOT NULL REFERENCES specialist_categories(key),
  is_primary boolean NOT NULL DEFAULT false,
  PRIMARY KEY (user_id, category_key)
);
CREATE UNIQUE INDEX user_one_primary_category ON user_specialist_categories (user_id) WHERE is_primary;

CREATE TABLE sub_category_mappings (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  sub_category_key text NOT NULL UNIQUE,
  sub_category text NOT NULL,
  category_key text NOT NULL REFERENCES specialist_categories(key),
  main_pic_id uuid REFERENCES users(id),
  is_active boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE sub_category_backup_pics (
  mapping_id uuid NOT NULL REFERENCES sub_category_mappings(id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  PRIMARY KEY (mapping_id, user_id)
);

CREATE TABLE app_settings (
  key text PRIMARY KEY,
  enabled boolean NOT NULL DEFAULT false,
  updated_at timestamptz NOT NULL DEFAULT now(),
  updated_by text
);
-- Daftar pilihan dropdown (segmen, ring, klpd, perusahaan, sub_kategori, dst.)
CREATE TABLE parameters (
  set_name text NOT NULL DEFAULT 'default',   -- 'default' | 'baru'
  kind text NOT NULL,
  value text NOT NULL,
  position int NOT NULL DEFAULT 0,
  PRIMARY KEY (set_name, kind, value)
);
CREATE TABLE counters (
  name text PRIMARY KEY,   -- 'eproc_request' | 'sls_request' | 'sph_quotation' | 'procurement'
  seq bigint NOT NULL DEFAULT 0
);
CREATE TABLE notifications (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  type text,
  portal text,                -- 'qms' atau NULL (portal lama)
  kind text CHECK (kind IN ('request','proposal')),
  request_id text,            -- nomor request, bukan FK
  title text NOT NULL,
  message text NOT NULL,
  link text,
  is_read boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX notifications_user_idx ON notifications (user_id, is_read, created_at DESC);

CREATE TABLE impersonation_logs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  admin_id uuid REFERENCES users(id),
  admin_username text NOT NULL,
  target_id uuid REFERENCES users(id),
  target_username text NOT NULL,
  target_role text NOT NULL,
  started_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE signatures (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  company text NOT NULL,
  photo_key text NOT NULL,
  content_type text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  updated_by text,
  UNIQUE (user_id, company)
);
```

### 0002 — E-procurement, Usulan Sales, SPH

```sql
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
```

### 0003 — Admin Procurement

```sql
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
```

### 0004 — Kontrak dan dokumentasi

```sql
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
```

### 0005 — Supplier, katalog, dokumen produk

```sql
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
```

`docCount` di kategori tidak disimpan; hitung dengan `COUNT`.

### 0006 — Direktori instansi, kontak, wilayah

```sql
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
```

### 0007 — Kunjungan sales dan laporan

```sql
CREATE TABLE visits (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  user_id uuid REFERENCES users(id), sales_name text,
  visit_date date, city text, klpd text, institution text, work_unit text, entity_name text,
  company_id uuid REFERENCES companies(id),
  pic_name text, pic_phone text, pic_position text, pic_role text,
  image_url text, visit_status text, market_status text, ring_status text,
  description text, follow_up text, activity_status text, visit_number_in_month int,
  reschedule_date date, reschedule_note text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz, updated_by uuid REFERENCES users(id), updated_by_name text
);
CREATE INDEX visits_sales_idx ON visits (user_id, visit_date DESC);
CREATE INDEX visits_work_unit_idx ON visits (work_unit);
CREATE TABLE visit_pic_changes (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  visit_id uuid NOT NULL REFERENCES visits(id) ON DELETE CASCADE,
  changed_at timestamptz NOT NULL,
  changed_by uuid REFERENCES users(id), changed_by_name text, changed_by_role text,
  previous_pic jsonb, new_pic jsonb, changes jsonb NOT NULL DEFAULT '[]'
);
CREATE TABLE missing_phone_alerts (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  user_id uuid NOT NULL REFERENCES users(id),
  work_unit text NOT NULL, sales_name text,
  consecutive_count int NOT NULL,
  severity text NOT NULL CHECK (severity IN ('warning','danger','critical')),
  status text NOT NULL,                  -- active | acknowledged | ...
  last_visit_id uuid REFERENCES visits(id) ON DELETE SET NULL,
  first_triggered_at timestamptz NOT NULL,
  acknowledged_by uuid REFERENCES users(id), dismiss_reason text,
  resolved_at timestamptz, resolved_by text
);
CREATE UNIQUE INDEX missing_phone_open_key ON missing_phone_alerts (user_id, work_unit, status)
  WHERE status IN ('active','acknowledged');
CREATE TABLE visit_plans (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  plan_date date, ring_status text,
  company_id uuid REFERENCES companies(id),
  snapshot jsonb NOT NULL DEFAULT '{}',
  created_by uuid REFERENCES users(id),
  status text NOT NULL DEFAULT 'SUBMITTED',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sales_reports (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  legacy_id text UNIQUE,
  kind text NOT NULL CHECK (kind IN ('PLAN','REALIZATION')),
  submit_code text NOT NULL,
  leader_name text, period text, period_of text, month text, year text,
  total_active_sales text, visit_target text, demo_target text,
  sph_target text, sph_deal_target text, revenue_target text, note text,
  created_by uuid REFERENCES users(id), created_by_name text,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE sales_report_members (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  report_id uuid NOT NULL REFERENCES sales_reports(id) ON DELETE CASCADE,
  sales_name text NOT NULL,
  visit text, demo text, sph text, closing text, revenue text, note text
);
CREATE TABLE sales_report_visits (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  report_id uuid NOT NULL REFERENCES sales_reports(id) ON DELETE CASCADE,
  sales_name text, segmentation text, visit_type text, company_name text, status text, note text
);
```

### 0008 — Telemarketing dan digital marketing

```sql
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
```

## Aturan bisnis

Terapkan di lapisan service, dalam transaksi bila menyentuh lebih dari satu tabel.

1. **Nomor urut** diambil atomik, tidak boleh dengan `SELECT MAX`:
   `INSERT INTO counters(name, seq) VALUES ($1, 1) ON CONFLICT (name) DO UPDATE SET seq = counters.seq + 1 RETURNING seq;`
2. **SPH**: satu nomor per `(request_id, company)`. Permintaan ulang atau bersamaan mengembalikan nomor yang sudah ada.
3. **SPH released** berarti `leader_approved_at` terisi. Ini rilis SPH, bukan kontrak.
4. **Status e-procurement** (transisi sah): Masuk → Drafting, Cancel. Drafting → Drafting, Hold, Done, Cancel. Hold → Drafting, Done, Cancel. Done dan Cancel final. Status kosong dianggap Masuk; 'Proses' diperlakukan seperti Drafting. Pelanggaran → 409.
5. **Usulan Sales** (`source = 'SALES_PROPOSAL'`) tidak tampil di antrean Admin.
6. **Barang procurement dari SPH**: SPH Admin memakai `eproc_items` milik penyedia itu; SPH `sales:<perusahaan>` memakai `sales_proposal_items` tanpa `option_type = 'alternatif'`. Hanya barang berharga, maksimal 200. Tidak boleh diambil ulang bila proyek sudah punya barang (409).
7. **Procurement**: harga beli referensi harus > 0; mengubah nilai yang sudah ada wajib beralasan dan dicatat di `procurement_history`. Proyek BATAL terkunci; kontrak boleh diisi sebelum DEAL.
8. **Hak keputusan**: Procurement (`SUPERADMIN`, `ADMIN_PROCUREMENT`) mengajukan; harga khusus dan PR diputuskan `SUPERADMIN` / `LEADER_SPECIALIST`.
9. **Optimistic locking** procurement: `UPDATE ... SET version = version + 1 WHERE id = $1 AND version = $2`; 0 baris → 409.
10. **Masa berlaku kontrak** dihitung, tidak disimpan (zona `Asia/Jakarta`): tanggal berakhir lewat = Kedaluwarsa; hari ini s.d. 7 hari ke depan = Segera Berakhir; selain itu (termasuk tanpa tanggal) = Aktif.
11. **Dokumentasi proyek**: satu versi aktif per nomor kontrak. Kiriman baru mengarsipkan yang lama dan menaikkan `version` dalam satu transaksi.
12. **Hapus supplier** adalah soft delete (`deleted_at`); setiap perubahan menambah `supplier_history`.
13. **PIC kategori**: PIC utama harus tepat pada kategorinya; PIC backup boleh lintas keluarga `ELEKTRONIK_*`.

## Peta migrasi MongoDB → PostgreSQL

| Koleksi MongoDB | Tabel tujuan |
|---|---|
| users | users, user_specialist_categories (`specialistCategories`) |
| admin_specialist_mappings | user_specialist_categories (`spesialisasiUtama` = is_primary, `otherSpesialisasi`) |
| teams | teams, team_members (`memberIds`) |
| specialist_categories, category_mappings | specialist_categories, sub_category_mappings (`group` = category_key), sub_category_backup_pics |
| app_settings, counters | app_settings, counters |
| Parameters, ParametersBaru | parameters (tiap field array = satu `kind`) |
| notifications, impersonation_logs, ttd_signatures | notifications, impersonation_logs, signatures |
| eproc_requests | eproc_requests, eproc_items, eproc_claims, eproc_brand_photos, eproc_history (`history`, `tindakLanjutHistory`) |
| eproc_requests.usulanSales | sales_proposals, sales_proposal_items, sales_proposal_photos (`foto` = main, `lampiran` = attachment) |
| eproc_history, eproc_quotations | eproc_history, quotations (`persetujuanLeader` = leader_approved_*) |
| procurements | procurements, procurement_items, procurement_offers, price_requests, purchase_requisitions, purchase_requisition_items, procurement_history |
| contracts | contracts, contract_requests, contract_payments, contract_payment_audit, contract_history |
| dokumentasi_project | project_documentations, project_documentation_items |
| supplier, supplier_history | suppliers, supplier_history |
| katalog_produk | catalog_products, catalog_product_photos (`fotoKeys`); field tak dikenal → `extra_specs` |
| product_categories, product_documents | product_categories (`id` = code), product_documents |
| province, location | provinces, cities |
| KLPD, companies, company_requests, company_history | klpd_units, companies, company_requests, company_history |
| database_b2b, database_b2g, input_database (+ `_history`) | prospect_entities, prospect_contacts, prospect_revisions |
| VisitActivity, PicChangeHistory | visits, visit_pic_changes (gabungkan dengan `pic_change_history`, buang duplikat) |
| MissingPhoneAlert, plans | missing_phone_alerts, visit_plans |
| sales-report-system, sales-report-realizations | sales_reports (PLAN / REALIZATION), sales_report_members, sales_report_visits |
| tracking_broadcast, tracking_call, validasi_sales | outreach_trackings, sales_validations |
| telemarketing_database, digital_marketing_reports, digital_marketing_performance | telemarketing_contacts, digital_reports, digital_performance |

Tidak dimigrasikan: `database_b2g_dummy` (data contoh) dan `sessions`.

## Catatan kualitas data sumber

Importer harus menangani ini dan menulis laporan baris bermasalah, bukan berhenti atau membuang diam-diam.

- Nomor telepon tersimpan sebagai string atau angka; simpan sebagai teks dan kembalikan angka 0 di depan untuk nomor Indonesia bila jelas hilang.
- Tanggal campuran antara string dan date; string kosong → NULL.
- Angka kadang berupa string (harga, pagu, target laporan).
- Nama field tidak konsisten: `updatedAt`/`updated_at`, `salesInteral`/`salesInternal`.
- Referensi user berupa string id atau ObjectId; yang tidak ditemukan → NULL, nama salinannya tetap disimpan.
- `code_input` diasumsikan menandai satu entitas dengan banyak kontak; bila data header berbeda antar baris berkode sama, catat di laporan.
- Data lama bisa melanggar `CHECK` atau `UNIQUE` (mis. status, nomor kontrak). Laporkan sebelum melonggarkan constraint.

## Cara kerja

Kerjakan per modul sesuai urutan migrasi 0001–0008. Setelah tiap modul: jalankan migrasi up/down pada PostgreSQL kosong, `sqlc generate`, `go vet ./...`, `go test ./...`, lalu laporkan hasilnya sebelum lanjut.
