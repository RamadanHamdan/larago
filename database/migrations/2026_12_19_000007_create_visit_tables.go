package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createVisitTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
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
`)

	return err
}
