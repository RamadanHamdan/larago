package models

import (
	"go.laravel.com/date"
	"go.laravel.com/model"
	"time"
	"uuid"
)

// Structs without an ID field have a different key; read and write them with db.Table.

type OutreachTracking struct {
	model.Model

	ID            uuid.UUID  `json:"id" db:"id"`
	LegacyID      *string    `json:"-" db:"legacy_id"`
	Channel       string     `json:"channel" db:"channel"`
	SourceRef     *string    `json:"source_ref" db:"source_ref"`
	Code          *string    `json:"code" db:"code"`
	CompanyName   *string    `json:"company_name" db:"company_name"`
	EntityType    *string    `json:"entity_type" db:"entity_type"`
	Type          *string    `json:"type" db:"type"`
	BusinessField *string    `json:"business_field" db:"business_field"`
	Segment       *string    `json:"segment" db:"segment"`
	Segmentation  *string    `json:"segmentation" db:"segmentation"`
	Province      *string    `json:"province" db:"province"`
	City          *string    `json:"city" db:"city"`
	Address       *string    `json:"address" db:"address"`
	Product       *string    `json:"product" db:"product"`
	ListedBrand   *string    `json:"listed_brand" db:"listed_brand"`
	BrandOwner    *string    `json:"brand_owner" db:"brand_owner"`
	ProductLink   *string    `json:"product_link" db:"product_link"`
	StoreLink     *string    `json:"store_link" db:"store_link"`
	PIC           *string    `json:"pic" db:"pic"`
	Position      *string    `json:"position" db:"position"`
	Phone         *string    `json:"phone" db:"phone"`
	Email         *string    `json:"email" db:"email"`
	DataMonth     *string    `json:"data_month" db:"data_month"`
	SourceDate    *string    `json:"source_date" db:"source_date"`
	DataSource    *string    `json:"data_source" db:"data_source"`
	OtherSource   *string    `json:"other_source" db:"other_source"`
	EnteredBy     *string    `json:"entered_by" db:"entered_by"`
	SentToSales   *string    `json:"sent_to_sales" db:"sent_to_sales"`
	SentAt        *time.Time `json:"sent_at" db:"sent_at"`
	Status        *string    `json:"status" db:"status"`
	UpdateDetail  *string    `json:"update_detail" db:"update_detail"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt     *time.Time `json:"updated_at" db:"updated_at"`
}

func (OutreachTracking) TableName() string { return "outreach_trackings" }

type SalesValidation struct {
	model.Model

	ID               uuid.UUID  `json:"id" db:"id"`
	LegacyID         *string    `json:"-" db:"legacy_id"`
	SourceRef        *string    `json:"source_ref" db:"source_ref"`
	CompanyName      *string    `json:"company_name" db:"company_name"`
	Address          *string    `json:"address" db:"address"`
	Province         *string    `json:"province" db:"province"`
	City             *string    `json:"city" db:"city"`
	PIC              *string    `json:"pic" db:"pic"`
	Position         *string    `json:"position" db:"position"`
	Phone            *string    `json:"phone" db:"phone"`
	ContactType      *string    `json:"contact_type" db:"contact_type"`
	Product          *string    `json:"product" db:"product"`
	RelevantProduct  *string    `json:"relevant_product" db:"relevant_product"`
	ProviderType     *string    `json:"provider_type" db:"provider_type"`
	InternalSales    *string    `json:"internal_sales" db:"internal_sales"`
	Status           *string    `json:"status" db:"status"`
	WaStatus         *string    `json:"wa_status" db:"wa_status"`
	Validation       *string    `json:"validation" db:"validation"`
	ValidationDetail *string    `json:"validation_detail" db:"validation_detail"`
	Note             *string    `json:"note" db:"note"`
	CreatedAt        time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt        *time.Time `json:"updated_at" db:"updated_at"`
}

func (SalesValidation) TableName() string { return "sales_validations" }

type TelemarketingContact struct {
	model.Model

	ID            uuid.UUID  `json:"id" db:"id"`
	LegacyID      *string    `json:"-" db:"legacy_id"`
	Company       *string    `json:"company" db:"company"`
	Product       *string    `json:"product" db:"product"`
	Province      *string    `json:"province" db:"province"`
	City          *string    `json:"city" db:"city"`
	Address       *string    `json:"address" db:"address"`
	PICName       *string    `json:"pic_name" db:"pic_name"`
	PICPhone      *string    `json:"pic_phone" db:"pic_phone"`
	PICPosition   *string    `json:"pic_position" db:"pic_position"`
	DataSource    *string    `json:"data_source" db:"data_source"`
	WaStatus      *string    `json:"wa_status" db:"wa_status"`
	ToSales       *string    `json:"to_sales" db:"to_sales"`
	SubmitterID   *uuid.UUID `json:"submitter_id" db:"submitter_id"`
	SubmitterName *string    `json:"submitter_name" db:"submitter_name"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
}

func (TelemarketingContact) TableName() string { return "telemarketing_contacts" }

type DigitalReport struct {
	model.Model

	ID            uuid.UUID  `json:"id" db:"id"`
	LegacyID      *string    `json:"-" db:"legacy_id"`
	ReportDate    date.Date  `json:"report_date" db:"report_date"`
	Platform      *string    `json:"platform" db:"platform"`
	Account       *string    `json:"account" db:"account"`
	Kind          *string    `json:"kind" db:"kind"`
	Format        *string    `json:"format" db:"format"`
	ContentTitle  *string    `json:"content_title" db:"content_title"`
	Link          *string    `json:"link" db:"link"`
	PIC           *string    `json:"pic" db:"pic"`
	ReportStatus  string     `json:"report_status" db:"report_status,default"`
	SubmitterID   *uuid.UUID `json:"submitter_id" db:"submitter_id"`
	SubmitterName *string    `json:"submitter_name" db:"submitter_name"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
}

func (DigitalReport) TableName() string { return "digital_reports" }

type DigitalPerformance struct {
	model.Model

	ID            uuid.UUID  `json:"id" db:"id"`
	LegacyID      *string    `json:"-" db:"legacy_id"`
	Period        *string    `json:"period" db:"period"`
	StartDate     *date.Date `json:"start_date" db:"start_date"`
	EndDate       *date.Date `json:"end_date" db:"end_date"`
	Platform      *string    `json:"platform" db:"platform"`
	Account       *string    `json:"account" db:"account"`
	Followers     int32      `json:"followers" db:"followers"`
	DMProduct     int32      `json:"dm_product" db:"dm_product"`
	DMPrice       int32      `json:"dm_price" db:"dm_price"`
	Views         int32      `json:"views" db:"views"`
	Likes         int32      `json:"likes" db:"likes"`
	Comments      int32      `json:"comments" db:"comments"`
	Shares        int32      `json:"shares" db:"shares"`
	Reach         int32      `json:"reach" db:"reach"`
	SubmitterID   *uuid.UUID `json:"submitter_id" db:"submitter_id"`
	SubmitterName *string    `json:"submitter_name" db:"submitter_name"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
}

func (DigitalPerformance) TableName() string { return "digital_performance" }
