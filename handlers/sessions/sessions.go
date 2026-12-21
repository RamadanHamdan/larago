package sessions

import (
	"errors"
	"regexp"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email,
			rule.Required.Message("Email wajib diisi."),
			rule.Email.Message("Email harus berupa alamat yang valid."),
		),
		rule.Field(&f.Password, rule.Required.Message("Password wajib diisi.")),
	)
}

func Create(*web.Request) *web.Response {
	return inertia.Render("Login")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.AttemptThrottled(r, form.Email, form.Password, false, rate.PerMinute(5)); err != nil {
		return web.Fail(indonesian(err))
	}

	return auth.RedirectIntendedRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("login")
}

var waitSeconds = regexp.MustCompile(`\d+`)

// indonesian translates the two messages the framework writes in English.
func indonesian(err error) error {
	var input *web.InputError
	if !errors.As(err, &input) {
		return err
	}

	for _, field := range input.Fields {
		for i, message := range field.Messages {
			switch {
			case message == "These credentials do not match our records.":
				field.Messages[i] = "Email atau password salah."
			case strings.HasPrefix(message, "Too many login attempts"):
				field.Messages[i] = "Terlalu banyak percobaan login. Coba lagi dalam " + waitSeconds.FindString(message) + " detik."
			}
		}
	}

	return err
}
