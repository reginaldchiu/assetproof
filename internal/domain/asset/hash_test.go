package asset

import (
	"errors"
	"strings"
	"testing"
)

func TestNewContentHash(t *testing.T) {
	validHash := strings.Repeat("a", SHA256HexLength)

	tests := []struct {
		name    string
		input   string
		want    ContentHash
		wantErr bool
	}{
		{
			name:  "valid hash",
			input: validHash,
			want:  ContentHash(validHash),
		},
		{
			name:  "uppercase hash normalized",
			input: strings.Repeat("A", SHA256HexLength),
			want:  ContentHash(validHash),
		},
		{
			name:    "empty hash",
			input:   "",
			wantErr: true,
		},
		{
			name:    "short hash",
			input:   "abcd",
			wantErr: true,
		},
		{
			name:    "long hash",
			input:   strings.Repeat("a", SHA256HexLength+1),
			wantErr: true,
		},
		{
			name:    "invalid hexadecimal",
			input:   strings.Repeat("g", SHA256HexLength),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewContentHash(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewContentHash() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr {
				if !errors.Is(err, ErrInvalidContentHash) {
					t.Fatalf("expected ErrInvalidContentHash, got %v", err)
				}
				return
			}

			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
