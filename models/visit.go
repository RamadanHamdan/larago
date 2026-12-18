package models

import (
	"uuid"

	"go.laravel.com/model"
)

const ()

type Visit struct {
	model.Model

	ID uuid.UUID `json:"id"`
	
}
