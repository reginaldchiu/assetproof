package asset

import (
	"testing"

	"github.com/google/uuid"
)

func TestNewOwnerID(t *testing.T) {
	id := NewOwnerID()

	if id.IsZero() {
		t.Fatal("expected non-zero OwnerID")
	}

	if _, err := uuid.Parse(id.String()); err != nil {
		t.Fatalf("expected valid UUID, got eeror: %v", err)
	}
}

func TestParseOwnerID(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{name: "valid UUID", input: uuid.NewString()},
		{name: "empty UUID", input: "", wantErr: true},
		{name: "invalid UUID", input: "invalid", wantErr: true},
		{name: "nil UUID", input: uuid.Nil.String(), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, err := ParseOwnerID(tt.input)

			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseOwnerID() error = %v, wantErr %v", err, tt.wantErr)
			}

			if err == nil && id.IsZero() {
				t.Fatal("expected non-zero OwnerID")
			}
		})
	}
}
