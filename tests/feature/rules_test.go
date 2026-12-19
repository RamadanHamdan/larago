package feature_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func assertStatus(t *testing.T, err error, status int) {
	t.Helper()
	if err == nil || web.StatusOf(err) != status {
		t.Errorf("error = %v, want status %d", err, status)
	}
}

func setup(t *testing.T) (context.Context, func(models.Role) *models.User) {
	client := tests.New(t)

	return client.Context(), func(role models.Role) *models.User {
		user := client.Create(factories.User, func(user *models.User) { user.Role = role })

		return &user
	}
}

// committed returns a context on its own connection pool, outside the test's
// transaction, so goroutines race each other as they would in production.
func committed(t *testing.T) context.Context {
	t.Helper()
	ctx := tests.New(t).Context()

	name, err := db.SelectOne[string](db.Writer(ctx), "SELECT current_database()")
	must(t, err)
	if !strings.Contains(name, "_test") {
		t.Fatalf("refusing to write outside a test database: %s", name)
	}
	target, err := url.Parse(config.From(ctx).Database.URL)
	must(t, err)
	target.Path = "/" + name

	conn, err := db.Open(db.Config{URL: target.String(), MaxConnections: 8}, postgres.Driver)
	must(t, err)
	ctx = conn.Context(ctx)
	t.Cleanup(func() {
		_, err := db.Exec(context.WithoutCancel(ctx), "TRUNCATE users, eproc_requests, counters, project_documentations CASCADE")
		must(t, err)
		must(t, conn.Close())
	})

	// Connect the whole pool first, or one goroutine finishes before the rest have dialed.
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			_, err := db.Exec(ctx, "SELECT pg_sleep(0.05)")
			if err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()

	return ctx
}

func newRequest(t *testing.T, ctx context.Context, number string) models.EprocRequest {
	t.Helper()
	request := models.EprocRequest{RequestNumber: number}
	must(t, model.Create(ctx, &request))

	return request
}

func printedNumber(seq int64, _ time.Time) string { return fmt.Sprintf("SPH-%d", seq) }

func TestEachRequestAndCompanyGetsOneSPHNumber(t *testing.T) {
	ctx := committed(t)
	user := func(role models.Role) *models.User {
		created, err := factories.User.Create(ctx, func(user *models.User) { user.Role = role })
		must(t, err)

		return &created
	}
	admin, leader := user(models.RoleAdmin), user(models.RoleLeaderSales)
	request := newRequest(t, ctx, "REQ-1")

	quotations := make([]models.Quotation, 8)
	errs := make([]error, len(quotations))
	var wg sync.WaitGroup
	for i := range quotations {
		wg.Go(func() {
			quotations[i], errs[i] = services.IssueQuotation(ctx, request.ID, "PT A", admin, printedNumber)
		})
	}
	wg.Wait()
	must(t, errors.Join(errs...))

	for _, quotation := range quotations {
		if quotation.Number != "SPH-1" {
			t.Fatalf("number = %s, want every call to return SPH-1", quotation.Number)
		}
	}
	other, err := services.IssueQuotation(ctx, request.ID, "sales:PT A", admin, printedNumber)
	must(t, err)
	if other.Number != "SPH-2" || other.Released() {
		t.Errorf("other company got %s, released %v", other.Number, other.Released())
	}

	must(t, services.ApproveQuotation(ctx, other.ID, leader))
	must(t, services.ApproveQuotation(ctx, other.ID, admin))
	must(t, model.Refresh(ctx, &other))
	if !other.Released() || *other.LeaderApprovedBy != leader.ID {
		t.Errorf("want the SPH released by the first approver, got %v", other.LeaderApprovedBy)
	}
}

func TestEprocStatusOnlyFollowsLegalTransitions(t *testing.T) {
	ctx, user := setup(t)
	admin := user(models.RoleAdmin)

	cases := []struct {
		from    string
		to      models.EprocStatus
		allowed bool
	}{
		{"", models.EprocDrafting, true},
		{"", models.EprocDone, false},
		{"Masuk", models.EprocHold, false},
		{"Proses", models.EprocDone, true},
		{"Hold", models.EprocDrafting, true},
		{"Done", models.EprocDrafting, false},
		{"Cancel", models.EprocDrafting, false},
	}
	for i, test := range cases {
		request := newRequest(t, ctx, fmt.Sprintf("REQ-%d", i))
		must(t, model.Update(ctx, &request, db.Values{"status": test.from}))

		err := services.ChangeEprocStatus(ctx, request.ID, test.to, admin)

		if test.allowed {
			must(t, err)
		} else {
			assertStatus(t, err, http.StatusConflict)
		}
	}

	history, err := model.Query[models.EprocHistory]().Count(ctx)
	must(t, err)
	if history != 3 {
		t.Errorf("history rows = %d, want one per allowed change", history)
	}
}

