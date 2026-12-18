package domain

import "errors"

var (
	ErrNotFound 	= errors.New("resource not found")
	ErrUnauthorized	= errors.New("unauthorized")
	ErrForbidden	= errors.New("forbidden: insuffucient permissions")
)