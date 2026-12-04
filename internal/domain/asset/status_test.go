package asset

import "testing"

func TestStatusIsValid(t *testing.T) {
	tests := []struct {
		name  string
		input Status
		want  bool
	}{
		{name: "draft", input: StatusDraft, want: true},
		{name: "registered", input: StatusRegistered, want: true},
		{name: "archived", input: StatusArchived, want: true},
		{name: "empty", input: "", want: false},
		{name: "unknown", input: "unknown", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.input.IsValid(); got != tt.want {
				t.Fatalf("IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}
