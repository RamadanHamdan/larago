package services

import (
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/web"
)

func conflict(message string) error {
	return &web.Error{Status: http.StatusConflict, Message: message}
}

func forbidden(message string) error {
	return &web.Error{Status: http.StatusForbidden, Message: message}
}

func invalid(field, message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: field, Messages: []string{message}}}}
}
