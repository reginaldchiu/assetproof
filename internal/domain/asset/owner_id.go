package asset

import (
	"fmt"

	"github.com/google/uuid"
)

type OwnerID uuid.UUID

func NewOwnerID() OwnerID {
	return OwnerID(uuid.New())
}

func ParseOwnerID(value string) (OwnerID, error) {
	parsed, err := uuid.Parse(value)
	if err != nil || parsed == uuid.Nil {
		return OwnerID{}, fmt.Errorf("%w: %q", ErrInvalidOwnerID, value)
	}

	return OwnerID(parsed), nil
}

func (id OwnerID) String() string {
	return uuid.UUID(id).String()
}

func (id OwnerID) IsZero() bool {
	return uuid.UUID(id) == uuid.Nil
}
