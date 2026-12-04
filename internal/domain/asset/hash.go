package asset

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

const SHA256HexLength = sha256.Size * 2

type ContentHash string

func NewContentHash(value string) (ContentHash, error) {
	value = strings.TrimSpace(value)

	if len(value) != SHA256HexLength {
		return "", fmt.Errorf("%w: expected %d hexadecimal characters", ErrInvalidContentHash, SHA256HexLength)
	}

	decoded, err := hex.DecodeString(value)
	if err != nil {
		return "", fmt.Errorf("%w: invalid hexadecimal encoding", ErrInvalidContentHash)
	}

	if len(decoded) != sha256.Size {
		return "", ErrInvalidContentHash
	}

	return ContentHash(strings.ToLower(value)), nil
}

func (h ContentHash) String() string {
	return string(h)
}

func (h ContentHash) IsZero() bool {
	return h == ""
}
