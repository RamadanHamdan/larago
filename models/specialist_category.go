package models

import (
	"strings"
	"time"
	"uuid"

	"go.laravel.com/model"
)

// Models need an ID column, so tables keyed otherwise are read with db.Table.
type SpecialistCategory struct {
	Key       string    `json:"key"`
	CreatedAt time.Time `json:"created_at"`
}

type UserSpecialistCategory struct {
	UserID      uuid.UUID `json:"user_id"`
	CategoryKey string    `json:"category_key"`
	IsPrimary   bool      `json:"is_primary"`
}

type SubCategoryMapping struct {
	model.Model

	ID             uuid.UUID  `json:"id"`
	LegacyID       *string    `json:"-"`
	SubCategoryKey string     `json:"sub_category_key"`
	SubCategory    string     `json:"sub_category"`
	CategoryKey    string     `json:"category_key"`
	MainPICID      *uuid.UUID `json:"main_pic_id" db:"main_pic_id"`
	IsActive       *bool      `json:"is_active" db:",default"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	BackupPICs []User `json:"backup_pics,omitzero" model:"belongs_to_many,table=sub_category_backup_pics,parent_column=mapping_id,related_column=user_id"`
}

func isElectronic(categoryKey string) bool {
	return strings.HasPrefix(categoryKey, "ELEKTRONIK_")
}

// CanBeMainPIC requires the user to hold exactly the mapping's category.
func CanBeMainPIC(held []string, category string) bool {
	for _, key := range held {
		if key == category {
			return true
		}
	}

	return false
}

// CanBeBackupPIC also accepts any electronics category for an electronics mapping.
func CanBeBackupPIC(held []string, category string) bool {
	for _, key := range held {
		if key == category || (isElectronic(key) && isElectronic(category)) {
			return true
		}
	}

	return false
}