func TestSalesProposalsStayOutOfTheAdminQueue(t *testing.T) {
	ctx, _ := setup(t)
	newRequest(t, ctx, "REQ-ADMIN")
	proposal := newRequest(t, ctx, "REQ-SALES")
	must(t, model.Update(ctx, &proposal, db.Values{"source": models.SourceSalesProposal}))

	queue, err := model.Query[models.EprocRequest]().Scope(models.AdminQueue).Get(ctx)
	must(t, err)
	if len(queue) != 1 || queue[0].RequestNumber != "REQ-ADMIN" {
		t.Errorf("admin queue = %v", queue)
	}
}

func newProcurement(t *testing.T, ctx context.Context, sphNumber *string) models.Procurement {
	t.Helper()
	procurement := models.Procurement{Code: "PRC-" + uuid.NewV4().String(), Title: "Meja", SPHNumber: sphNumber}
	must(t, model.Create(ctx, &procurement))

	return procurement
}

func TestProcurementItemsComeFromTheSPHOnce(t *testing.T) {
	ctx, user := setup(t)
	actor := user(models.RoleAdminProcurement)
	money := func(s string) *numeric.Decimal { return new(numeric.MustParse(s)) }

	request := newRequest(t, ctx, "REQ-1")
	for key, item := range map[string]struct {
		company string
		price   *numeric.Decimal
	}{"mine": {"PT A", money("100")}, "unpriced": {"PT A", nil}, "theirs": {"PT B", money("100")}} {
		must(t, model.Create(ctx, &models.EprocItem{
			RequestID: request.ID, ItemKey: key, SubCategory: new("Meja"), Qty: numeric.MustParse("2"),
			AdminCompany: &item.company, OfferPrice: item.price,
		}))
	}
	must(t, db.Table("sales_proposals").Insert(ctx, db.Values{"request_id": request.ID, "company": "PT A"}))
	for key, option := range map[string]*string{"main": new("utama"), "plain": nil, "other": new("alternatif")} {
		must(t, model.Create(ctx, &models.SalesProposalItem{
			RequestID: request.ID, ItemKey: key, Name: key, Qty: numeric.MustParse("1"), OptionType: option, Price: money("50"),
		}))
	}

	for company, want := range map[string][]string{"PT A": {"mine"}, "sales:PT A": {"main", "plain"}} {
		quotation, err := services.IssueQuotation(ctx, request.ID, company, actor, printedNumber)
		must(t, err)
		procurement := newProcurement(t, ctx, &quotation.Number)

		must(t, services.ImportQuotationItems(ctx, procurement.ID, 1, actor))

		keys, err := db.Table("procurement_items").Where("procurement_id", "=", procurement.ID).Pluck[string](ctx, "item_key")
		must(t, err)
		slices.Sort(keys)
		if !slices.Equal(keys, want) {
			t.Errorf("%s imported %v, want %v", company, keys, want)
		}
		assertStatus(t, services.ImportQuotationItems(ctx, procurement.ID, 2, actor), http.StatusConflict)
	}
}

func TestProcurementPricesVersionsAndCancellation(t *testing.T) {
	ctx, user := setup(t)
	actor := user(models.RoleAdminProcurement)
	procurement := newProcurement(t, ctx, nil)
	item := models.ProcurementItem{ProcurementID: procurement.ID, ItemKey: "a", Name: "Meja", Qty: numeric.MustParse("1")}
	must(t, model.Create(ctx, &item))
	price := func(version int32, value, reason string) error {
		return services.SetReferenceBuyPrice(ctx, procurement.ID, version, item.ID, numeric.MustParse(value), reason, actor)
	}

	assertStatus(t, price(1, "0", ""), http.StatusUnprocessableEntity)
	must(t, price(1, "1000.50", ""))
	assertStatus(t, price(1, "900", "nego"), http.StatusConflict)
	assertStatus(t, price(2, "900", ""), http.StatusUnprocessableEntity)
	must(t, price(2, "900", "nego"))

	history, err := model.Query[models.ProcurementHistory]().Count(ctx)
	must(t, err)
	if history != 2 {
		t.Errorf("history rows = %d, want 2", history)
	}
	must(t, services.SetProcurementContract(ctx, procurement.ID, 3, "K-1", date.Today(ctx), actor))

	must(t, model.Update(ctx, &procurement, db.Values{"status": "BATAL"}))
	assertStatus(t, price(4, "800", "nego"), http.StatusConflict)
}

