package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func newAccount(overrides url.Values) url.Values {
	form := url.Values{
		"full_name": {"Sari Wulandari"}, "email": {"Sari@Example.com"}, "username": {"Sari"},
		"role": {"SALES"}, "sales_code": {"S-01"}, "password": {"rahasia-123"}, "password_confirmation": {"rahasia-123"},
	}
	for key, value := range overrides {
		form[key] = value
	}

	return form
}

func actingAs(t *testing.T, role models.Role) (*laraveltest.Client, models.User) {
	client := tests.New(t)
	user := client.Create(factories.User, func(user *models.User) { user.Role = role })

	return client.ActingAs(&user), user
}

func TestAdminsCreateSalesAccountsThatCanLogIn(t *testing.T) {
	client, _ := actingAs(t, models.RoleAdmin)

	client.Get("/users/create").AssertOK().AssertInertia("Users/Create")
	client.Post("/users", newAccount(nil)).AssertRedirect("/users")

	account, err := model.Query[models.User]().Where("username", "=", "sari").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if account.Role != models.RoleSales || account.Email != "sari@example.com" || !*account.IsActive {
		t.Errorf("account = %+v", account)
	}
	if account.PasswordHash == "rahasia-123" || !hash.Check("rahasia-123", account.PasswordHash) {
		t.Error("the password must be stored hashed")
	}

	client.Get("/users").AssertOK().AssertInertia("Users/Index").AssertSee("Sari Wulandari")

	client.NewBrowser().Post("/login", url.Values{"email": {"sari@example.com"}, "password": {"rahasia-123"}}).
		AssertRedirect("/dashboard").AssertAuthenticatedAs(&account)
}

func TestOnlySuperadminsCreateAdministrators(t *testing.T) {
	admin, _ := actingAs(t, models.RoleAdmin)
	for _, role := range []string{"ADMIN", "SUPERADMIN"} {
		admin.Post("/users", newAccount(url.Values{"role": {role}})).AssertStatus(http.StatusForbidden)
	}

	superadmin, _ := actingAs(t, models.RoleSuperadmin)
	superadmin.Post("/users", newAccount(url.Values{"role": {"ADMIN"}})).AssertRedirect("/users")
}

func TestOtherRolesCannotManageAccounts(t *testing.T) {
	client, _ := actingAs(t, models.RoleSales)

	client.Get("/users").AssertStatus(http.StatusForbidden)
	client.Get("/users/create").AssertStatus(http.StatusForbidden)
	client.Post("/users", newAccount(nil)).AssertStatus(http.StatusForbidden)
	client.AssertDatabaseCount("users", 1)

	tests.New(t).Get("/users").AssertRedirect("/login")
}

func TestAccountFormIsValidated(t *testing.T) {
	client, existing := actingAs(t, models.RoleAdmin)
	if _, err := db.Exec(client.Context(), "UPDATE users SET username = 'budi', email = 'budi@example.com' WHERE id = ?", existing.ID); err != nil {
		t.Fatal(err)
	}

	for _, test := range map[string]struct {
		form  url.Values
		field string
	}{
		"email taken, any case":    {url.Values{"email": {"BUDI@example.com"}}, "email"},
		"username taken, any case": {url.Values{"username": {"Budi"}}, "username"},
		"unknown role":             {url.Values{"role": {"BOSS"}}, "role"},
		"short password":           {url.Values{"password": {"abc"}, "password_confirmation": {"abc"}}, "password"},
		"unconfirmed password":     {url.Values{"password_confirmation": {"lain-lain-1"}}, "password"},
		"bad username":             {url.Values{"username": {"si sari"}}, "username"},
	} {
		client.From("/users/create").Post("/users", newAccount(test.form)).AssertInvalid(test.field)
		client.AssertDatabaseCount("users", 1)
	}
}

func TestDashboardOffersAccountManagementOnlyToAdministrators(t *testing.T) {
	admin, _ := actingAs(t, models.RoleAdmin)
	admin.Get("/dashboard").AssertProp("canManageUsers", true)

	sales, _ := actingAs(t, models.RoleSales)
	sales.Get("/dashboard").AssertProp("canManageUsers", false)
}

func TestAccountFormErrorsAreInIndonesian(t *testing.T) {
	client, _ := actingAs(t, models.RoleAdmin)

	form := client.From("/users/create")
	form.Post("/users", newAccount(url.Values{"password_confirmation": {"lain"}})).
		AssertInvalidMessage("password", "Konfirmasi password tidak cocok.")
	form.Post("/users", newAccount(url.Values{"full_name": {""}})).
		AssertInvalidMessage("full_name", "Nama lengkap wajib diisi.")
	form.Post("/users", newAccount(url.Values{"email": {"BUDI@example.com"}})).AssertRedirect("/users")
	form.Post("/users", newAccount(url.Values{"email": {"BUDI@example.com"}, "username": {"lain"}})).
		AssertInvalidMessage("email", "Email sudah terdaftar.")
}
