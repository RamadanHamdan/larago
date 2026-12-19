package services

import (
	"context"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// IssueQuotation returns the SPH number of a request and company, issuing one
// only when there is none. format turns a fresh sequence into the printed number.
func IssueQuotation(
	ctx context.Context,
	requestID uuid.UUID,
	company string,
	issuer *models.User,
	format func(seq int64, issuedAt time.Time) string,
) (models.Quotation, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Quotation, error) {
		// Locking the request makes concurrent calls wait and then find the number.
		if _, err := model.Query[models.EprocRequest]().LockForUpdate().Find(ctx, requestID); err != nil {
			return models.Quotation{}, err
		}

		existing, err := model.Query[models.Quotation]().
			Where("request_id", "=", requestID).Where("company", "=", company).First(ctx)
		if !db.IsNotFound(err) {
			return existing, err
		}

		seq, err := NextSequence(ctx, CounterSPHQuotation)
		if err != nil {
			return models.Quotation{}, err
		}
		issuedAt := date.Now(ctx)
		quotation := models.Quotation{
			RequestID: requestID,
			Company:   company,
			Seq:       seq,
			Number:    format(seq, issuedAt),
			IssuedAt:  issuedAt,
			IssuedBy:  &issuer.ID,
		}

		return quotation, model.Create(ctx, &quotation)
	})
}

// ApproveQuotation releases an SPH. A repeated approval keeps the first one.
func ApproveQuotation(ctx context.Context, id uuid.UUID, leader *models.User) error {
	_, err := model.Query[models.Quotation]().
		Where("id", "=", id).WhereNull("leader_approved_at").
		Update(ctx, db.Values{
			"leader_approved_by":   leader.ID,
			"leader_approved_name": leader.FullName,
			"leader_approved_at":   date.Now(ctx),
		})

	return err
}
