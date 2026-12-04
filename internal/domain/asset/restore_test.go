package asset

import (
	"errors"
	"testing"
	"time"
)

func validRestoreInput() (
	ID,
	OwnerID,
	ContentHash,
	string,
	string,
	Status,
	time.Time,
	time.Time,
) {
	id := NewID()
	ownerID := NewOwnerID()

	hash, err := NewContentHash(
		"0123456789abcdef0123456789abcdef" + "0123456789abcdef0123456789abcdef",
	)
	if err != nil {
		panic(err)
	}

	createdAt := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	updatedAt := createdAt.Add(time.Hour)

	return id, ownerID, hash, "Test Asset", "Description", StatusDraft, createdAt, updatedAt
}

func TestRestore(t *testing.T) {
	tests := []struct {
		name    string
		status  Status
		wantErr bool
	}{
		{
			name:    "draft asset",
			status:  StatusDraft,
			wantErr: false,
		},
		{
			name:    "registered asset",
			status:  StatusRegistered,
			wantErr: false,
		},
		{
			name:    "archived asset",
			status:  StatusArchived,
			wantErr: false,
		},
		{
			name:    "invalid status",
			status:  Status("unknown"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, ownerID, hash, title, description, _, createdAt, updatedAt := validRestoreInput()

			got, err := Restore(
				id,
				ownerID,
				hash,
				title,
				description,
				tt.status,
				createdAt,
				updatedAt,
			)

			if tt.wantErr {
				if !errors.Is(err, ErrInvalidStatus) {
					t.Fatalf("expected ErrInvalidStatus, got %v", err)
				}
				return
			}

			if err != nil {
				t.Fatalf("Restore() error = %v", err)
			}

			if got.ID() != id {
				t.Errorf("ID() = %v, want %v", got.ID(), id)
			}

			if got.OwnerID() != ownerID {
				t.Errorf("OwnerID = %v, want %v", got.OwnerID(), ownerID)
			}

			if got.ContentHash() != hash {
				t.Errorf("ContentHash() = %v, want %v", got.ContentHash(), hash)
			}

			if got.Status() != tt.status {
				t.Errorf("Status() = %v, want %v", got.Status(), tt.status)
			}

			if !got.CreatedAt().Equal(createdAt) {
				t.Errorf("CreatedAt() = %v, want %v", got.CreatedAt(), createdAt)
			}

			if !got.UpdatedAt().Equal(updatedAt) {
				t.Errorf("UpdatedAt() = %v, want %v", got.UpdatedAt(), updatedAt)
			}
		})
	}
}

func TestRestoreInvalidData(t *testing.T) {
	tests := []struct {
		name   string
		modify func(
			*ID,
			*OwnerID,
			*ContentHash,
			*string,
			*string,
			*Status,
			*time.Time,
			*time.Time,
		)
		wantErr error
	}{
		{
			name: "zero ID",
			modify: func(
				id *ID,
				_ *OwnerID,
				_ *ContentHash,
				_ *string,
				_ *string,
				_ *Status,
				_ *time.Time,
				_ *time.Time,
			) {
				*id = ID{}
			},
			wantErr: ErrInvalidID,
		},
		{
			name: "zero owner ID",
			modify: func(
				_ *ID,
				ownerID *OwnerID,
				_ *ContentHash,
				_ *string,
				_ *string,
				_ *Status,
				_ *time.Time,
				_ *time.Time,
			) {
				*ownerID = OwnerID{}
			},
			wantErr: ErrInvalidOwnerID,
		},
		{
			name: "invalid content hash",
			modify: func(
				_ *ID,
				_ *OwnerID,
				hash *ContentHash,
				_ *string,
				_ *string,
				_ *Status,
				_ *time.Time,
				_ *time.Time,
			) {
				*hash = ContentHash("invalid")
			},
			wantErr: ErrInvalidContentHash,
		},
		{
			name: "empty title",
			modify: func(
				_ *ID,
				_ *OwnerID,
				_ *ContentHash,
				title *string,
				_ *string,
				_ *Status,
				_ *time.Time,
				_ *time.Time,
			) {
				*title = "   "
			},
			wantErr: ErrInvalidTitle,
		},
		{
			name: "zero created at",
			modify: func(
				_ *ID,
				_ *OwnerID,
				_ *ContentHash,
				_ *string,
				_ *string,
				_ *Status,
				createdAt *time.Time,
				_ *time.Time,
			) {
				*createdAt = time.Time{}
			},
			wantErr: ErrInvalidTimestamp,
		},
		{
			name: "zero updated at",
			modify: func(
				_ *ID,
				_ *OwnerID,
				_ *ContentHash,
				_ *string,
				_ *string,
				_ *Status,
				_ *time.Time,
				updatedAt *time.Time,
			) {
				*updatedAt = time.Time{}
			},
			wantErr: ErrInvalidTimestamp,
		},
		{
			name: "updated before created",
			modify: func(
				_ *ID,
				_ *OwnerID,
				_ *ContentHash,
				_ *string,
				_ *string,
				_ *Status,
				createdAt *time.Time,
				updatedAt *time.Time,
			) {
				*updatedAt = createdAt.Add(-time.Second)
			},
			wantErr: ErrInvalidTimestamp,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, ownerID, hash, title, description, status, createdAt, updatedAt := validRestoreInput()

			tt.modify(
				&id,
				&ownerID,
				&hash,
				&title,
				&description,
				&status,
				&createdAt,
				&updatedAt,
			)

			_, err := Restore(
				id,
				ownerID,
				hash,
				title,
				description,
				status,
				createdAt,
				updatedAt,
			)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Restore() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestRestoreNormalizesValues(t *testing.T) {
	id, ownerID, hash, title, description,
		status, createdAt, updatedAt := validRestoreInput()

	title = "  Normalized Title  "
	description = "  Normalized Description  "

	restored, err := Restore(
		id,
		ownerID,
		hash,
		title,
		description,
		status,
		createdAt,
		updatedAt,
	)
	if err != nil {
		t.Fatalf("Restore() error = %v", err)
	}

	if restored.Title() != "Normalized Title" {
		t.Errorf("unexpected title: %q", restored.Title())
	}

	if restored.Description() != "Normalized Description" {
		t.Errorf("unexpected description: %q", restored.Description())
	}
}

func TestRestoreConvertsTimestampsToUTC(t *testing.T) {
	id, ownerID, hash, title, description,
		status, createdAt, updatedAt := validRestoreInput()

	location := time.FixedZone("UTC+8", 8*60*60)
	createdAt = createdAt.In(location)
	updatedAt = updatedAt.In(location)

	restored, err := Restore(
		id,
		ownerID,
		hash,
		title,
		description,
		status,
		createdAt,
		updatedAt,
	)
	if err != nil {
		t.Fatalf("Restore() error = %v", err)
	}

	if restored.CreatedAt().Location() != time.UTC {
		t.Error("CreatedAt() should use UTC")
	}

	if restored.UpdatedAt().Location() != time.UTC {
		t.Error("UpdatedAt() should use UTC")
	}

	if !restored.CreatedAt().Equal(createdAt) {
		t.Error("CreatedAt() instant was changed")
	}

	if !restored.UpdatedAt().Equal(updatedAt) {
		t.Error("UpdatedAt() instant was changed")
	}
}
