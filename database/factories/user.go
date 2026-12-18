package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	email := fake.Unique().Email()

	return models.User{
		FullName:     fake.Name(),
		Email:        email,
		Username:     email,
		PasswordHash: fake.Password(),
		Role:         models.RoleSales,
		IsActive:     new(true),
	}
})
