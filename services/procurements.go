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
	procurementCancelled = "BATAL"
	maxImportedItems     = 200
)

// changeProcurement runs change on an open project, provided the caller saw its latest version.
func changeProcurement(
	ctx context.Context,
	id uuid.UUID,
	version int32,
	actor *models.User,
	change func(ctx context.Context, procurement models.Procurement) error,
) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		updated, err := db.Exec(ctx,
			"UPDATE procurements SET version = version + 1, updated_at = ?, updated_by = ? WHERE id = ? AND version = ?",
			date.Now(ctx), actor.FullName, id, version)
		if err != nil {
			return err
		}
		rows, err := updated.RowsAffected()
		if err != nil {
			return err
		}
		if rows == 0 {
			return conflict("Data proyek sudah diubah pengguna lain. Muat ulang lalu coba lagi.")
		}

		procurement, err := model.Find[models.Procurement](ctx, id)
		if err != nil {
			return err
		}
		if procurement.Status == procurementCancelled {
			return conflict("Proyek berstatus BATAL tidak bisa diubah.")
		}

		return change(ctx, procurement)
	})
}

func recordProcurement(ctx context.Context, history models.ProcurementHistory, actor *models.User) error {
	history.ActorName = &actor.FullName

	return model.Create(ctx, &history)
}

func procurementItem(ctx context.Context, procurementID, itemID uuid.UUID) (models.ProcurementItem, error) {
	return model.Query[models.ProcurementItem]().Where("procurement_id", "=", procurementID).Find(ctx, itemID)
}

// SetReferenceBuyPrice requires a reason once a price already exists.
func SetReferenceBuyPrice(ctx context.Context, procurementID uuid.UUID, version int32, itemID uuid.UUID, price numeric.Decimal, reason string, actor *models.User) error {
	if price.Sign() <= 0 {
		return invalid("reference_buy_price", "Harga beli referensi harus lebih dari 0.")
	}

	return changeProcurement(ctx, procurementID, version, actor, func(ctx context.Context, _ models.Procurement) error {
		item, err := procurementItem(ctx, procurementID, itemID)
		if err != nil {
			return err
		}

		history := models.ProcurementHistory{
			ProcurementID: procurementID,
			Kind:          "HARGA_BELI",
			ItemName:      &item.Name,
			NewValue:      new(price.String()),
		}
		if old := item.ReferenceBuyPrice; old != nil {
			if old.Equal(price) {
				return nil
			}
			if reason == "" {
				return invalid("reason", "Alasan wajib diisi untuk mengubah harga beli.")
			}
			history.OldValue = new(old.String())
			history.Note = &reason
		}
		if err := model.Update(ctx, &item, db.Values{"reference_buy_price": price}); err != nil {
			return err
		}

		return recordProcurement(ctx, history, actor)
	})
}

// SetProcurementContract is allowed before the project reaches DEAL.
func SetProcurementContract(ctx context.Context, procurementID uuid.UUID, version int32, number string, signedOn date.Date, actor *models.User) error {
	return changeProcurement(ctx, procurementID, version, actor, func(ctx context.Context, procurement models.Procurement) error {
		old := procurement.ContractNumber
		err := model.Update(ctx, &procurement, db.Values{"contract_number": number, "contract_date": signedOn})
		if err != nil {
			return err
		}

		return recordProcurement(ctx, models.ProcurementHistory{
			ProcurementID: procurementID, Kind: "KONTRAK", OldValue: old, NewValue: &number,
		}, actor)
	})
}

// ImportQuotationItems fills an empty project with the priced items of its SPH.
func ImportQuotationItems(ctx context.Context, procurementID uuid.UUID, version int32, actor *models.User) error {
	return changeProcurement(ctx, procurementID, version, actor, func(ctx context.Context, procurement models.Procurement) error {
		exists, err := model.Query[models.ProcurementItem]().Where("procurement_id", "=", procurementID).Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			return conflict("Proyek sudah memiliki barang.")
		}
		if procurement.SPHNumber == nil {
			return invalid("sph_number", "Proyek belum memiliki nomor SPH.")
		}

		quotation, err := model.Query[models.Quotation]().Where("number", "=", *procurement.SPHNumber).First(ctx)
		if err != nil {
			return err
		}
		items, err := quotationItems(ctx, quotation)
		if err != nil {
			return err
		}
		if len(items) == 0 {
			return invalid("sph_number", "SPH tidak memiliki barang berharga.")
		}
		if len(items) > maxImportedItems {
			return invalid("sph_number", "SPH memiliki lebih dari 200 barang.")
		}

		for i := range items {
			items[i].ProcurementID = procurementID
			items[i].Position = int32(i + 1)
			if err := model.Create(ctx, &items[i]); err != nil {
				return err
			}
		}

		return nil
	})
}

func quotationItems(ctx context.Context, quotation models.Quotation) ([]models.ProcurementItem, error) {
	if _, ok := quotation.SalesCompany(); ok {
		return salesProposalItems(ctx, quotation.RequestID)
	}

	return eprocItems(ctx, quotation.RequestID, quotation.Company)
}

func salesProposalItems(ctx context.Context, requestID uuid.UUID) ([]models.ProcurementItem, error) {
	source, err := model.Query[models.SalesProposalItem]().
		Where("request_id", "=", requestID).
		WhereRaw("option_type IS DISTINCT FROM 'alternatif'").
		WhereRaw("price > 0").
		OrderBy("position").Get(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]models.ProcurementItem, len(source))
	for i, item := range source {
		items[i] = models.ProcurementItem{
			ItemKey: item.ItemKey, Name: item.Name, Specification: item.Specification,
			Qty: item.Qty, Unit: item.UOM, SellPrice: item.Price,
		}
	}

	return items, nil
}

func eprocItems(ctx context.Context, requestID uuid.UUID, company string) ([]models.ProcurementItem, error) {
	source, err := model.Query[models.EprocItem]().
		Where("request_id", "=", requestID).
		Where("admin_company", "=", company).
		WhereRaw("offer_price > 0").
		OrderBy("position").Get(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]models.ProcurementItem, len(source))
	for i, item := range source {
		items[i] = models.ProcurementItem{
			ItemKey: item.ItemKey, Name: item.DisplayName(), Specification: item.Specification,
			Qty: item.Qty, SellPrice: item.OfferPrice,
		}
	}

	return items, nil
}
