package order

import "errors"

var (
	ErrIdempotencyKeyRequired = errors.New("idempotency key is required")
	ErrInvalidPaymentMethod   = errors.New("invalid payment method")
	ErrItemRequired           = errors.New("at least one item is required")
	ErrTooManyItems           = errors.New("too many item")
	ErrAmountOverflow         = errors.New("amount is too large")
	ErrInvalidItemType        = errors.New("invalid item type")
	ErrItemIDRequired         = errors.New("item id is required")
	ErrItemNameRequired       = errors.New("item name is required")
	ErrInvalidQty             = errors.New("qty must be greater than zero")
	ErrInvalidUnitPrice       = errors.New("unit price must not be negative")
	ErrOrderNotFound          = errors.New("order not found")
	ErrVoidReasonRequired     = errors.New("void reason is required")
	ErrOrderVoided            = errors.New("order already voided")
)