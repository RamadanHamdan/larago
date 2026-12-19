package services

import (
	"context"
	"fmt"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ChangeEprocStatus applies a legal status transition and records it.
func ChangeEprocStatus(ctx context.Context, requestID uuid.UUID, next models.EprocStatus, actor *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		request, err := model.Query[models.EprocRequest]().LockForUpdate().Find(ctx, requestID)
		if err != nil {
			return err
		}

		current := models.CurrentEprocStatus(request.Status)
		if !current.CanBecome(next) {
			return conflict(fmt.Sprintf("Status tidak bisa diubah dari %s ke %s.", current, next))
		}

		now := date.Now(ctx)
		values := db.Values{"status": next}
		if next == models.EprocDrafting && request.DraftingStartedAt == nil {
			values["drafting_started_at"] = now
		}
		if next == models.EprocDone || next == models.EprocCancel {
			values["resolved_at"] = now
		}
		if err := model.Update(ctx, &request, values); err != nil {
			return err
		}

		return model.Create(ctx, &models.EprocHistory{
			RequestID: requestID,
			Action:    fmt.Sprintf("Status %s → %s", current, next),
			ActorName: &actor.FullName,
		})
	})
}
