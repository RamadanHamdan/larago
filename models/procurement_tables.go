package models

import (
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"time"
	"uuid"
)

// Structs without an ID field have a different key; read and write them with db.Table.

type Procurement struct {
	model.Model

	ID             uuid.UUID       `json:"id" db:"id"`
	LegacyID       *string         `json:"-" db:"legacy_id"`
	Code           string          `json:"code" db:"code"`
	Title          string          `json:"title" db:"title"`
	Institution    *string         `json:"institution" db:"institution"`
	SPHNumber      *string         `json:"sph_number" db:"sph_number"`
	Status         string          `json:"status" db:"status,default"`
	OtherCost      numeric.Decimal `json:"other_cost" db:"other_cost"`
	ContractNumber *string         `json:"contract_number" db:"contract_number"`
	ContractDate   *date.Date      `json:"contract_date" db:"contract_date"`
	Version        int32           `json:"version" db:"version,default"`
	CreatedAt      time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at" db:"updated_at"`
	UpdatedBy      *string         `json:"updated_by" db:"updated_by"`
}

func (Procurement) TableName() string { return "procurements" }

type ProcurementItem struct {
	model.Model

	ID                 uuid.UUID        `json:"id" db:"id"`
	ProcurementID      uuid.UUID        `json:"procurement_id" db:"procurement_id"`
	ItemKey            string           `json:"item_key" db:"item_key"`
	Position           int32            `json:"position" db:"position"`
	Name               string           `json:"name" db:"name"`
	Specification      *string          `json:"specification" db:"specification"`
	Qty                numeric.Decimal  `json:"qty" db:"qty"`
	Unit               *string          `json:"unit" db:"unit"`
	SellPrice          *numeric.Decimal `json:"sell_price" db:"sell_price"`
	ReferenceBuyPrice  *numeric.Decimal `json:"reference_buy_price" db:"reference_buy_price"`
	SupplierDealPrice  *numeric.Decimal `json:"supplier_deal_price" db:"supplier_deal_price"`
	ContractPrice      *numeric.Decimal `json:"contract_price" db:"contract_price"`
	AwardedSupplierRef *string          `json:"awarded_supplier_ref" db:"awarded_supplier_ref"`
	ReviewStatus       *string          `json:"review_status" db:"review_status"`
	ReviewComment      *string          `json:"review_comment" db:"review_comment"`
	ReviewedBy         *string          `json:"reviewed_by" db:"reviewed_by"`
	ReviewedAt         *time.Time       `json:"reviewed_at" db:"reviewed_at"`
}

func (ProcurementItem) TableName() string { return "procurement_items" }

type ProcurementOffer struct {
	ItemID       uuid.UUID       `json:"item_id" db:"item_id"`
	SupplierRef  string          `json:"supplier_ref" db:"supplier_ref"`
	SupplierName string          `json:"supplier_name" db:"supplier_name"`
	BuyPrice     numeric.Decimal `json:"buy_price" db:"buy_price"`
	Note         *string         `json:"note" db:"note"`
}

func (ProcurementOffer) TableName() string { return "procurement_offers" }

type PriceRequest struct {
	model.Model

	ID             uuid.UUID       `json:"id" db:"id"`
	ProcurementID  uuid.UUID       `json:"procurement_id" db:"procurement_id"`
	RequestKey     string          `json:"request_key" db:"request_key"`
	ItemID         uuid.UUID       `json:"item_id" db:"item_id"`
	RequestedPrice numeric.Decimal `json:"requested_price" db:"requested_price"`
	Reason         *string         `json:"reason" db:"reason"`
	Target         *string         `json:"target" db:"target"`
	Status         string          `json:"status" db:"status,default"`
	CreatedAt      time.Time       `json:"created_at" db:"created_at"`
	CreatedBy      *string         `json:"created_by" db:"created_by"`
	DecidedAt      *time.Time      `json:"decided_at" db:"decided_at"`
	DecidedBy      *string         `json:"decided_by" db:"decided_by"`
	DecisionNote   *string         `json:"decision_note" db:"decision_note"`
}

func (PriceRequest) TableName() string { return "price_requests" }

type PurchaseRequisition struct {
	model.Model

	ID            uuid.UUID  `json:"id" db:"id"`
	ProcurementID uuid.UUID  `json:"procurement_id" db:"procurement_id"`
	PRNumber      string     `json:"pr_number" db:"pr_number"`
	Status        string     `json:"status" db:"status,default"`
	Reason        *string    `json:"reason" db:"reason"`
	NeededOn      *date.Date `json:"needed_on" db:"needed_on"`
	ShipTo        *string    `json:"ship_to" db:"ship_to"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	CreatedBy     *string    `json:"created_by" db:"created_by"`
	SubmittedAt   *time.Time `json:"submitted_at" db:"submitted_at"`
	DecidedAt     *time.Time `json:"decided_at" db:"decided_at"`
	DecidedBy     *string    `json:"decided_by" db:"decided_by"`
	DecisionNote  *string    `json:"decision_note" db:"decision_note"`
}

func (PurchaseRequisition) TableName() string { return "purchase_requisitions" }

type PurchaseRequisitionItem struct {
	model.Model

	ID            uuid.UUID        `json:"id" db:"id"`
	RequisitionID uuid.UUID        `json:"requisition_id" db:"requisition_id"`
	ItemKey       string           `json:"item_key" db:"item_key"`
	Name          string           `json:"name" db:"name"`
	Qty           numeric.Decimal  `json:"qty" db:"qty"`
	Unit          *string          `json:"unit" db:"unit"`
	SupplierName  *string          `json:"supplier_name" db:"supplier_name"`
	EstimatedCost *numeric.Decimal `json:"estimated_cost" db:"estimated_cost"`
}

func (PurchaseRequisitionItem) TableName() string { return "purchase_requisition_items" }

type ProcurementHistory struct {
	model.Model

	ID            uuid.UUID `json:"id" db:"id"`
	ProcurementID uuid.UUID `json:"procurement_id" db:"procurement_id"`
	At            time.Time `json:"at" db:"at,default"`
	ActorName     *string   `json:"actor_name" db:"actor_name"`
	ItemName      *string   `json:"item_name" db:"item_name"`
	Kind          string    `json:"kind" db:"kind"`
	OldValue      *string   `json:"old_value" db:"old_value"`
	NewValue      *string   `json:"new_value" db:"new_value"`
	Note          *string   `json:"note" db:"note"`
}

func (ProcurementHistory) TableName() string { return "procurement_history" }
