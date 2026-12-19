package services

import (
	"context"
	"encoding/json/v2"
	"maps"
	"slices"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// SaveSupplier creates or updates a supplier and records the new version.
func SaveSupplier(ctx context.Context, supplier *models.Supplier, actor *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		var before map[string]any
		action := "CREATE"
		save := model.Create[models.Supplier]

		if supplier.ID == uuid.Nil() {
			supplier.CreatedBy = &actor.FullName
		} else {
			stored, err := lockSupplier(ctx, supplier.ID)
			if err != nil {
				return err
			}
			if before, err = fields(stored); err != nil {
				return err
			}
			// Deletion goes through DeleteSupplier only.
			supplier.DeletedAt, supplier.DeletedBy = nil, nil
			action, save = "UPDATE", model.Save[models.Supplier]
		}
		supplier.UpdatedBy = &actor.FullName

		if err := save(ctx, supplier); err != nil {
			if db.IsUniqueViolation(err) {
				return invalid("name", "Supplier dengan perusahaan, nama, dan tahun yang sama sudah ada.")
			}

			return err
		}
		// Compare and snapshot what the database holds, not what the caller sent.
		if err := model.Refresh(ctx, supplier); err != nil {
			return err
		}

		return recordSupplier(ctx, *supplier, action, before, actor)
	})
}

// DeleteSupplier marks a supplier deleted and keeps the row.
func DeleteSupplier(ctx context.Context, id uuid.UUID, actor *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		supplier, err := lockSupplier(ctx, id)
		if err != nil {
			return err
		}
		before, err := fields(supplier)
		if err != nil {
			return err
		}

		err = model.Update(ctx, &supplier, db.Values{"deleted_at": date.Now(ctx), "deleted_by": actor.FullName})
		if err != nil {
			return err
		}

		return recordSupplier(ctx, supplier, "DELETE", before, actor)
	})
}

func lockSupplier(ctx context.Context, id uuid.UUID) (models.Supplier, error) {
	return model.Query[models.Supplier]().WhereNull("deleted_at").LockForUpdate().Find(ctx, id)
}

func recordSupplier(ctx context.Context, supplier models.Supplier, action string, before map[string]any, actor *models.User) error {
	after, err := fields(supplier)
	if err != nil {
		return err
	}

	changed := models.TextArray{}
	for _, name := range slices.Sorted(maps.Keys(after)) {
		bookkeeping := name == "updated_at" || name == "updated_by"
		if before != nil && !bookkeeping && before[name] != after[name] {
			changed = append(changed, name)
		}
	}

	latest, err := db.SelectOne[int32](db.Writer(ctx),
		"SELECT COALESCE(MAX(version), 0) FROM supplier_history WHERE supplier_id = ?", supplier.ID)
	if err != nil {
		return err
	}

	return model.Create(ctx, &models.SupplierHistory{
		SupplierID: supplier.ID, Version: latest + 1, Action: action,
		ChangedFields: changed, Snapshot: db.NewJSON[any](after), ActorName: &actor.FullName,
	})
}

func fields(supplier models.Supplier) (map[string]any, error) {
	encoded, err := json.Marshal(supplier)
	if err != nil {
		return nil, err
	}

	var decoded map[string]any

	return decoded, json.Unmarshal(encoded, &decoded)
}
