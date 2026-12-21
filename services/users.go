package services

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

type NewUser struct {
	FullName  string
	Email     string
	Username  string
	Password  string
	Role      models.Role
	SalesCode *string
}

// CreateUser registers an active account. Email and username are unique
// regardless of letter case.
func CreateUser(ctx context.Context, input NewUser) (models.User, error) {
	var user models.User

	for field, value := range map[string]string{"email": input.Email, "username": input.Username} {
		taken, err := model.Query[models.User]().WhereRaw("lower("+field+") = lower(?)", value).Exists(ctx)
		if err != nil {
			return user, err
		}
		if taken {
			return user, duplicateUser(field)
		}
	}

	hashed, err := hash.Make(ctx, input.Password)
	if err != nil {
		return user, err
	}

	user = models.User{
		FullName: input.FullName, Email: input.Email, Username: input.Username,
		PasswordHash: hashed, Role: input.Role, SalesCode: input.SalesCode,
	}
	if err := model.Create(ctx, &user); err != nil {
		if db.IsUniqueViolation(err) { // another request registered it first
			return user, duplicateUser("email")
		}

		return user, err
	}

	return user, nil
}

func duplicateUser(field string) error {
	if field == "username" {
		return invalid("username", "Username sudah dipakai.")
	}

	return invalid("email", "Email sudah terdaftar.")
}
