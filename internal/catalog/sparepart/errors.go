package sparepart

import "errors"

var (
	ErrConflict     = errors.New("sparepart already exists")
	ErrNotFound     = errors.New("sparepart not found")
	ErrNameRequired = errors.New("please enter a sparepart name")
	ErrNameTooLong  = errors.New("sparepart name exceeds the maximum length (200)")
	ErrInvalidPrice = errors.New("price cannot be negative")
)