package services

import (
	"context"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// VisitInput holds the fields of a visit that its salesperson fills in.
type VisitInput struct {
	VisitDate      date.Date
	CompanyID      *uuid.UUID
	Institution    *string
	WorkUnit       *string
	EntityName     *string
	City           *string
	KLPD           *string
	RingStatus     *string
	PICName        *string
	PICPhone       *string
	PICPosition    *string
	PICRole        *string
	VisitStatus    *string
	MarketStatus   *string
	ActivityStatus *string
	Description    *string
	FollowUp       *string
	RescheduleDate *date.Date
	RescheduleNote *string
}

// CreateVisit records a visit for the salesperson, numbering it within its month.
func CreateVisit(ctx context.Context, sales *models.User, input VisitInput) (models.Visit, error) {
	visit := models.Visit{UserID: &sales.ID, SalesName: &sales.FullName}

	return visit, db.Transaction(ctx, func(ctx context.Context) error {
		if err := fillVisit(ctx, &visit, input); err != nil {
			return err
		}
		if err := numberVisit(ctx, &visit); err != nil {
			return err
		}

		return model.Create(ctx, &visit)
	})
}

// UpdateVisit saves the changes and, when the contact person changed, records who changed it.
func UpdateVisit(ctx context.Context, actor *models.User, visit *models.Visit, input VisitInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		before := contactOf(*visit)
		month := visit.VisitDate

		if err := fillVisit(ctx, visit, input); err != nil {
			return err
		}
		if month == nil || visit.VisitDate.Format("2006-01") != month.Format("2006-01") {
			if err := numberVisit(ctx, visit); err != nil {
				return err
			}
		}
		now := date.Now(ctx)
		visit.UpdatedAt, visit.UpdatedBy, visit.UpdatedByName = &now, &actor.ID, &actor.FullName
		if err := model.Save(ctx, visit); err != nil {
			return err
		}

		return recordContactChange(ctx, actor, *visit, before)
	})
}

func fillVisit(ctx context.Context, visit *models.Visit, input VisitInput) error {
	if input.CompanyID != nil {
		exists, err := model.Query[models.Company]().Where("id", "=", *input.CompanyID).Exists(ctx)
		if err != nil {
			return err
		}
		if !exists {
			return invalid("company_id", "Instansi tidak ditemukan.")
		}
	}

	visit.VisitDate = &input.VisitDate
	visit.CompanyID = input.CompanyID
	visit.Institution, visit.WorkUnit, visit.EntityName = input.Institution, input.WorkUnit, input.EntityName
	visit.City, visit.KLPD, visit.RingStatus = input.City, input.KLPD, input.RingStatus
	visit.PICName, visit.PICPhone, visit.PICPosition, visit.PICRole = input.PICName, input.PICPhone, input.PICPosition, input.PICRole
	visit.VisitStatus, visit.MarketStatus, visit.ActivityStatus = input.VisitStatus, input.MarketStatus, input.ActivityStatus
	visit.Description, visit.FollowUp = input.Description, input.FollowUp
	visit.RescheduleDate, visit.RescheduleNote = input.RescheduleDate, input.RescheduleNote

	return nil
}

// numberVisit gives the visit its place among the salesperson's visits of that month.
func numberVisit(ctx context.Context, visit *models.Visit) error {
	key := "visit:" + visit.UserID.String() + ":" + visit.VisitDate.Format("2006-01")
	if _, err := db.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext(?))", key); err != nil {
		return err
	}

	earlier, err := model.Query[models.Visit]().
		Where("user_id", "=", visit.UserID).
		WhereRaw("date_trunc('month', visit_date) = date_trunc('month', ?::date)", visit.VisitDate).
		WhereRaw("id <> ?", visit.ID).
		Count(ctx)
	if err != nil {
		return err
	}
	number := int32(earlier + 1)
	visit.VisitNumberInMonth = &number

	return nil
}

type contact struct {
	Name     string `json:"name"`
	Phone    string `json:"phone"`
	Position string `json:"position"`
	Role     string `json:"role"`
}

func contactOf(visit models.Visit) contact {
	text := func(value *string) string {
		if value == nil {
			return ""
		}

		return *value
	}

	return contact{text(visit.PICName), text(visit.PICPhone), text(visit.PICPosition), text(visit.PICRole)}
}

func recordContactChange(ctx context.Context, actor *models.User, visit models.Visit, before contact) error {
	after := contactOf(visit)
	if before == after {
		return nil
	}

	type change struct {
		Field    string `json:"field"`
		OldValue string `json:"oldValue"`
		NewValue string `json:"newValue"`
	}
	var changes []change
	for _, field := range []struct{ name, old, new string }{
		{"pic_name", before.Name, after.Name}, {"pic_phone", before.Phone, after.Phone},
		{"pic_position", before.Position, after.Position}, {"pic_role", before.Role, after.Role},
	} {
		if field.old != field.new {
			changes = append(changes, change{field.name, field.old, field.new})
		}
	}

	return model.Create(ctx, &models.VisitPICChange{
		VisitID: visit.ID, ChangedAt: date.Now(ctx), ChangedBy: &actor.ID,
		ChangedByName: &actor.FullName, ChangedByRole: new(string(actor.Role)),
		PreviousPIC: new(db.NewJSON[any](before)), NewPIC: new(db.NewJSON[any](after)),
		Changes: db.NewJSON[any](changes),
	})
}
