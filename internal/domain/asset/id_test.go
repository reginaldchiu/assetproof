package asset

import (
	"testing"

	"github.com/google/uuid"
)

func TestNewID(t *testing.T) {
	id := NewID()

	if id.IsZero() {
		t.Fatal("expected non-zero ID")
	}

	if _, err := uuid.Parse(id.String()); err != nil {
		t.Fatalf("expected valid UUID, got error: %v", err)
	}
}

func TestParseID(t *testing.T) {
	validID := uuid.NewString()

	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{name: "valid UUID", input: validID},
		{name: "empty UUID", input: "", wantErr: true},
		{name: "invalid UUID", input: "invalid", wantErr: true},
		{name: "nil UUID", input: uuid.Nil.String(), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, err := ParseID(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseID() error = %v, wantErr %v", err, tt.wantErr)
			}

			if err == nil && id.IsZero() {
				t.Fatal("expected non-zero ID")
			}
		})
	}
}
