package users

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type StoreUser struct {
	FullName             string      `json:"full_name"`
	Email                string      `json:"email" transform:"lowercase"`
	Username             string      `json:"username" transform:"lowercase"`
	Role                 models.Role `json:"role"`
	SalesCode            *string     `json:"sales_code"`
	Password             string      `json:"password"`
	PasswordConfirmation string      `json:"password_confirmation"`
}

func (StoreUser) Authorize(r *web.Request) error {
	return auth.Authorize(r, models.ManageUsers())
}

func (f *StoreUser) Rules() validation.Rules {
	required := rule.Required.Message(":Attribute wajib diisi.")
	email := rule.Email.Message(":Attribute harus berupa email yang valid.")

	return validation.For(f,
		rule.Field(&f.FullName, required, rule.Max(255).Message(":Attribute maksimal :max karakter.")).Label("nama lengkap"),
		rule.Field(&f.Email, required, email, rule.Max(255).Message(":Attribute maksimal :max karakter.")).Label("email"),
		rule.Field(&f.Username,
			required,
			rule.Min(3).Message(":Attribute minimal :min karakter."),
			rule.Max(50).Message(":Attribute maksimal :max karakter."),
			rule.AlphaDash.Message(":Attribute hanya boleh berisi huruf, angka, strip, dan garis bawah."),
			rule.ASCII.Message(":Attribute hanya boleh berisi karakter ASCII."),
		).Label("username"),
		rule.Field(&f.Role, required, rule.In(models.AllRoles...).Message(":Attribute tidak dikenal.")).Label("role"),
		rule.Field(&f.SalesCode, rule.Max(50).Message(":Attribute maksimal :max karakter.")).Label("kode sales"),
		rule.Field(&f.Password,
			required,
			rule.Password.Message(":Attribute minimal 8 karakter."),
			hash.Password.Message(":Attribute terlalu panjang."),
			rule.Confirmed.Message("Konfirmasi :attribute tidak cocok."),
		).Label("password"),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	users, err := model.Query[models.User]().OrderBy("full_name").OrderBy("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Index", inertia.Props{"users": users})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Create", inertia.Props{"roles": models.CurrentUser(r).CreatableRoles()})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreUser]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.CreateUser(form.Role)); err != nil {
		return web.Fail(err)
	}

	user, err := services.CreateUser(r, services.NewUser{
		FullName: form.FullName, Email: form.Email, Username: form.Username,
		Password: form.Password, Role: form.Role, SalesCode: form.SalesCode,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Akun "+user.FullName+" berhasil dibuat.")

	return web.RedirectRoute("users.index")
}
