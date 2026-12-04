package asset

import (
	"errors"
	"fmt"
	"testing"
)

func TestDomainErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "invalid ID", err: ErrInvalidID},
		{name: "invalid owner ID", err: ErrInvalidOwnerID},
		{name: "invalid content hash", err: ErrInvalidContentHash},
		{name: "invalid title", err: ErrInvalidTitle},
		{name: "immutable content hash", err: ErrContentHashImmutable},
		{name: "invalid transition", err: ErrInvalidTransition},
		{name: "archived asset", err: ErrAssetArchived},
		{name: "invalid status", err: ErrInvalidStatus},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wrapped := fmt.Errorf("operation failed: %w", tt.err)

			if !errors.Is(wrapped, tt.err) {
				t.Fatalf("errors.Is() failed for %v", tt.err)
			}
		})
	}
}
