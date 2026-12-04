package asset

import (
	"strings"
	"time"
)

func Restore(
	id ID,
	ownerID OwnerID,
	contentHash ContentHash,
	title string,
	description string,
	status Status,
	createdAt time.Time,
	updatedAt time.Time,
) (*Asset, error) {
	if id.IsZero() {
		return nil, ErrInvalidID
	}

	if ownerID.IsZero() {
		return nil, ErrInvalidOwnerID
	}

	validateHash, err := NewContentHash(contentHash.String())
	if err != nil {
		return nil, err
	}

	title = strings.TrimSpace(title)
	if title == "" {
		return nil, ErrInvalidTitle
	}

	if !status.IsValid() {
		return nil, ErrInvalidStatus
	}

	if createdAt.IsZero() || updatedAt.IsZero() {
		return nil, ErrInvalidTimestamp
	}

	createdAt = createdAt.UTC()
	updatedAt = updatedAt.UTC()

	if updatedAt.Before(createdAt) {
		return nil, ErrInvalidTimestamp
	}

	return &Asset{
		id:          id,
		ownerID:     ownerID,
		contentHash: validateHash,
		title:       title,
		description: strings.TrimSpace(description),
		status:      status,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
	}, nil
}
