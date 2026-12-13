package sparepart

import (
	"strings"
	"time"
	"unicode/utf8"
)

type SparepartRecord struct {
	ID           string
	Name         string
	DefaultPrice int32
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type SparepartPayload struct {
	Name         string `json:"name"`
	DefaultPrice int32  `json:"default_price"`
}

const maxNameLen = 200

func ValidateSparepart(name string, price int32) (SparepartPayload, error) {
	name = strings.TrimSpace(name)

	switch {
	case name == "":
		return SparepartPayload{}, ErrNameRequired
	case utf8.RuneCountInString(name) > maxNameLen:
		return SparepartPayload{}, ErrNameTooLong
	case price < 0:
		return SparepartPayload{}, ErrInvalidPrice
	}

	return SparepartPayload{
		Name:         name,
		DefaultPrice: price,
	}, nil
}

type SparepartResponse struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	DefaultPrice int32     `json:"default_price"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
