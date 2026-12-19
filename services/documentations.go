package services

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// SubmitDocumentation archives the active version of a contract's documentation
// and stores the submission as the next one.
func SubmitDocumentation(ctx context.Context, documentation *models.ProjectDocumentation, items []models.ProjectDocumentationItem, actor *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		number := documentation.ContractNumber
		// A first submission has no row to lock, so lock the contract number itself.
		if _, err := db.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext(?))", "documentation:"+number); err != nil {
			return err
		}

		latest, err := db.SelectOne[int32](db.Writer(ctx),
			"SELECT COALESCE(MAX(version), 0) FROM project_documentations WHERE contract_number = ?", number)
		if err != nil {
			return err
		}

		_, err = model.Query[models.ProjectDocumentation]().
			Where("contract_number", "=", number).Where("archived", "=", false).
			Update(ctx, db.Values{"archived": true, "archived_at": date.Now(ctx), "archived_by": actor.FullName})
		if err != nil {
			return err
		}

		documentation.Version = latest + 1
		documentation.Archived = false
		if err := model.Create(ctx, documentation); err != nil {
			return err
		}

		for i := range items {
			items[i].DocumentationID = documentation.ID
			if err := model.Create(ctx, &items[i]); err != nil {
				return err
			}
		}

		return nil
	})
}
