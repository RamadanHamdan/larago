package models

import (
	"time"
	"uuid"

	"go.laravel.com/model"
)

// AppSetting and Parameter have no ID column, so they are read with db.Table.
type AppSetting struct {
	Key       string    `json:"key"`
	Enabled   bool      `json:"enabled"`
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy *string   `json:"updated_by"`
}

type Parameter struct {
	SetName  string `json:"set_name"`
	Kind     string `json:"kind"`
	Value    string `json:"value"`
	Position int32  `json:"position"`
}

type Notification struct {
	model.Model

	ID        uuid.UUID `json:"id"`
	LegacyID  *string   `json:"-"`
	UserID    uuid.UUID `json:"user_id"`
	Type      *string   `json:"type"`
	Portal    *string   `json:"portal"`
	Kind      *string   `json:"kind"`
	RequestID *string   `json:"request_id"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	Link      *string   `json:"link"`
	IsRead    bool      `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ImpersonationLog struct {
	model.Model

	ID             uuid.UUID  `json:"id"`
	LegacyID       *string    `json:"-"`
	AdminID        *uuid.UUID `json:"admin_id"`
	AdminUsername  string     `json:"admin_username"`
	TargetID       *uuid.UUID `json:"target_id"`
	TargetUsername string     `json:"target_username"`
	TargetRole     Role       `json:"target_role"`
	StartedAt      time.Time  `json:"started_at" db:",default"`
}

type Signature struct {
	model.Model

	ID          uuid.UUID `json:"id"`
	LegacyID    *string   `json:"-"`
	UserID      uuid.UUID `json:"user_id"`
	Company     string    `json:"company"`
	PhotoKey    string    `json:"photo_key"`
	ContentType string    `json:"content_type"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	UpdatedBy   *string   `json:"updated_by"`
}
