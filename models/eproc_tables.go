package models

import (
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"time"
	"uuid"
)

// Structs without an ID field have a different key; read and write them with db.Table.

type EprocRequest struct {
	model.Model

	ID                 uuid.UUID        `json:"id" db:"id"`
	LegacyID           *string          `json:"-" db:"legacy_id"`
	RequestNumber      string           `json:"request_number" db:"request_number"`
	Source             *string          `json:"source" db:"source"`
	Requestor          *string          `json:"requestor" db:"requestor"`
	RequesterName      *string          `json:"requester_name" db:"requester_name"`
	Location           *string          `json:"location" db:"location"`
	Segment            *string          `json:"segment" db:"segment"`
	KLPD               *string          `json:"klpd" db:"klpd"`
	RingStatus         *string          `json:"ring_status" db:"ring_status"`
	Flag               *string          `json:"flag" db:"flag"`
	Company            *string          `json:"company" db:"company"`
	Deadline           *date.Date       `json:"deadline" db:"deadline"`
	SubmittedOn        *string          `json:"submitted_on" db:"submitted_on"`
	Note               *string          `json:"note" db:"note"`
	AdminNote          *string          `json:"admin_note" db:"admin_note"`
	Status             *string          `json:"status" db:"status"`
	FinalStatus        *string          `json:"final_status" db:"final_status"`
	SalesRequestStatus *string          `json:"sales_request_status" db:"sales_request_status"`
	FollowUp           *string          `json:"follow_up" db:"follow_up"`
	CreatedBy          *uuid.UUID       `json:"created_by" db:"created_by"`
	AssignedTo         *uuid.UUID       `json:"assigned_to" db:"assigned_to"`
	TakenBy            *uuid.UUID       `json:"taken_by" db:"taken_by"`
	TakenAt            *time.Time       `json:"taken_at" db:"taken_at"`
	DraftingStartedAt  *time.Time       `json:"drafting_started_at" db:"drafting_started_at"`
	ResolvedAt         *time.Time       `json:"resolved_at" db:"resolved_at"`
	ContractValue      *numeric.Decimal `json:"contract_value" db:"contract_value"`
	PaymentValue       *numeric.Decimal `json:"payment_value" db:"payment_value"`
	ContractDate       *date.Date       `json:"contract_date" db:"contract_date"`
	PaymentDate        *date.Date       `json:"payment_date" db:"payment_date"`
	SPHTerms           TextArray        `json:"sph_terms" db:"sph_terms,default"`
	CreatedAt          time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time        `json:"updated_at" db:"updated_at"`
}

func (EprocRequest) TableName() string { return "eproc_requests" }

type EprocItem struct {
	model.Model

	ID                   uuid.UUID        `json:"id" db:"id"`
	RequestID            uuid.UUID        `json:"request_id" db:"request_id"`
	ItemKey              string           `json:"item_key" db:"item_key"`
	Position             int32            `json:"position" db:"position"`
	Category             *string          `json:"category" db:"category"`
	SubCategory          *string          `json:"sub_category" db:"sub_category"`
	Brand                *string          `json:"brand" db:"brand"`
	Qty                  numeric.Decimal  `json:"qty" db:"qty"`
	Specification        *string          `json:"specification" db:"specification"`
	CeilingPrice         *numeric.Decimal `json:"ceiling_price" db:"ceiling_price"`
	ListedPrice          *numeric.Decimal `json:"listed_price" db:"listed_price"`
	InaprocLink          *string          `json:"inaproc_link" db:"inaproc_link"`
	EcommerceLink        *string          `json:"ecommerce_link" db:"ecommerce_link"`
	AdminCompany         *string          `json:"admin_company" db:"admin_company"`
	AdminVendor          *string          `json:"admin_vendor" db:"admin_vendor"`
	AdminStatusListed    *string          `json:"admin_status_listed" db:"admin_status_listed"`
	AdminStatus          *string          `json:"admin_status" db:"admin_status"`
	SubmittedRealization *numeric.Decimal `json:"submitted_realization" db:"submitted_realization"`
	OfferPrice           *numeric.Decimal `json:"offer_price" db:"offer_price"`
	ProcessedOn          *date.Date       `json:"processed_on" db:"processed_on"`
	DoneOn               *date.Date       `json:"done_on" db:"done_on"`
	AdminNote            *string          `json:"admin_note" db:"admin_note"`
}

func (EprocItem) TableName() string { return "eproc_items" }

type EprocClaim struct {
	RequestID         uuid.UUID  `json:"request_id" db:"request_id"`
	CategoryKey       string     `json:"category_key" db:"category_key"`
	UserID            uuid.UUID  `json:"user_id" db:"user_id"`
	UserName          string     `json:"user_name" db:"user_name"`
	Status            *string    `json:"status" db:"status"`
	TakenAt           time.Time  `json:"taken_at" db:"taken_at"`
	DraftingStartedAt *time.Time `json:"drafting_started_at" db:"drafting_started_at"`
}

func (EprocClaim) TableName() string { return "eproc_claims" }

type EprocBrandPhoto struct {
	RequestID uuid.UUID `json:"request_id" db:"request_id"`
	Brand     string    `json:"brand" db:"brand"`
	PhotoKey  string    `json:"photo_key" db:"photo_key"`
	ThumbKey  *string   `json:"thumb_key" db:"thumb_key"`
}

