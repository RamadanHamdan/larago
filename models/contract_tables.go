package models

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"time"
	"uuid"
)

// Structs without an ID field have a different key; read and write them with db.Table.

type Contract struct {
	model.Model

	ID              uuid.UUID        `json:"id" db:"id"`
	LegacyID        *string          `json:"-" db:"legacy_id"`
	ContractNumber  string           `json:"contract_number" db:"contract_number"`
	Company         *string          `json:"company" db:"company"`
	FolderName      *string          `json:"folder_name" db:"folder_name"`
	Institution     *string          `json:"institution" db:"institution"`
	ProcurementName *string          `json:"procurement_name" db:"procurement_name"`
	ContractDate    *date.Date       `json:"contract_date" db:"contract_date"`
	HandoverDate    *date.Date       `json:"handover_date" db:"handover_date"`
	EndDate         *date.Date       `json:"end_date" db:"end_date"`
	Value           *numeric.Decimal `json:"value" db:"value"`
	PhysicalDoc     *string          `json:"physical_doc" db:"physical_doc"`
	ScanDoc         *string          `json:"scan_doc" db:"scan_doc"`
	Marketing       *string          `json:"marketing" db:"marketing"`
	PIC             *string          `json:"pic" db:"pic"`
	Flag            *string          `json:"flag" db:"flag"`
	SalesDoc        *string          `json:"sales_doc" db:"sales_doc"`
	BillingAmount   *numeric.Decimal `json:"billing_amount" db:"billing_amount"`
	BillingStart    *date.Date       `json:"billing_start" db:"billing_start"`
	BillingEnd      *date.Date       `json:"billing_end" db:"billing_end"`
	Link            *string          `json:"link" db:"link"`
	Description     *string          `json:"description" db:"description"`
	Note            *string          `json:"note" db:"note"`
	Status          *string          `json:"status" db:"status"`
	CreatedAt       time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at" db:"updated_at"`
}

func (Contract) TableName() string { return "contracts" }

type ContractRequest struct {
	ContractID    uuid.UUID `json:"contract_id" db:"contract_id"`
	RequestNumber string    `json:"request_number" db:"request_number"`
}

func (ContractRequest) TableName() string { return "contract_requests" }

type ContractPayment struct {
	model.Model

	ID          uuid.UUID       `json:"id" db:"id"`
	ContractID  uuid.UUID       `json:"contract_id" db:"contract_id"`
	PaymentKey  string          `json:"payment_key" db:"payment_key"`
	PaidOn      date.Date       `json:"paid_on" db:"paid_on"`
	Amount      numeric.Decimal `json:"amount" db:"amount"`
	Description *string         `json:"description" db:"description"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	CreatedBy   *string         `json:"created_by" db:"created_by"`
}

func (ContractPayment) TableName() string { return "contract_payments" }

type ContractPaymentAudit struct {
	model.Model

	ID         uuid.UUID     `json:"id" db:"id"`
	ContractID uuid.UUID     `json:"contract_id" db:"contract_id"`
	Action     string        `json:"action" db:"action"`
	PaymentKey string        `json:"payment_key" db:"payment_key"`
	At         time.Time     `json:"at" db:"at,default"`
	ActorName  *string       `json:"actor_name" db:"actor_name"`
	ActorRole  *string       `json:"actor_role" db:"actor_role"`
	Reason     *string       `json:"reason" db:"reason"`
	OldData    *db.JSON[any] `json:"old_data" db:"old_data"`
	NewData    *db.JSON[any] `json:"new_data" db:"new_data"`
}

func (ContractPaymentAudit) TableName() string { return "contract_payment_audit" }

type ContractHistory struct {
	model.Model

	ID         uuid.UUID    `json:"id" db:"id"`
	ContractID uuid.UUID    `json:"contract_id" db:"contract_id"`
	At         time.Time    `json:"at" db:"at,default"`
	ActorName  *string      `json:"actor_name" db:"actor_name"`
	ActorRole  *string      `json:"actor_role" db:"actor_role"`
	Action     string       `json:"action" db:"action"`
	Changes    db.JSON[any] `json:"changes" db:"changes,default"`
}

func (ContractHistory) TableName() string { return "contract_history" }

type ProjectDocumentation struct {
	model.Model

	ID                 uuid.UUID        `json:"id" db:"id"`
	LegacyID           *string          `json:"-" db:"legacy_id"`
	ContractNumber     string           `json:"contract_number" db:"contract_number"`
	Version            int32            `json:"version" db:"version,default"`
	SalesName          string           `json:"sales_name" db:"sales_name"`
	ReportDate         date.Date        `json:"report_date" db:"report_date"`
	City               *string          `json:"city" db:"city"`
	Flag               *string          `json:"flag" db:"flag"`
	ContractDate       *date.Date       `json:"contract_date" db:"contract_date"`
	EntityProject      *string          `json:"entity_project" db:"entity_project"`
	ProcurementValue   *numeric.Decimal `json:"procurement_value" db:"procurement_value"`
	AdminPIC           *string          `json:"admin_pic" db:"admin_pic"`
	SPHRequestNumbers  TextArray        `json:"sph_request_numbers" db:"sph_request_numbers,default"`
	VerificationStatus string           `json:"verification_status" db:"verification_status,default"`
	AutoCheckPassed    bool             `json:"auto_check_passed" db:"auto_check_passed"`
	VerificationIssues db.JSON[any]     `json:"verification_issues" db:"verification_issues,default"`
	CheckedAt          *time.Time       `json:"checked_at" db:"checked_at"`
	Archived           bool             `json:"archived" db:"archived"`
	ArchivedAt         *time.Time       `json:"archived_at" db:"archived_at"`
	ArchivedBy         *string          `json:"archived_by" db:"archived_by"`
	CreatedAt          time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time        `json:"updated_at" db:"updated_at"`
}

func (ProjectDocumentation) TableName() string { return "project_documentations" }

type ProjectDocumentationItem struct {
	model.Model

	ID               uuid.UUID       `json:"id" db:"id"`
	DocumentationID  uuid.UUID       `json:"documentation_id" db:"documentation_id"`
	ProductUnit      *string         `json:"product_unit" db:"product_unit"`
	Brand            *string         `json:"brand" db:"brand"`
	ModelName        *string         `json:"model" db:"model"`
	UnitCount        numeric.Decimal `json:"unit_count" db:"unit_count"`
	Condition        *string         `json:"condition" db:"condition"`
	Issue            *string         `json:"issue" db:"issue"`
	HandoverPhotoURL *string         `json:"handover_photo_url" db:"handover_photo_url"`
	ItemPhotoURL     *string         `json:"item_photo_url" db:"item_photo_url"`
	ItemVideoURL     *string         `json:"item_video_url" db:"item_video_url"`
}

func (ProjectDocumentationItem) TableName() string { return "project_documentation_items" }
