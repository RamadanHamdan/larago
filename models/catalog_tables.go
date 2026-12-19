package models

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"time"
	"uuid"
)

// Structs without an ID field have a different key; read and write them with db.Table.

type Supplier struct {
	model.Model

	ID        uuid.UUID  `json:"id" db:"id"`
	LegacyID  *string    `json:"-" db:"legacy_id"`
	Company   string     `json:"company" db:"company"`
	Name      string     `json:"name" db:"name"`
	Year      string     `json:"year" db:"year,default"`
	Category  *string    `json:"category" db:"category"`
	Address   *string    `json:"address" db:"address"`
	Phone     *string    `json:"phone" db:"phone"`
	PICName   *string    `json:"pic_name" db:"pic_name"`
	Source    *string    `json:"source" db:"source"`
	IsTop     bool       `json:"is_top" db:"is_top"`
	TopYear   *string    `json:"top_year" db:"top_year"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	CreatedBy *string    `json:"created_by" db:"created_by"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
	UpdatedBy *string    `json:"updated_by" db:"updated_by"`
	DeletedAt *time.Time `json:"deleted_at" db:"deleted_at"`
	DeletedBy *string    `json:"deleted_by" db:"deleted_by"`
}

func (Supplier) TableName() string { return "suppliers" }

type SupplierHistory struct {
	model.Model

	ID            uuid.UUID    `json:"id" db:"id"`
	LegacyID      *string      `json:"-" db:"legacy_id"`
	SupplierID    uuid.UUID    `json:"supplier_id" db:"supplier_id"`
	Version       int32        `json:"version" db:"version"`
	Action        string       `json:"action" db:"action"`
	ChangedFields TextArray    `json:"changed_fields" db:"changed_fields,default"`
	Snapshot      db.JSON[any] `json:"snapshot" db:"snapshot"`
	ActorName     *string      `json:"actor_name" db:"actor_name"`
	At            time.Time    `json:"at" db:"at,default"`
}

func (SupplierHistory) TableName() string { return "supplier_history" }

type CatalogProduct struct {
	model.Model

	ID               uuid.UUID        `json:"id" db:"id"`
	LegacyID         *string          `json:"-" db:"legacy_id"`
	Name             string           `json:"name" db:"name"`
	Specification    *string          `json:"specification" db:"specification"`
	Category         *string          `json:"category" db:"category"`
	SubCategory      *string          `json:"sub_category" db:"sub_category"`
	Brand            *string          `json:"brand" db:"brand"`
	ProductType      *string          `json:"product_type" db:"product_type"`
	SKU              *string          `json:"sku" db:"sku"`
	Unit             *string          `json:"unit" db:"unit"`
	Price            *numeric.Decimal `json:"price" db:"price"`
	CostPrice        *numeric.Decimal `json:"cost_price" db:"cost_price"`
	PartnerPrice     *numeric.Decimal `json:"partner_price" db:"partner_price"`
	Tax              *string          `json:"tax" db:"tax"`
	TaxPercent       *numeric.Decimal `json:"tax_percent" db:"tax_percent"`
	PriceAfterTax    *numeric.Decimal `json:"price_after_tax" db:"price_after_tax"`
	MabelLink        *string          `json:"mabel_link" db:"mabel_link"`
	ArditLink        *string          `json:"ardit_link" db:"ardit_link"`
	TKDNBMP          *numeric.Decimal `json:"tkdn_bmp" db:"tkdn_bmp"`
	IsPreorder       bool             `json:"is_preorder" db:"is_preorder"`
	PreorderDuration *int32           `json:"preorder_duration" db:"preorder_duration"`
	PreorderStatus   *string          `json:"preorder_status" db:"preorder_status"`
	MinOrder         *int32           `json:"min_order" db:"min_order"`
	Stock            *int32           `json:"stock" db:"stock"`
	Sold             int32            `json:"sold" db:"sold"`
	StockHistory     db.JSON[any]     `json:"stock_history" db:"stock_history,default"`
	LabelType        *string          `json:"label_type" db:"label_type"`
	ProviderType     *string          `json:"provider_type" db:"provider_type"`
	ProviderName     *string          `json:"provider_name" db:"provider_name"`
	ProviderLocation *string          `json:"provider_location" db:"provider_location"`
	ShippedFrom      *string          `json:"shipped_from" db:"shipped_from"`
	MainPhotoURL     *string          `json:"main_photo_url" db:"main_photo_url"`
	OtherPhotoURLs   TextArray        `json:"other_photo_urls" db:"other_photo_urls,default"`
	IsDraft          bool             `json:"is_draft" db:"is_draft"`
	Source           *string          `json:"source" db:"source"`
	ExtraSpecs       db.JSON[any]     `json:"extra_specs" db:"extra_specs,default"`
	CreatedBy        *uuid.UUID       `json:"created_by" db:"created_by"`
	CreatedByName    *string          `json:"created_by_name" db:"created_by_name"`
	CreatedAt        time.Time        `json:"created_at" db:"created_at"`
}

func (CatalogProduct) TableName() string { return "catalog_products" }

type CatalogProductPhoto struct {
	ProductID uuid.UUID `json:"product_id" db:"product_id"`
	PhotoKey  string    `json:"photo_key" db:"photo_key"`
	ThumbKey  *string   `json:"thumb_key" db:"thumb_key"`
	Position  int32     `json:"position" db:"position"`
}

func (CatalogProductPhoto) TableName() string { return "catalog_product_photos" }

type ProductCategory struct {
	model.Model

	ID             uuid.UUID `json:"id" db:"id"`
	LegacyID       *string   `json:"-" db:"legacy_id"`
	Code           string    `json:"code" db:"code"`
	Name           string    `json:"name" db:"name"`
	Description    *string   `json:"description" db:"description"`
	IconBg         *string   `json:"icon_bg" db:"icon_bg"`
	SuperAdminOnly bool      `json:"super_admin_only" db:"super_admin_only"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`

	// Count with WithCount("documents") rather than storing a total.
	Documents      []ProductDocument `json:"documents,omitzero" model:"has_many,foreign_key=category_id"`
	DocumentsCount *int              `json:"documents_count,omitzero" model:"count"`
}

func (ProductCategory) TableName() string { return "product_categories" }

type ProductDocument struct {
	model.Model

	ID         uuid.UUID `json:"id" db:"id"`
	LegacyID   *string   `json:"-" db:"legacy_id"`
	CategoryID uuid.UUID `json:"category_id" db:"category_id"`
	Name       string    `json:"name" db:"name"`
	FileType   *string   `json:"file_type" db:"file_type"`
	SizeBytes  *int64    `json:"size_bytes" db:"size_bytes"`
	URL        string    `json:"url" db:"url"`
	IsLocked   bool      `json:"is_locked" db:"is_locked"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

func (ProductDocument) TableName() string { return "product_documents" }
