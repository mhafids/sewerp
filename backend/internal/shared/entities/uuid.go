package entities

import (
	"fmt"

	"github.com/google/uuid"
)

// NewUUIDv7 generates a time-ordered RFC 9562 UUIDv7 using google/uuid.
func NewUUIDv7() (uuid.UUID, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.Nil, fmt.Errorf("generate uuidv7: %w", err)
	}
	return id, nil
}

// ParseUUIDv7 strictly parses a string and verifies that it is a valid UUIDv7.
func ParseUUIDv7(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid uuid format")
	}
	if id.Version() != 7 {
		return uuid.Nil, fmt.Errorf("uuid must be version 7")
	}
	return id, nil
}
