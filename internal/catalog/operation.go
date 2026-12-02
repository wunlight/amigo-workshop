package catalog

import (
	"strings"
	"time"
	"unicode/utf8"
)

type Operation struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	DefaultPrice int32     `json:"default_price"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func NewOperation(name string, price int32) (Operation, error) {
	name = strings.TrimSpace(name)

	switch {
	case name == "":
		return Operation{}, invalid("name is required")
	case utf8.RuneCountInString(name) > maxNameLen:
		return Operation{}, invalid("name must be at most %d characters", maxNameLen)
	case price < 0:
		return Operation{}, invalid("default price must not be negative")
	}

	return Operation{
		Name:         name,
		DefaultPrice: price,
	}, nil
}

type OperationInput struct {
	Name         string
	DefaultPrice int32
}
