package models

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Users is how auth finds accounts: only active ones, matching email regardless of case.
type Users struct {
	auth.ModelUsers[User]
}

func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().Where("is_active", "=", true).Where("id", "=", id).First(ctx)

	return auth.Found(&user, err)
}

func (u Users) FindForLogin(ctx context.Context, login string) (*User, error) {
	return u.FindByEmail(ctx, login)
}

func (Users) FindByEmail(ctx context.Context, email string) (*User, error) {
	user, err := model.Query[User]().Where("is_active", "=", true).WhereRaw("lower(email) = lower(?)", email).First(ctx)

	return auth.Found(&user, err)
}

func (Users) UpdatePassword(ctx context.Context, user *User, hash string) error {
	return model.Update(ctx, user, db.Values{"password_hash": hash})
}

func (Users) UpdateRememberToken(context.Context, *User, string) error {
	return nil
}
