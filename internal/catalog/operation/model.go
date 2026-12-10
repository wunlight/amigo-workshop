package operation

import (
	"strings"
	"time"
	"unicode/utf8"
)

type OperationRecord struct {
	ID           string
	Name         string
	DefaultPrice int32
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type OperationPayload struct {
	Name         string `json:"name"`
	DefaultPrice int32  `json:"default_price"`
}

const maxNameLen = 200

func ValidateOperation(name string, price int32) (OperationPayload, error) {
	name = strings.TrimSpace(name)

	switch {
	case name == "":
		return OperationPayload{}, ErrNameRequired
	case utf8.RuneCountInString(name) > maxNameLen:
		return OperationPayload{}, ErrNameTooLong
	case price < 0:
		return OperationPayload{}, ErrInvalidPrice
	}

	return OperationPayload{
		Name:         name,
		DefaultPrice: price,
	}, nil
}

type OperationResponse struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	DefaultPrice int32     `json:"default_price"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
