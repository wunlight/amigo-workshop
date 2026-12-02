package catalog

import (
	"strings"
	"time"
	"unicode/utf8"
)

const maxNameLen = 200

type Sparepart struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	DefaultPrice int32     `json:"default_price"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func NewSparepart(name string, price int32) (Sparepart, error) {
	name = strings.TrimSpace(name)

	switch {
	case name == "":
		return Sparepart{}, invalid("name is required")
	case utf8.RuneCountInString(name) > maxNameLen:
		return Sparepart{}, invalid("name must be at most %d characters", maxNameLen)
	case price < 0:
		return Sparepart{}, invalid("default price must not be negative")
	}

	return Sparepart{
		Name:         name,
		DefaultPrice: price,
	}, nil
}

type CreateSparepartInput struct {
	Name         string
	DefaultPrice int32
}
