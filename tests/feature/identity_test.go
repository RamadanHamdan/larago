package feature_test

import (
	"errors"
	"net/url"
	"slices"
	"sync"
	"testing"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func TestCountersHandOutEachNumberOnceUnderConcurrency(t *testing.T) {
	ctx := tests.New(t).Context()

	numbers := make([]int64, 20)
	errs := make([]error, len(numbers))

	var wg sync.WaitGroup
	for i := range numbers {
		wg.Go(func() {
			numbers[i], errs[i] = services.NextSequence(ctx, services.CounterProcurement)
		})
	}
	wg.Wait()

	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
	slices.Sort(numbers)
	for i, number := range numbers {
		if number != int64(i+1) {
			t.Fatalf("numbers = %v, want 1 through %d", numbers, len(numbers))
		}
	}
}

func TestSubCategoryPICsMustMatchTheirCategory(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	specialist := func(category string) uuid.UUID {
		user := client.Create(factories.User)
		err := db.Table("user_specialist_categories").Insert(ctx, db.Values{"user_id": user.ID, "category_key": category})
		if err != nil {
			t.Fatal(err)
		}

		return user.ID
	}
	office := specialist("ELEKTRONIK_OFFICE")
	homeUse := specialist("ELEKTRONIK_HOME_USE")
	furniture := specialist("MEUBELAIR")

	mapping := func(mainPIC uuid.UUID) *models.SubCategoryMapping {
		return &models.SubCategoryMapping{SubCategoryKey: "PRINTER", SubCategory: "Printer", CategoryKey: "ELEKTRONIK_OFFICE", MainPICID: &mainPIC}
	}

	tests := []struct {
		name   string
		main   uuid.UUID
		backup uuid.UUID
		field  string
	}{
		{"main PIC from a sibling electronics category", homeUse, office, "main_pic_id"},
		{"backup PIC outside electronics", office, furniture, "backup_pic_ids.0"},
	}
	for _, test := range tests {
		err := services.SaveSubCategoryMapping(ctx, mapping(test.main), []uuid.UUID{test.backup})

		var invalid *web.InputError
		if !errors.As(err, &invalid) || len(invalid.Fields) != 1 || invalid.Fields[0].Field != test.field {
			t.Errorf("%s: error = %v, want one on %s", test.name, err, test.field)
		}
	}

	saved := mapping(office)
	if err := services.SaveSubCategoryMapping(ctx, saved, []uuid.UUID{homeUse}); err != nil {
		t.Fatal(err)
	}
	saved.SubCategory = "Printer Laser"
	if err := services.SaveSubCategoryMapping(ctx, saved, nil); err != nil {
		t.Fatal(err)
	}

	stored, err := model.Query[models.SubCategoryMapping]().With("backup_pics").Sole(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stored.SubCategory != "Printer Laser" || len(stored.BackupPICs) != 0 {
		t.Errorf("stored %q with %d backups, want the update with none", stored.SubCategory, len(stored.BackupPICs))
	}
}

func TestOnlyActiveUsersAreFoundForLoginIgnoringEmailCase(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	client.Create(factories.User, func(user *models.User) { user.Email = "Sari@Example.com" })
	client.Create(factories.User, func(user *models.User) {
		user.Email = "former@example.com"
		user.IsActive = new(false)
	})

	for login, want := range map[string]bool{"sari@example.com": true, "former@example.com": false} {
		user, err := models.Users{}.FindForLogin(ctx, login)
		if err != nil {
			t.Fatal(err)
		}
		if (user != nil) != want {
			t.Errorf("%s found = %v, want %v", login, user != nil, want)
		}
	}
}

func TestDatabaseSessionsRecordTheUsersUUID(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SESSION_DRIVER": "database"}))
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/dashboard")

	count, err := db.Table("sessions").Where("user_id", "=", user.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("sessions for the user = %d, want 1", count)
	}
}
