package services

import (
	"context"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

const (
	onlyProcurementProposes = "Hanya Admin Procurement atau Superadmin yang boleh mengajukan."
	onlyLeadersDecide       = "Hanya Leader Specialist atau Superadmin yang boleh memutuskan."
)

// RequestSpecialPrice asks for a special price from the supplier.
func RequestSpecialPrice(ctx context.Context, procurementID uuid.UUID, version int32, itemID uuid.UUID, price numeric.Decimal, reason string, actor *models.User) (models.PriceRequest, error) {
	var request models.PriceRequest
	if !actor.CanProposeProcurement() {
		return request, forbidden(onlyProcurementProposes)
	}
	if price.Sign() <= 0 {
		return request, invalid("requested_price", "Harga yang diajukan harus lebih dari 0.")
	}

	err := changeProcurement(ctx, procurementID, version, actor, func(ctx context.Context, _ models.Procurement) error {
		item, err := procurementItem(ctx, procurementID, itemID)
		if err != nil {
			return err
		}

		request = models.PriceRequest{
			ProcurementID: procurementID, RequestKey: uuid.NewV7().String(), ItemID: itemID,
			RequestedPrice: price, Reason: &reason, Target: new("SUPPLIER"), CreatedBy: &actor.FullName,
		}
		if err := model.Create(ctx, &request); err != nil {
			return err
		}

		return recordProcurement(ctx, models.ProcurementHistory{
			ProcurementID: procurementID, Kind: "HARGA_KHUSUS", ItemName: &item.Name,
			NewValue: new(price.String()), Note: &reason,
		}, actor)
	})

	return request, err
}

func DecidePriceRequest(ctx context.Context, requestID uuid.UUID, version int32, approve bool, note string, actor *models.User) error {
	if !actor.CanDecideProcurement() {
		return forbidden(onlyLeadersDecide)
	}

	request, err := model.Find[models.PriceRequest](ctx, requestID)
	if err != nil {
		return err
	}

	return changeProcurement(ctx, request.ProcurementID, version, actor, func(ctx context.Context, _ models.Procurement) error {
		if err := model.Refresh(ctx, &request); err != nil {
			return err
		}
		if request.Status != "PENDING" {
			return conflict("Permintaan harga sudah diputuskan.")
		}
		if approve && request.Target == nil {
			return conflict("Permintaan harga dari data lama tidak bisa disetujui.")
		}

		status := "REJECTED"
		if approve {
			status = "APPROVED"
		}
		err := model.Update(ctx, &request, db.Values{
			"status": status, "decided_at": date.Now(ctx), "decided_by": actor.FullName, "decision_note": note,
		})
		if err != nil {
			return err
		}

		return recordProcurement(ctx, models.ProcurementHistory{
			ProcurementID: request.ProcurementID, Kind: "HARGA_KHUSUS", NewValue: &status, Note: &note,
		}, actor)
	})
}

const (
	requisitionDraft     = "DRAFT"
	requisitionSubmitted = "MENUNGGU_PERSETUJUAN"
	requisitionApproved  = "DISETUJUI"
	requisitionRejected  = "DITOLAK"
	requisitionCancelled = "DIBATALKAN"
)

// CreateRequisition saves a draft purchase requisition with its items.
func CreateRequisition(ctx context.Context, version int32, requisition *models.PurchaseRequisition, items []models.PurchaseRequisitionItem, actor *models.User) error {
	if !actor.CanProposeProcurement() {
		return forbidden(onlyProcurementProposes)
	}
	if len(items) == 0 {
		return invalid("items", "PR harus memiliki minimal satu barang.")
	}

	return changeProcurement(ctx, requisition.ProcurementID, version, actor, func(ctx context.Context, _ models.Procurement) error {
		requisition.Status = requisitionDraft
		requisition.CreatedBy = &actor.FullName
		if err := model.Create(ctx, requisition); err != nil {
			if db.IsUniqueViolation(err) {
				return invalid("pr_number", "Nomor PR sudah dipakai di proyek ini.")
			}

			return err
		}

		for i := range items {
			items[i].RequisitionID = requisition.ID
			if err := model.Create(ctx, &items[i]); err != nil {
				return err
			}
		}

		return recordRequisition(ctx, *requisition, requisitionDraft, "", actor)
	})
}

func SubmitRequisition(ctx context.Context, id uuid.UUID, version int32, actor *models.User) error {
	if !actor.CanProposeProcurement() {
		return forbidden(onlyProcurementProposes)
	}

	return moveRequisition(ctx, id, version, requisitionSubmitted, "", actor, db.Values{"submitted_at": date.Now(ctx)}, requisitionDraft)
}

func CancelRequisition(ctx context.Context, id uuid.UUID, version int32, actor *models.User) error {
	if !actor.CanProposeProcurement() {
		return forbidden(onlyProcurementProposes)
	}

	return moveRequisition(ctx, id, version, requisitionCancelled, "", actor, db.Values{}, requisitionDraft, requisitionSubmitted)
}

func DecideRequisition(ctx context.Context, id uuid.UUID, version int32, approve bool, note string, actor *models.User) error {
	if !actor.CanDecideProcurement() {
		return forbidden(onlyLeadersDecide)
	}

	status := requisitionRejected
	if approve {
		status = requisitionApproved
	}
	values := db.Values{"decided_at": date.Now(ctx), "decided_by": actor.FullName, "decision_note": note}

	return moveRequisition(ctx, id, version, status, note, actor, values, requisitionSubmitted)
}

func moveRequisition(ctx context.Context, id uuid.UUID, version int32, to, note string, actor *models.User, values db.Values, from ...string) error {
	requisition, err := model.Find[models.PurchaseRequisition](ctx, id)
	if err != nil {
		return err
	}

	return changeProcurement(ctx, requisition.ProcurementID, version, actor, func(ctx context.Context, _ models.Procurement) error {
		values["status"] = to
		moved, err := model.Query[models.PurchaseRequisition]().
			Where("id", "=", id).WhereIn("status", from).Update(ctx, values)
		if err != nil {
			return err
		}
		if moved == 0 {
			return conflict("Status PR tidak mengizinkan tindakan ini.")
		}

		return recordRequisition(ctx, requisition, to, note, actor)
	})
}

func recordRequisition(ctx context.Context, requisition models.PurchaseRequisition, status, note string, actor *models.User) error {
	return recordProcurement(ctx, models.ProcurementHistory{
		ProcurementID: requisition.ProcurementID, Kind: "PR", ItemName: &requisition.PRNumber,
		NewValue: &status, Note: &note,
	}, actor)
}
