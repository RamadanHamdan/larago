package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createTeamAndSystemTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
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
`)

	return err
}
