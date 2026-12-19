package models

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"time"
	"uuid"
)

// Structs without an ID field have a different key; read and write them with db.Table.

type VisitPICChange struct {
	model.Model

	ID            uuid.UUID     `json:"id" db:"id"`
	LegacyID      *string       `json:"-" db:"legacy_id"`
	VisitID       uuid.UUID     `json:"visit_id" db:"visit_id"`
	ChangedAt     time.Time     `json:"changed_at" db:"changed_at"`
	ChangedBy     *uuid.UUID    `json:"changed_by" db:"changed_by"`
	ChangedByName *string       `json:"changed_by_name" db:"changed_by_name"`
	ChangedByRole *string       `json:"changed_by_role" db:"changed_by_role"`
	PreviousPIC   *db.JSON[any] `json:"previous_pic" db:"previous_pic"`
	NewPIC        *db.JSON[any] `json:"new_pic" db:"new_pic"`
	Changes       db.JSON[any]  `json:"changes" db:"changes,default"`
}

func (VisitPICChange) TableName() string { return "visit_pic_changes" }

type MissingPhoneAlert struct {
	model.Model

	ID               uuid.UUID  `json:"id" db:"id"`
	LegacyID         *string    `json:"-" db:"legacy_id"`
	UserID           uuid.UUID  `json:"user_id" db:"user_id"`
	WorkUnit         string     `json:"work_unit" db:"work_unit"`
	SalesName        *string    `json:"sales_name" db:"sales_name"`
	ConsecutiveCount int32      `json:"consecutive_count" db:"consecutive_count"`
	Severity         string     `json:"severity" db:"severity"`
	Status           string     `json:"status" db:"status"`
	LastVisitID      *uuid.UUID `json:"last_visit_id" db:"last_visit_id"`
	FirstTriggeredAt time.Time  `json:"first_triggered_at" db:"first_triggered_at"`
	AcknowledgedBy   *uuid.UUID `json:"acknowledged_by" db:"acknowledged_by"`
	DismissReason    *string    `json:"dismiss_reason" db:"dismiss_reason"`
	ResolvedAt       *time.Time `json:"resolved_at" db:"resolved_at"`
	ResolvedBy       *string    `json:"resolved_by" db:"resolved_by"`
}

func (MissingPhoneAlert) TableName() string { return "missing_phone_alerts" }

type VisitPlan struct {
	model.Model

	ID         uuid.UUID    `json:"id" db:"id"`
	LegacyID   *string      `json:"-" db:"legacy_id"`
	PlanDate   *date.Date   `json:"plan_date" db:"plan_date"`
	RingStatus *string      `json:"ring_status" db:"ring_status"`
	CompanyID  *uuid.UUID   `json:"company_id" db:"company_id"`
	Snapshot   db.JSON[any] `json:"snapshot" db:"snapshot,default"`
	CreatedBy  *uuid.UUID   `json:"created_by" db:"created_by"`
	Status     string       `json:"status" db:"status,default"`
	CreatedAt  time.Time    `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time    `json:"updated_at" db:"updated_at"`
}

func (VisitPlan) TableName() string { return "visit_plans" }

type SalesReport struct {
	model.Model

	ID               uuid.UUID  `json:"id" db:"id"`
	LegacyID         *string    `json:"-" db:"legacy_id"`
	Kind             string     `json:"kind" db:"kind"`
	SubmitCode       string     `json:"submit_code" db:"submit_code"`
	LeaderName       *string    `json:"leader_name" db:"leader_name"`
	Period           *string    `json:"period" db:"period"`
	PeriodOf         *string    `json:"period_of" db:"period_of"`
	Month            *string    `json:"month" db:"month"`
	Year             *string    `json:"year" db:"year"`
	TotalActiveSales *string    `json:"total_active_sales" db:"total_active_sales"`
	VisitTarget      *string    `json:"visit_target" db:"visit_target"`
	DemoTarget       *string    `json:"demo_target" db:"demo_target"`
	SPHTarget        *string    `json:"sph_target" db:"sph_target"`
	SPHDealTarget    *string    `json:"sph_deal_target" db:"sph_deal_target"`
	RevenueTarget    *string    `json:"revenue_target" db:"revenue_target"`
	Note             *string    `json:"note" db:"note"`
	CreatedBy        *uuid.UUID `json:"created_by" db:"created_by"`
	CreatedByName    *string    `json:"created_by_name" db:"created_by_name"`
	CreatedAt        time.Time  `json:"created_at" db:"created_at"`
}

func (SalesReport) TableName() string { return "sales_reports" }

type SalesReportMember struct {
	model.Model

	ID        uuid.UUID `json:"id" db:"id"`
	ReportID  uuid.UUID `json:"report_id" db:"report_id"`
	SalesName string    `json:"sales_name" db:"sales_name"`
	Visit     *string   `json:"visit" db:"visit"`
	Demo      *string   `json:"demo" db:"demo"`
	SPH       *string   `json:"sph" db:"sph"`
	Closing   *string   `json:"closing" db:"closing"`
	Revenue   *string   `json:"revenue" db:"revenue"`
	Note      *string   `json:"note" db:"note"`
}

func (SalesReportMember) TableName() string { return "sales_report_members" }

type SalesReportVisit struct {
	model.Model

	ID           uuid.UUID `json:"id" db:"id"`
	ReportID     uuid.UUID `json:"report_id" db:"report_id"`
	SalesName    *string   `json:"sales_name" db:"sales_name"`
	Segmentation *string   `json:"segmentation" db:"segmentation"`
	VisitType    *string   `json:"visit_type" db:"visit_type"`
	CompanyName  *string   `json:"company_name" db:"company_name"`
	Status       *string   `json:"status" db:"status"`
	Note         *string   `json:"note" db:"note"`
}

func (SalesReportVisit) TableName() string { return "sales_report_visits" }
