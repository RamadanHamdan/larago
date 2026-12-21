package feature_test

import (
	"net/http"
	"net/url"
	"testing"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func visitForm(overrides url.Values) url.Values {
	form := url.Values{
		"visit_date": {"2026-12-10"}, "institution": {"Dinas Pendidikan"}, "work_unit": {"Bidang Sarpras"},
		"city": {"Bandung"}, "pic_name": {"Pak Budi"}, "pic_phone": {"0811111"}, "visit_status": {"Visit"},
	}
	for key, value := range overrides {
		form[key] = value
	}

	return form
}

func userWith(client *laraveltest.Client, role models.Role) models.User {
	return client.Create(factories.User, func(user *models.User) { user.Role = role })
}

func visitsOf(t *testing.T, client *laraveltest.Client, owner models.User) []models.Visit {
	t.Helper()
	visits, err := model.Query[models.Visit]().Where("user_id", "=", owner.ID).OrderBy("visit_date").OrderBy("created_at").Get(client.Context())
	must(t, err)

	return visits
}

func TestSalesRecordVisitsInTheirOwnName(t *testing.T) {
	client, sales := actingAs(t, models.RoleSales)
	other := userWith(client, models.RoleSales)

	client.Get("/visits/create").AssertOK().AssertInertia("Visits/Create")
	client.Post("/visits", visitForm(url.Values{"user_id": {other.ID.String()}, "sales_name": {"Orang Lain"}})).AssertRedirect("/visits")
	client.Post("/visits", visitForm(nil)).AssertRedirect("/visits")
	client.Post("/visits", visitForm(url.Values{"visit_date": {"2027-01-05"}})).AssertRedirect("/visits")

	visits := visitsOf(t, client, sales)
	if len(visits) != 3 || len(visitsOf(t, client, other)) != 0 {
		t.Fatalf("visits = %d, want 3 in the salesperson's name", len(visits))
	}
	numbers := []int32{*visits[0].VisitNumberInMonth, *visits[1].VisitNumberInMonth, *visits[2].VisitNumberInMonth}
	if numbers[0] != 1 || numbers[1] != 2 || numbers[2] != 1 || *visits[0].SalesName != sales.FullName {
		t.Errorf("numbers in month = %v, sales name %q", numbers, *visits[0].SalesName)
	}
}

func TestEachRoleSeesTheRightVisits(t *testing.T) {
	client := tests.New(t)
	leader, member, outsider := userWith(client, models.RoleLeaderSales), userWith(client, models.RoleSales), userWith(client, models.RoleSales)
	team := models.Team{Name: "Tim A", LeaderID: leader.ID}
	must(t, model.Create(client.Context(), &team))
	must(t, db.Table("team_members").Insert(client.Context(), db.Values{"team_id": team.ID, "user_id": member.ID}))

	for _, owner := range []models.User{member, outsider} {
		must(t, model.Create(client.Context(), &models.Visit{UserID: &owner.ID, SalesName: &owner.FullName}))
	}
	own := models.Visit{UserID: &leader.ID, SalesName: &leader.FullName}
	must(t, model.Create(client.Context(), &own))

	for _, test := range map[string]struct {
		user models.User
		want int
	}{
		"member":    {member, 1},
		"outsider":  {outsider, 1},
		"leader":    {leader, 2},
		"admin":     {userWith(client, models.RoleAdmin), 3},
		"adminSale": {userWith(client, models.RoleAdminSales), 3},
	} {
		client.ActingAs(&test.user).Get("/visits").AssertOK().AssertProp("visits.total", test.want)
	}

	client.ActingAs(new(userWith(client, models.RoleTelemarketing))).Get("/visits").AssertStatus(http.StatusForbidden)
	tests.New(t).Get("/visits").AssertRedirect("/login")
}

func TestOnlySalesCreateVisits(t *testing.T) {
	for _, role := range []models.Role{models.RoleLeaderSales, models.RoleAdmin, models.RoleSuperadmin} {
		client, _ := actingAs(t, role)

		client.Get("/visits/create").AssertStatus(http.StatusForbidden)
		client.Post("/visits", visitForm(nil)).AssertStatus(http.StatusForbidden)
		client.AssertDatabaseCount("visits", 0)
	}
}

func TestVisitsAreChangedOnlyByTheirOwnerOrASuperadmin(t *testing.T) {
	client := tests.New(t)
	owner, stranger := userWith(client, models.RoleSales), userWith(client, models.RoleSales)
	leader, superadmin := userWith(client, models.RoleLeaderSales), userWith(client, models.RoleSuperadmin)
	team := models.Team{Name: "Tim A", LeaderID: leader.ID}
	must(t, model.Create(client.Context(), &team))
	must(t, db.Table("team_members").Insert(client.Context(), db.Values{"team_id": team.ID, "user_id": owner.ID}))

	visit := models.Visit{UserID: &owner.ID, SalesName: &owner.FullName}
	must(t, model.Create(client.Context(), &visit))
	path := "/visits/" + visit.ID.String()

	for _, test := range map[string]struct {
		user   models.User
		status int
	}{"stranger": {stranger, http.StatusNotFound}, "leader": {leader, http.StatusForbidden}} {
		as := client.ActingAs(&test.user)
		as.Get(path + "/edit").AssertStatus(test.status)
		as.Put(path, visitForm(nil)).AssertStatus(test.status)
		as.Delete(path).AssertStatus(test.status)
	}
	client.AssertDatabaseCount("visits", 1)

	client.ActingAs(&owner).Get(path + "/edit").AssertOK().AssertInertia("Visits/Edit")
	client.ActingAs(&owner).Put(path, visitForm(url.Values{"city": {"Cimahi"}})).AssertRedirect("/visits")
	client.ActingAs(&superadmin).Delete(path).AssertRedirect("/visits")
	client.AssertDatabaseCount("visits", 0)
	client.ActingAs(&owner).Get("/visits/not-a-uuid/edit").AssertStatus(http.StatusNotFound)
}

func TestUpdatingAVisitKeepsItsAuditTrail(t *testing.T) {
	client, sales := actingAs(t, models.RoleSales)
	client.Post("/visits", visitForm(nil)).AssertRedirect("/visits")
	visit := visitsOf(t, client, sales)[0]
	path := "/visits/" + visit.ID.String()

	client.Put(path, visitForm(url.Values{"city": {"Cimahi"}})).AssertRedirect("/visits")
	client.AssertDatabaseCount("visit_pic_changes", 0)

	client.Put(path, visitForm(url.Values{"pic_phone": {"0822222"}, "pic_name": {"Bu Rina"}})).AssertRedirect("/visits")
	client.AssertDatabaseCount("visit_pic_changes", 1)

	stored := visitsOf(t, client, sales)[0]
	if *stored.UpdatedBy != sales.ID || *stored.UpdatedByName != sales.FullName || *stored.PICPhone != "0822222" {
		t.Errorf("stored = %+v", stored)
	}

	// Moving a visit to another month renumbers it there.
	client.Post("/visits", visitForm(url.Values{"visit_date": {"2027-02-01"}})).AssertRedirect("/visits")
	client.Put(path, visitForm(url.Values{"visit_date": {"2027-02-20"}})).AssertRedirect("/visits")
	for _, visit := range visitsOf(t, client, sales) {
		if visit.VisitDate.String() == "2027-02-20" && *visit.VisitNumberInMonth != 2 {
			t.Errorf("number in month = %d, want 2", *visit.VisitNumberInMonth)
		}
	}
}

func TestVisitFormIsValidatedInIndonesian(t *testing.T) {
	client, _ := actingAs(t, models.RoleSales)
	form := client.From("/visits/create")

	form.Post("/visits", visitForm(url.Values{"visit_date": {""}})).AssertInvalidMessage("visit_date", "Tanggal kunjungan wajib diisi.")
	form.Post("/visits", visitForm(url.Values{"visit_date": {"besok"}})).AssertInvalid("visit_date")
	form.Post("/visits", visitForm(url.Values{"city": {string(make([]byte, 101))}})).AssertInvalid("city")
	form.Post("/visits", visitForm(url.Values{"company_id": {uuid.NewV7().String()}})).
		AssertInvalidMessage("company_id", "Instansi tidak ditemukan.")
	client.AssertDatabaseCount("visits", 0)
}

func TestVisitsAreFilteredBySearchAndDate(t *testing.T) {
	client, _ := actingAs(t, models.RoleSales)
	client.Post("/visits", visitForm(url.Values{"visit_date": {"2026-11-01"}, "institution": {"Dinas 100%"}}))
	client.Post("/visits", visitForm(url.Values{"visit_date": {"2026-12-01"}, "institution": {"Dinas Kesehatan"}}))
	client.Post("/visits", visitForm(url.Values{"visit_date": {"2026-12-15"}, "institution": {"Dinas Kesehatan"}}))

	for query, want := range map[string]int{
		"": 3, "?q=kesehatan": 2, "?q=100%25": 1, "?q=%25": 1, "?q=Dinas+_": 0,
		"?from=2026-12-01": 2, "?to=2026-11-30": 1, "?from=2026-12-02&to=2026-12-31": 1, "?q=Sari": 0,
	} {
		client.Get("/visits"+query).AssertProp("visits.total", want)
	}
}

func TestCompanyLookupFindsRegisteredInstitutions(t *testing.T) {
	client, _ := actingAs(t, models.RoleSales)
	for _, name := range []string{"Dinas Pendidikan", "Dinas 100% Sehat", "Biro Umum"} {
		must(t, model.Create(client.Context(), &models.Company{Institution: &name}))
	}

	client.Get("/companies/lookup?q=pendidikan").AssertOK().AssertSee("Dinas Pendidikan").AssertDontSee("Biro Umum")
	client.Get("/companies/lookup?q=100%25").AssertSee("Dinas 100% Sehat").AssertDontSee("Dinas Pendidikan")
	client.Get("/companies/lookup?q=%25%25").AssertDontSee("Dinas Pendidikan")
	client.Get("/companies/lookup?q=d").AssertOK().AssertDontSee("Dinas")

	telemarketing, _ := actingAs(t, models.RoleTelemarketing)
	telemarketing.Get("/companies/lookup?q=dinas").AssertStatus(http.StatusForbidden)
}
