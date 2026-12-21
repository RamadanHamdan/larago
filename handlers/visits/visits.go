package visits

import (
	"net/http"
	"strings"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// VisitForm has the same fields as services.VisitInput, so it converts directly.
type VisitForm struct {
	VisitDate      date.Date  `json:"visit_date"`
	CompanyID      *uuid.UUID `json:"company_id"`
	Institution    *string    `json:"institution"`
	WorkUnit       *string    `json:"work_unit"`
	EntityName     *string    `json:"entity_name"`
	City           *string    `json:"city"`
	KLPD           *string    `json:"klpd"`
	RingStatus     *string    `json:"ring_status"`
	PICName        *string    `json:"pic_name"`
	PICPhone       *string    `json:"pic_phone"`
	PICPosition    *string    `json:"pic_position"`
	PICRole        *string    `json:"pic_role"`
	VisitStatus    *string    `json:"visit_status"`
	MarketStatus   *string    `json:"market_status"`
	ActivityStatus *string    `json:"activity_status"`
	Description    *string    `json:"description"`
	FollowUp       *string    `json:"follow_up"`
	RescheduleDate *date.Date `json:"reschedule_date"`
	RescheduleNote *string    `json:"reschedule_note"`
}

func limit(n int) rule.Check {
	return rule.Max(n).Message(":Attribute maksimal :max karakter.")
}

func (f *VisitForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.VisitDate, rule.Required.Message(":Attribute wajib diisi.")).
			Label("tanggal kunjungan").Invalid("Tanggal kunjungan tidak valid."),
		rule.Field(&f.RescheduleDate).Label("tanggal jadwal ulang").Invalid("Tanggal jadwal ulang tidak valid."),
		rule.Field(&f.Institution, limit(255)).Label("instansi"),
		rule.Field(&f.WorkUnit, limit(255)).Label("satuan kerja"),
		rule.Field(&f.EntityName, limit(255)).Label("nama entitas"),
		rule.Field(&f.City, limit(100)).Label("kota"),
		rule.Field(&f.KLPD, limit(255)).Label("KLPD"),
		rule.Field(&f.RingStatus, limit(50)).Label("status ring"),
		rule.Field(&f.PICName, limit(255)).Label("nama PIC"),
		rule.Field(&f.PICPhone, limit(30)).Label("telepon PIC"),
		rule.Field(&f.PICPosition, limit(255)).Label("jabatan PIC"),
		rule.Field(&f.PICRole, limit(255)).Label("peran PIC"),
		rule.Field(&f.VisitStatus, limit(100)).Label("status kunjungan"),
		rule.Field(&f.MarketStatus, limit(100)).Label("status pasar"),
		rule.Field(&f.ActivityStatus, limit(100)).Label("status aktivitas"),
		rule.Field(&f.Description, limit(5000)).Label("deskripsi"),
		rule.Field(&f.FollowUp, limit(5000)).Label("tindak lanjut"),
		rule.Field(&f.RescheduleNote, limit(1000)).Label("catatan jadwal ulang"),
	)
}

type Filters struct {
	Q    string     `json:"q"`
	From *date.Date `json:"from"`
	To   *date.Date `json:"to"`
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := auth.Authorize(r, models.ViewAnyVisit()); err != nil {
		return web.Fail(err)
	}
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	pattern := "%" + likeEscaper.Replace(filters.Q) + "%"
	visits, err := model.Query[models.Visit]().
		Scope(models.VisibleVisits(user)).
		When(filters.Q != "", func(q *model.Builder[models.Visit]) *model.Builder[models.Visit] {
			return q.WhereRaw("(institution ILIKE ? OR work_unit ILIKE ? OR entity_name ILIKE ? OR sales_name ILIKE ?)",
				pattern, pattern, pattern, pattern)
		}).
		When(filters.From != nil, func(q *model.Builder[models.Visit]) *model.Builder[models.Visit] {
			return q.Where("visit_date", ">=", filters.From)
		}).
		When(filters.To != nil, func(q *model.Builder[models.Visit]) *model.Builder[models.Visit] {
			return q.Where("visit_date", "<=", filters.To)
		}).
		OrderByDesc("visit_date").OrderByDesc("created_at").OrderBy("id").
		Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	editable := []uuid.UUID{}
	for _, visit := range visits.Items() {
		if auth.Authorize(r, models.ChangeVisit(&visit)) == nil {
			editable = append(editable, visit.ID)
		}
	}

	return inertia.Render("Visits/Index", inertia.Props{
		"visits":    visits.WithQueryString(),
		"filters":   filters,
		"editable":  editable,
		"canCreate": auth.Authorize(r, models.CreateVisit()) == nil,
		"showSales": user.Role != models.RoleSales,
	})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.CreateVisit()); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Visits/Create", inertia.Props{"today": date.Today(r).String()})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.CreateVisit()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[VisitForm]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := services.CreateVisit(r, models.CurrentUser(r), services.VisitInput(form)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Kunjungan berhasil dicatat.")

	return web.RedirectRoute("visits.index")
}

func Edit(r *web.Request) *web.Response {
	visit, err := changeable(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Visits/Edit", inertia.Props{"visit": visit})
}

func Update(r *web.Request) *web.Response {
	visit, err := changeable(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[VisitForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := services.UpdateVisit(r, models.CurrentUser(r), &visit, services.VisitInput(form)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Kunjungan berhasil diperbarui.")

	return web.RedirectRoute("visits.index")
}

func Destroy(r *web.Request) *web.Response {
	visit, err := changeable(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &visit); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Kunjungan dihapus.")

	return web.RedirectRoute("visits.index")
}

// changeable finds a visit the user may see (404 otherwise) and may change (403 otherwise).
func changeable(r *web.Request) (models.Visit, error) {
	user := models.CurrentUser(r)
	if err := auth.Authorize(r, models.ViewAnyVisit()); err != nil {
		return models.Visit{}, err
	}
	id, err := uuid.Parse(r.PathValue("visit"))
	if err != nil {
		return models.Visit{}, &web.Error{Status: http.StatusNotFound}
	}

	visit, err := model.Query[models.Visit]().Scope(models.VisibleVisits(user)).Find(r, id)
	if err != nil {
		return visit, err
	}

	return visit, auth.Authorize(r, models.ChangeVisit(&visit))
}
