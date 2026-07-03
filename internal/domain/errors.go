package domain

import "errors"

var (
	ErrNotFound     = errors.New("record not found")
	ErrInternal     = errors.New("internal server error")
	ErrConflict     = errors.New("record already exists")
	ErrInvalidInput = errors.New("invalid input data")
)
