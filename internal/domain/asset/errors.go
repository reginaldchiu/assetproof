package asset

import "errors"

var (
	ErrInvalidID          = errors.New("invalid asset ID")
	ErrInvalidOwnerID     = errors.New("invalid owner ID")
	ErrInvalidContentHash = errors.New("invalid content hash")
	ErrInvalidTitle       = errors.New("invalid asset title")
	ErrInvalidStatus      = errors.New("invalid asset status")
	ErrInvalidTimestamp   = errors.New("invalid asset timestamp")

	ErrContentHashImmutable = errors.New("content hash cannot be changed")
	ErrInvalidTransition    = errors.New("invalid asset status transition")
	ErrAssetArchived        = errors.New("archived asset cannot be modified")
)
