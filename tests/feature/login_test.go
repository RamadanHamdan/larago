package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersLogInAndOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(user *models.User) { user.Email = "sari@example.com" })

	client.Get("/login").AssertOK().AssertInertia("Login")
	client.Post("/login", url.Values{"email": {"Sari@Example.com"}, "password": {"password"}}).AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)
	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard")
	client.Get("/login").AssertRedirect("/dashboard")

	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
}

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	tests.New(t).Get("/dashboard").AssertRedirect("/login")
}

func TestWrongPasswordsAndInactiveUsersCannotLogIn(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(user *models.User) { user.Email = "sari@example.com" })
	client.Create(factories.User, func(user *models.User) {
		user.Email = "former@example.com"
		user.IsActive = new(false)
	})

	for email, password := range map[string]string{"sari@example.com": "wrong", "former@example.com": "password"} {
		client.From("/login").Post("/login", url.Values{"email": {email}, "password": {password}}).
			AssertRedirect("/login").AssertInvalidMessage("email", "Email atau password salah.").AssertGuest()
	}
}

func TestLoginIsThrottledAfterFiveAttempts(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(user *models.User) { user.Email = "sari@example.com" })
	credentials := func(password string) url.Values {
		return url.Values{"email": {"sari@example.com"}, "password": {password}}
	}

	for range 5 {
		client.From("/login").Post("/login", credentials("wrong"))
	}

	client.From("/login").Post("/login", credentials("password")).
		AssertInvalid("email").AssertSee("Terlalu banyak percobaan login. Coba lagi dalam").AssertGuest()
}
