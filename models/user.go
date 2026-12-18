package models

import (
	"context"
	"time"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Role string

const (
	RoleSuperadmin       Role = "SUPERADMIN"
	RoleAdmin            Role = "ADMIN"
	RoleLeaderProject    Role = "LEADER_PROJECT"
	RoleLeaderSales      Role = "LEADER_SALES"
	RoleLeaderSpecialist Role = "LEADER_SPECIALIST"
	RoleSales            Role = "SALES"
	RoleTelemarketing    Role = "TELEMARKETING"
	RoleAdminSales       Role = "ADMIN_SALES"
	RoleAdminSpecialist  Role = "ADMIN_SPECIALIST"
	RoleAdminProcurement Role = "ADMIN_PROCUREMENT"
	RoleAdminPurchasing  Role = "ADMIN_PURCHASING"
	RolePurchasing       Role = "PURCHASING"
)

type User struct {
	model.Model

	ID           uuid.UUID  `json:"id"`
	LegacyID     *string    `json:"-"`
	FullName     string     `json:"full_name"`
	Email        string     `json:"email"`
	Username     string     `json:"username"`
	PasswordHash string     `json:"-"`
	Role         Role       `json:"role"`
	IsActive     *bool      `json:"is_active" db:",default"`
	SalesCode    *string    `json:"sales_code"`
	LastLoginAt  *time.Time `json:"last_login_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string {
	return u.ID.String()
}

func (u User) AuthPassword() string {
	return u.PasswordHash
}

// The users table has no remember_token column, so "remember me" is unsupported.
func (u User) AuthRememberToken() string {
	return ""
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
