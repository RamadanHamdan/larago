package companies

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

type Search struct {
	Q string `json:"q"`
}

// Lookup returns a few registered institutions matching the text, for the visit form.
func Lookup(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ViewAnyVisit()); err != nil {
		return web.Fail(err)
	}
	search, err := r.Query[Search]()
	if err != nil {
		return web.Fail(err)
	}
	text := strings.TrimSpace(search.Q)
	if len([]rune(text)) < 2 {
		return web.JSON([]models.Company{})
	}

	pattern := "%" + likeEscaper.Replace(text) + "%"
	companies, err := model.Query[models.Company]().
		WhereRaw("(institution ILIKE ? OR work_unit ILIKE ?)", pattern, pattern).
		OrderBy("institution").OrderBy("work_unit").OrderBy("id").
		Limit(10).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(companies)
}
