package models

import (
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/model"
)

type Visit struct {
	model.Model

	ID                 uuid.UUID  `json:"id" db:"id"`
	LegacyID           *string    `json:"-" db:"legacy_id"`
	UserID             *uuid.UUID `json:"user_id" db:"user_id"`
	SalesName          *string    `json:"sales_name" db:"sales_name"`
	VisitDate          *date.Date `json:"visit_date" db:"visit_date"`
	City               *string    `json:"city" db:"city"`
	KLPD               *string    `json:"klpd" db:"klpd"`
	Institution        *string    `json:"institution" db:"institution"`
	WorkUnit           *string    `json:"work_unit" db:"work_unit"`
	EntityName         *string    `json:"entity_name" db:"entity_name"`
	CompanyID          *uuid.UUID `json:"company_id" db:"company_id"`
	PICName            *string    `json:"pic_name" db:"pic_name"`
	PICPhone           *string    `json:"pic_phone" db:"pic_phone"`
	PICPosition        *string    `json:"pic_position" db:"pic_position"`
	PICRole            *string    `json:"pic_role" db:"pic_role"`
	ImageURL           *string    `json:"image_url" db:"image_url"`
	VisitStatus        *string    `json:"visit_status" db:"visit_status"`
	MarketStatus       *string    `json:"market_status" db:"market_status"`
	RingStatus         *string    `json:"ring_status" db:"ring_status"`
	Description        *string    `json:"description" db:"description"`
	FollowUp           *string    `json:"follow_up" db:"follow_up"`
	ActivityStatus     *string    `json:"activity_status" db:"activity_status"`
	VisitNumberInMonth *int32     `json:"visit_number_in_month" db:"visit_number_in_month"`
	RescheduleDate     *date.Date `json:"reschedule_date" db:"reschedule_date"`
	RescheduleNote     *string    `json:"reschedule_note" db:"reschedule_note"`
	CreatedAt          time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt          *time.Time `json:"updated_at" db:"updated_at"`
	UpdatedBy          *uuid.UUID `json:"updated_by" db:"updated_by"`
	UpdatedByName      *string    `json:"updated_by_name" db:"updated_by_name"`
}

func (Visit) TableName() string { return "visits" }
