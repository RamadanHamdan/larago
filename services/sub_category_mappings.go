package services

import (
	"context"
	"fmt"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

// SaveSubCategoryMapping creates or updates a mapping and replaces its backup PICs.
func SaveSubCategoryMapping(ctx context.Context, mapping *models.SubCategoryMapping, backupIDs []uuid.UUID) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := checkPICs(ctx, mapping, backupIDs); err != nil {
			return err
		}

		save := model.Create[models.SubCategoryMapping]
		if mapping.ID != uuid.Nil() {
			save = model.Save[models.SubCategoryMapping]
		}
		if err := save(ctx, mapping); err != nil {
			return err
		}

		_, err := model.Sync(ctx, mapping, "backup_pics", backupIDs)

		return err
	})
}

func checkPICs(ctx context.Context, mapping *models.SubCategoryMapping, backupIDs []uuid.UUID) error {
	var invalid validation.Errors

	if mapping.MainPICID != nil {
		held, err := categoriesOf(ctx, *mapping.MainPICID)
		if err != nil {
			return err
		}
		if !models.CanBeMainPIC(held, mapping.CategoryKey) {
			invalid.Add("main_pic_id", fmt.Sprintf("PIC utama harus spesialis kategori %s.", mapping.CategoryKey))
		}
	}

	for i, id := range backupIDs {
		held, err := categoriesOf(ctx, id)
		if err != nil {
			return err
		}
		if !models.CanBeBackupPIC(held, mapping.CategoryKey) {
			invalid.Add(fmt.Sprintf("backup_pic_ids.%d", i), fmt.Sprintf("PIC backup tidak sesuai dengan kategori %s.", mapping.CategoryKey))
		}
	}

	if len(invalid) > 0 {
		return &web.InputError{Fields: invalid}
	}

	return nil
}

func categoriesOf(ctx context.Context, userID uuid.UUID) ([]string, error) {
	return db.Table("user_specialist_categories").Where("user_id", "=", userID).Pluck[string](ctx, "category_key")
}
