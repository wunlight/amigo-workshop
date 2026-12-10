package operation

import "errors"

var (
	ErrConflict     = errors.New("operation already exists")
	ErrNotFound     = errors.New("operation not found")
	ErrNameRequired = errors.New("please enter an operation name")
	ErrNameTooLong  = errors.New("operation name exceeds the maximum length (200)")
	ErrInvalidPrice = errors.New("price cannot be negative")
)
