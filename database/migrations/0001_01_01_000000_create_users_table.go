package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createUsersTable(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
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
`)

	return err
}