func TestOnlyTheRightRolesProposeAndDecide(t *testing.T) {
	ctx, user := setup(t)
	proposer, leader, sales := user(models.RoleAdminProcurement), user(models.RoleLeaderSpecialist), user(models.RoleSales)
	procurement := newProcurement(t, ctx, nil)
	item := models.ProcurementItem{ProcurementID: procurement.ID, ItemKey: "a", Name: "Meja", Qty: numeric.MustParse("1")}
	must(t, model.Create(ctx, &item))
	amount := numeric.MustParse("500")

	_, err := services.RequestSpecialPrice(ctx, procurement.ID, 1, item.ID, amount, "volume", sales)
	assertStatus(t, err, http.StatusForbidden)
	request, err := services.RequestSpecialPrice(ctx, procurement.ID, 1, item.ID, amount, "volume", proposer)
	must(t, err)
	assertStatus(t, services.DecidePriceRequest(ctx, request.ID, 2, true, "", proposer), http.StatusForbidden)
	must(t, services.DecidePriceRequest(ctx, request.ID, 2, true, "", leader))
	assertStatus(t, services.DecidePriceRequest(ctx, request.ID, 3, false, "", leader), http.StatusConflict)

	requisition := models.PurchaseRequisition{ProcurementID: procurement.ID, PRNumber: "PR-1"}
	items := []models.PurchaseRequisitionItem{{ItemKey: "a", Name: "Meja", Qty: numeric.MustParse("1")}}
	must(t, services.CreateRequisition(ctx, 3, &requisition, items, proposer))
	assertStatus(t, services.DecideRequisition(ctx, requisition.ID, 4, true, "", leader), http.StatusConflict)
	must(t, services.SubmitRequisition(ctx, requisition.ID, 4, proposer))
	assertStatus(t, services.DecideRequisition(ctx, requisition.ID, 5, true, "", proposer), http.StatusForbidden)
	must(t, services.DecideRequisition(ctx, requisition.ID, 5, true, "ok", leader))

	must(t, model.Refresh(ctx, &requisition))
	if requisition.Status != "DISETUJUI" {
		t.Errorf("status = %s", requisition.Status)
	}
}

func TestContractValidityUsesTheJakartaCalendar(t *testing.T) {
	// 18:00 UTC on the 18th is already the 19th in Jakarta.
	now := time.Date(2026, 12, 18, 18, 0, 0, 0, time.UTC)

	for end, want := range map[string]models.ContractValidity{
		"":           models.ContractActive,
		"2026-12-18": models.ContractExpired,
		"2026-12-19": models.ContractExpiring,
		"2026-12-26": models.ContractExpiring,
		"2026-12-27": models.ContractActive,
	} {
		var contract models.Contract
		if end != "" {
			parsed, err := date.Parse(end)
			must(t, err)
			contract.EndDate = &parsed
		}
		if got := contract.Validity(now); got != want {
			t.Errorf("end %q = %s, want %s", end, got, want)
		}
	}
}

func TestNewDocumentationArchivesThePreviousVersion(t *testing.T) {
	ctx := committed(t)
	actor := &models.User{FullName: "Sari"}
	submit := func() error {
		return services.SubmitDocumentation(ctx,
			&models.ProjectDocumentation{ContractNumber: "K-1", SalesName: "Sari", ReportDate: date.Today(ctx)},
			[]models.ProjectDocumentationItem{{ModelName: new("X1")}}, actor)
	}
	errs := make([]error, 3)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() { errs[i] = submit() })
	}
	wg.Wait()
	must(t, errors.Join(errs...))

	active, err := model.Query[models.ProjectDocumentation]().Where("archived", "=", false).Sole(ctx)
	must(t, err)
	if active.Version != 3 {
		t.Errorf("active version = %d, want 3", active.Version)
	}
}

func TestSuppliersAreSoftDeletedWithHistory(t *testing.T) {
	ctx, user := setup(t)
	actor := user(models.RoleAdminPurchasing)
	supplier := models.Supplier{Company: "PT A", Name: "Toko"}

	must(t, services.SaveSupplier(ctx, &supplier, actor))
	supplier.Phone = new("0811")
	must(t, services.SaveSupplier(ctx, &supplier, actor))
	assertStatus(t, services.SaveSupplier(ctx, &models.Supplier{Company: "PT A", Name: "Toko"}, actor), http.StatusUnprocessableEntity)
	must(t, services.DeleteSupplier(ctx, supplier.ID, actor))
	assertStatus(t, services.DeleteSupplier(ctx, supplier.ID, actor), http.StatusNotFound)

	history, err := model.Query[models.SupplierHistory]().OrderBy("version").Get(ctx)
	must(t, err)
	if len(history) != 3 || !slices.Equal(history[1].ChangedFields, models.TextArray{"phone"}) {
		t.Fatalf("history = %+v", history)
	}
	count, err := model.Query[models.Supplier]().Count(ctx)
	must(t, err)
	if count != 1 {
		t.Errorf("rows = %d, want the deleted supplier kept", count)
	}
}

func TestTextArraysAndDocumentCountsRoundTrip(t *testing.T) {
	ctx, _ := setup(t)
	terms := models.TextArray{`30 hari`, `harga "nett", termasuk PPN`, `C:\path`, "NULL", ""}
	request := models.EprocRequest{RequestNumber: "REQ-1", SPHTerms: terms}
	must(t, model.Create(ctx, &request))
	must(t, model.Refresh(ctx, &request))
	if !slices.Equal(request.SPHTerms, terms) {
		t.Errorf("terms = %q", request.SPHTerms)
	}

	category := models.ProductCategory{Code: "A", Name: "A"}
	must(t, model.Create(ctx, &category))
	must(t, model.Create(ctx, &models.ProductDocument{CategoryID: category.ID, Name: "Brosur", URL: "x"}))
	counted, err := model.Query[models.ProductCategory]().WithCount("documents").Sole(ctx)
	must(t, err)
	if counted.DocumentsCount == nil || *counted.DocumentsCount != 1 {
		t.Errorf("documents = %v", counted.DocumentsCount)
	}
}
