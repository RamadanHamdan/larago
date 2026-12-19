package feature_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/str"

	"app/models"
	"app/tests"
)

func TestModelsMatchTheirTables(t *testing.T) {
	ctx := tests.New(t).Context()

	for _, record := range []any{
		models.Supplier{},
		models.SupplierHistory{},
		models.CatalogProduct{},
		models.CatalogProductPhoto{},
		models.ProductCategory{},
		models.ProductDocument{},
		models.Contract{},
		models.ContractRequest{},
		models.ContractPayment{},
		models.ContractPaymentAudit{},
		models.ContractHistory{},
		models.ProjectDocumentation{},
		models.ProjectDocumentationItem{},
		models.Province{},
		models.City{},
		models.KLPDUnit{},
		models.Company{},
		models.CompanyRequest{},
		models.CompanyHistory{},
		models.ProspectEntity{},
		models.ProspectContact{},
		models.ProspectRevision{},
		models.EprocRequest{},
		models.EprocItem{},
		models.EprocClaim{},
		models.EprocBrandPhoto{},
		models.EprocHistory{},
		models.SalesProposal{},
		models.SalesProposalItem{},
		models.SalesProposalPhoto{},
		models.Quotation{},
		models.OutreachTracking{},
		models.SalesValidation{},
		models.TelemarketingContact{},
		models.DigitalReport{},
		models.DigitalPerformance{},
		models.Procurement{},
		models.ProcurementItem{},
		models.ProcurementOffer{},
		models.PriceRequest{},
		models.PurchaseRequisition{},
		models.PurchaseRequisitionItem{},
		models.ProcurementHistory{},
		models.VisitPICChange{},
		models.MissingPhoneAlert{},
		models.VisitPlan{},
		models.SalesReport{},
		models.SalesReportMember{},
		models.SalesReportVisit{},
		models.Visit{},
		models.User{},
		models.Team{},
		models.SpecialistCategory{},
		models.UserSpecialistCategory{},
		models.SubCategoryMapping{},
		models.AppSetting{},
		models.Parameter{},
		models.Notification{},
		models.ImpersonationLog{},
		models.Signature{},
	} {
		kind := reflect.TypeOf(record)
		table := str.Plural(str.Snake(kind.Name()))
		if named, ok := record.(interface{ TableName() string }); ok {
			table = named.TableName()
		}

		columns, err := db.Select[struct{ Name, Nullable string }](ctx,
			"SELECT column_name AS name, is_nullable AS nullable FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = ?", table)
		if err != nil {
			t.Fatal(err)
		}
		want := map[string]bool{}
		for _, column := range columns {
			want[column.Name] = column.Nullable == "YES"
		}

		var got []string
		for _, field := range reflect.VisibleFields(kind) {
			if field.Anonymous || !field.IsExported() || field.Tag.Get("model") != "" {
				continue
			}
			column, _, _ := strings.Cut(field.Tag.Get("db"), ",")
			if column == "" {
				column = str.Snake(field.Name)
			}
			got = append(got, column)

			nullable, exists := want[column]
			if !exists {
				t.Errorf("%s.%s: table %s has no column %s", kind.Name(), field.Name, table, column)
			} else if nullable && field.Type.Kind() != reflect.Pointer {
				t.Errorf("%s.%s: nullable column %s needs a pointer", kind.Name(), field.Name, column)
			}
		}
		for column := range want {
			if !slices.Contains(got, column) {
				t.Errorf("%s: no field for column %s.%s", kind.Name(), table, column)
			}
		}
	}
}