func (EprocBrandPhoto) TableName() string { return "eproc_brand_photos" }

type EprocHistory struct {
	model.Model

	ID                 uuid.UUID `json:"id" db:"id"`
	LegacyID           *string   `json:"-" db:"legacy_id"`
	RequestID          uuid.UUID `json:"request_id" db:"request_id"`
	Action             string    `json:"action" db:"action"`
	ActorName          *string   `json:"actor_name" db:"actor_name"`
	Details            TextArray `json:"details" db:"details,default"`
	FollowUp           *string   `json:"follow_up" db:"follow_up"`
	SalesRequestStatus *string   `json:"sales_request_status" db:"sales_request_status"`
	Note               *string   `json:"note" db:"note"`
	At                 time.Time `json:"at" db:"at,default"`
}

func (EprocHistory) TableName() string { return "eproc_history" }

type SalesProposal struct {
	RequestID         uuid.UUID  `json:"request_id" db:"request_id"`
	LetterNumber      *string    `json:"letter_number" db:"letter_number"`
	LetterDate        *date.Date `json:"letter_date" db:"letter_date"`
	Company           string     `json:"company" db:"company"`
	Segment           *string    `json:"segment" db:"segment"`
	RequesterName     *string    `json:"requester_name" db:"requester_name"`
	Location          *string    `json:"location" db:"location"`
	PriceMode         *string    `json:"price_mode" db:"price_mode"`
	ShowTKDN          bool       `json:"show_tkdn" db:"show_tkdn"`
	ShowLink          bool       `json:"show_link" db:"show_link"`
	ShowListedPrice   bool       `json:"show_listed_price" db:"show_listed_price"`
	ShowTotal         *bool      `json:"show_total" db:"show_total,default"`
	ImageLocation     *string    `json:"image_location" db:"image_location"`
	AttachmentColumns *int32     `json:"attachment_columns" db:"attachment_columns"`
	Terms             TextArray  `json:"terms" db:"terms,default"`
	SalesID           *uuid.UUID `json:"sales_id" db:"sales_id"`
	SalesName         *string    `json:"sales_name" db:"sales_name"`
	Revision          int32      `json:"revision" db:"revision"`
	CreatedBy         *uuid.UUID `json:"created_by" db:"created_by"`
	CreatedByName     *string    `json:"created_by_name" db:"created_by_name"`
	CreatedAt         time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at" db:"updated_at"`
}

func (SalesProposal) TableName() string { return "sales_proposals" }

type SalesProposalItem struct {
	model.Model

	ID            uuid.UUID        `json:"id" db:"id"`
	RequestID     uuid.UUID        `json:"request_id" db:"request_id"`
	ItemKey       string           `json:"item_key" db:"item_key"`
	Position      int32            `json:"position" db:"position"`
	ProductRef    *string          `json:"product_ref" db:"product_ref"`
	IsManual      bool             `json:"is_manual" db:"is_manual"`
	Name          string           `json:"name" db:"name"`
	Specification *string          `json:"specification" db:"specification"`
	TKDN          *string          `json:"tkdn" db:"tkdn"`
	Link          *string          `json:"link" db:"link"`
	Qty           numeric.Decimal  `json:"qty" db:"qty"`
	UOM           *string          `json:"uom" db:"uom"`
	StockStatus   *string          `json:"stock_status" db:"stock_status"`
	IndentDays    *string          `json:"indent_days" db:"indent_days"`
	OptionType    *string          `json:"option_type" db:"option_type"`
	ListedPrice   *numeric.Decimal `json:"listed_price" db:"listed_price"`
	Price         *numeric.Decimal `json:"price" db:"price"`
}

func (SalesProposalItem) TableName() string { return "sales_proposal_items" }

type SalesProposalPhoto struct {
	model.Model

	ID       uuid.UUID `json:"id" db:"id"`
	ItemID   uuid.UUID `json:"item_id" db:"item_id"`
	Kind     string    `json:"kind" db:"kind"`
	URL      *string   `json:"url" db:"url"`
	Caption  *string   `json:"caption" db:"caption"`
	PhotoKey *string   `json:"photo_key" db:"photo_key"`
	ThumbKey *string   `json:"thumb_key" db:"thumb_key"`
	Position int32     `json:"position" db:"position"`
}

func (SalesProposalPhoto) TableName() string { return "sales_proposal_photos" }

type Quotation struct {
	model.Model

	ID                 uuid.UUID  `json:"id" db:"id"`
	LegacyID           *string    `json:"-" db:"legacy_id"`
	RequestID          uuid.UUID  `json:"request_id" db:"request_id"`
	Company            string     `json:"company" db:"company"`
	Seq                int64      `json:"seq" db:"seq"`
	Number             string     `json:"number" db:"number"`
	IssuedAt           time.Time  `json:"issued_at" db:"issued_at,default"`
	IssuedBy           *uuid.UUID `json:"issued_by" db:"issued_by"`
	LeaderApprovedBy   *uuid.UUID `json:"leader_approved_by" db:"leader_approved_by"`
	LeaderApprovedName *string    `json:"leader_approved_name" db:"leader_approved_name"`
	LeaderApprovedAt   *time.Time `json:"leader_approved_at" db:"leader_approved_at"`
}

func (Quotation) TableName() string { return "quotations" }
