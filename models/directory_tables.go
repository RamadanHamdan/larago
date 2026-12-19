package models

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"time"
	"uuid"
)

// Structs without an ID field have a different key; read and write them with db.Table.

type Province struct {
	model.Model

	ID        uuid.UUID  `json:"id" db:"id"`
	LegacyID  *string    `json:"-" db:"legacy_id"`
	Name      string     `json:"name" db:"name"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	CreatedBy *string    `json:"created_by" db:"created_by"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
	UpdatedBy *string    `json:"updated_by" db:"updated_by"`
	DeletedAt *time.Time `json:"deleted_at" db:"deleted_at"`
	DeletedBy *string    `json:"deleted_by" db:"deleted_by"`
}

func (Province) TableName() string { return "provinces" }

type City struct {
	model.Model

	ID         uuid.UUID  `json:"id" db:"id"`
	LegacyID   *string    `json:"-" db:"legacy_id"`
	ProvinceID uuid.UUID  `json:"province_id" db:"province_id"`
	Code       string     `json:"code" db:"code"`
	Name       string     `json:"name" db:"name"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
	CreatedBy  *string    `json:"created_by" db:"created_by"`
	UpdatedAt  time.Time  `json:"updated_at" db:"updated_at"`
	UpdatedBy  *string    `json:"updated_by" db:"updated_by"`
	DeletedAt  *time.Time `json:"deleted_at" db:"deleted_at"`
	DeletedBy  *string    `json:"deleted_by" db:"deleted_by"`
}

func (City) TableName() string { return "cities" }

type KLPDUnit struct {
	model.Model

	ID          uuid.UUID `json:"id" db:"id"`
	LegacyID    *string   `json:"-" db:"legacy_id"`
	KLPD        *string   `json:"klpd" db:"klpd"`
	Institution *string   `json:"institution" db:"institution"`
	WorkUnit    *string   `json:"work_unit" db:"work_unit"`
	City        *string   `json:"city" db:"city"`
}

func (KLPDUnit) TableName() string { return "klpd_units" }

type Company struct {
	model.Model

	ID             uuid.UUID `json:"id" db:"id"`
	LegacyID       *string   `json:"-" db:"legacy_id"`
	Institution    *string   `json:"institution" db:"institution"`
	WorkUnit       *string   `json:"work_unit" db:"work_unit"`
	City           *string   `json:"city" db:"city"`
	KLPD           *string   `json:"klpd" db:"klpd"`
	RingStatus     *string   `json:"ring_status" db:"ring_status"`
	PICName        *string   `json:"pic_name" db:"pic_name"`
	PICPhone       *string   `json:"pic_phone" db:"pic_phone"`
	PICPosition    *string   `json:"pic_position" db:"pic_position"`
	PICRole        *string   `json:"pic_role" db:"pic_role"`
	ApprovalStatus *string   `json:"approval_status" db:"approval_status"`
}

func (Company) TableName() string { return "companies" }

type CompanyRequest struct {
	model.Model

	ID                uuid.UUID  `json:"id" db:"id"`
	LegacyID          *string    `json:"-" db:"legacy_id"`
	Institution       *string    `json:"institution" db:"institution"`
	WorkUnit          *string    `json:"work_unit" db:"work_unit"`
	City              *string    `json:"city" db:"city"`
	KLPD              *string    `json:"klpd" db:"klpd"`
	RingStatus        *string    `json:"ring_status" db:"ring_status"`
	PICName           *string    `json:"pic_name" db:"pic_name"`
	PICPhone          *string    `json:"pic_phone" db:"pic_phone"`
	PICPosition       *string    `json:"pic_position" db:"pic_position"`
	PICRole           *string    `json:"pic_role" db:"pic_role"`
	Status            string     `json:"status" db:"status"`
	RequestedBy       *uuid.UUID `json:"requested_by" db:"requested_by"`
	RequestedByName   *string    `json:"requested_by_name" db:"requested_by_name"`
	RequestedAt       *time.Time `json:"requested_at" db:"requested_at"`
	ReviewedBy        *string    `json:"reviewed_by" db:"reviewed_by"`
	ReviewedAt        *time.Time `json:"reviewed_at" db:"reviewed_at"`
	ApprovedCompanyID *uuid.UUID `json:"approved_company_id" db:"approved_company_id"`
	ApprovedAt        *time.Time `json:"approved_at" db:"approved_at"`
	RejectedAt        *time.Time `json:"rejected_at" db:"rejected_at"`
	RejectReason      *string    `json:"reject_reason" db:"reject_reason"`
}

func (CompanyRequest) TableName() string { return "company_requests" }

type CompanyHistory struct {
	model.Model

	ID         uuid.UUID `json:"id" db:"id"`
	LegacyID   *string   `json:"-" db:"legacy_id"`
	CompanyRef string    `json:"company_ref" db:"company_ref"`
	At         time.Time `json:"at" db:"at,default"`
	Action     string    `json:"action" db:"action"`
	ActorName  *string   `json:"actor_name" db:"actor_name"`
	Note       *string   `json:"note" db:"note"`
}

func (CompanyHistory) TableName() string { return "company_history" }

type ProspectEntity struct {
	model.Model

	ID              uuid.UUID `json:"id" db:"id"`
	Source          string    `json:"source" db:"source"`
	Code            string    `json:"code" db:"code"`
	Name            *string   `json:"name" db:"name"`
	Institution     *string   `json:"institution" db:"institution"`
	EntityType      *string   `json:"entity_type" db:"entity_type"`
	BusinessField   *string   `json:"business_field" db:"business_field"`
	Segment         *string   `json:"segment" db:"segment"`
	Segmentation    *string   `json:"segmentation" db:"segmentation"`
	KLPD            *string   `json:"klpd" db:"klpd"`
	Ring            *string   `json:"ring" db:"ring"`
	Province        *string   `json:"province" db:"province"`
	City            *string   `json:"city" db:"city"`
	Address         *string   `json:"address" db:"address"`
	RelevantProduct *string   `json:"relevant_product" db:"relevant_product"`
	ListedBrand     *string   `json:"listed_brand" db:"listed_brand"`
	OtherBrand      *string   `json:"other_brand" db:"other_brand"`
	BrandOwner      *string   `json:"brand_owner" db:"brand_owner"`
	DataSource      *string   `json:"data_source" db:"data_source"`
	ProductLink     *string   `json:"product_link" db:"product_link"`
	StoreLink       *string   `json:"store_link" db:"store_link"`
	Requestor       *string   `json:"requestor" db:"requestor"`
	AssignedTo      *string   `json:"assigned_to" db:"assigned_to"`
	InternalSales   *string   `json:"internal_sales" db:"internal_sales"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

func (ProspectEntity) TableName() string { return "prospect_entities" }

type ProspectContact struct {
	model.Model

	ID          uuid.UUID `json:"id" db:"id"`
	LegacyID    *string   `json:"-" db:"legacy_id"`
	EntityID    uuid.UUID `json:"entity_id" db:"entity_id"`
	Name        *string   `json:"name" db:"name"`
	Position    *string   `json:"position" db:"position"`
	Role        *string   `json:"role" db:"role"`
	ContactType *string   `json:"contact_type" db:"contact_type"`
	Phone       *string   `json:"phone" db:"phone"`
	Email       *string   `json:"email" db:"email"`
}

func (ProspectContact) TableName() string { return "prospect_contacts" }

type ProspectRevision struct {
	model.Model

	ID             uuid.UUID     `json:"id" db:"id"`
	LegacyID       *string       `json:"-" db:"legacy_id"`
	EntityID       uuid.UUID     `json:"entity_id" db:"entity_id"`
	RevisedBy      *string       `json:"revised_by" db:"revised_by"`
	RevisedAt      time.Time     `json:"revised_at" db:"revised_at,default"`
	ChangedFields  db.JSON[any]  `json:"changed_fields" db:"changed_fields,default"`
	SnapshotBefore *db.JSON[any] `json:"snapshot_before" db:"snapshot_before"`
}

func (ProspectRevision) TableName() string { return "prospect_revisions" }
