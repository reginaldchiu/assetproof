// Package asset provides the domain model and business rules for digital assets.
package asset

import (
	"fmt"
	"strings"
	"time"
)

type Asset struct {
	id          ID
	ownerID     OwnerID
	contentHash ContentHash
	title       string
	description string
	status      Status
	createdAt   time.Time
	updatedAt   time.Time
}

func New(
	ownerID OwnerID,
	contentHash ContentHash,
	title string,
	description string,
) (*Asset, error) {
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

	now := time.Now().UTC()

	return &Asset{
		id:          NewID(),
		ownerID:     ownerID,
		contentHash: validateHash,
		title:       title,
		description: strings.TrimSpace(description),
		status:      StatusDraft,
		createdAt:   now,
		updatedAt:   now,
	}, nil
}

func (a *Asset) ID() ID {
	return a.id
}

func (a *Asset) OwnerID() OwnerID {
	return a.ownerID
}

func (a *Asset) ContentHash() ContentHash {
	return a.contentHash
}

func (a *Asset) Title() string {
	return a.title
}

func (a *Asset) Description() string {
	return a.description
}

func (a *Asset) Status() Status {
	return a.status
}

func (a *Asset) CreatedAt() time.Time {
	return a.createdAt
}

func (a *Asset) UpdatedAt() time.Time {
	return a.updatedAt
}

func (a *Asset) UpdateMetadata(title, description string) error {
	if a.status == StatusArchived {
		return ErrAssetArchived
	}

	title = strings.TrimSpace(title)
	if title == "" {
		return ErrInvalidTitle
	}

	a.title = title
	a.description = strings.TrimSpace(description)
	a.touch()

	return nil
}

func (a *Asset) UpdateContentHash(hash ContentHash) error {
	if a.status == StatusArchived {
		return ErrAssetArchived
	}

	if a.status != StatusDraft {
		return ErrContentHashImmutable
	}

	validated, err := NewContentHash(hash.String())
	if err != nil {
		return err
	}

	a.contentHash = validated
	a.touch()

	return nil
}

func (a *Asset) Register() error {
	if a.status != StatusDraft {
		return fmt.Errorf("%w: cannot register asset with status %q", ErrInvalidTransition, a.status)
	}

	a.status = StatusRegistered
	a.touch()

	return nil
}

func (a *Asset) Archive() error {
	if a.status != StatusRegistered {
		return fmt.Errorf("%w: cannot archive asset with status %q", ErrInvalidTransition, a.status)
	}

	a.status = StatusArchived
	a.touch()

	return nil
}

func (a *Asset) touch() {
	a.updatedAt = time.Now().UTC()
}
