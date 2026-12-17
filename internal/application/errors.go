package application

import "errors"

var (
	ErrConflict   = errors.New("resource already exists")
	ErrValidation = errors.New("validation failed")
	ErrNotFound   = errors.New("resource not found")
)
