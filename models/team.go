package models

import (
	"time"
	"uuid"

	"go.laravel.com/model"
)

type Team struct {
	model.Model

	ID                 uuid.UUID  `json:"id"`
	LegacyID           *string    `json:"-"`
	Name               string     `json:"name"`
	LeaderID           uuid.UUID  `json:"leader_id"`
	SpecialistLeaderID *uuid.UUID `json:"specialist_leader_id"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`

	Members []User `json:"members,omitzero" model:"belongs_to_many,table=team_members,parent_column=team_id,related_column=user_id"`
}
