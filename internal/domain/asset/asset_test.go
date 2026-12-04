package asset

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func newTestAsset(t *testing.T) *Asset {
	t.Helper()

	ownerID := NewOwnerID()
	hash, err := NewContentHash(strings.Repeat("a", SHA256HexLength))
	if err != nil {
		t.Fatalf("NewContentHash() error = %v", err)
	}

	a, err := New(ownerID, hash, "Test Asset", "Test Description")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	return a
}

func TestNew(t *testing.T) {
	hash, err := NewContentHash(strings.Repeat("A", SHA256HexLength))
	if err != nil {
		t.Fatalf("NewContentHash() error = %v", err)
	}

	ownerID := NewOwnerID()

	a, err := New(ownerID, hash, "Test Asset", "Test Description")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if a.ID().IsZero() {
		t.Fatal("expected non-zero asset ID")
	}

	if a.OwnerID() != ownerID {
		t.Fatal("unexpected owner ID")
	}

	if a.ContentHash() != ContentHash(strings.Repeat("a", SHA256HexLength)) {
		t.Fatal("expected normalized content hash")
	}

	if a.Title() != "Test Asset" {
		t.Fatalf("unexpected title: %q", a.Title())
	}

	if a.Description() != "Test Description" {
		t.Fatalf("unexpected description: %q", a.Description())
	}

	if a.Status() != StatusDraft {
		t.Fatalf("unexpected status: %q", a.Status())
	}

	if a.CreatedAt().IsZero() || a.UpdatedAt().IsZero() {
		t.Fatal("expected timestamps to be initialized")
	}

	if !a.CreatedAt().Equal(a.UpdatedAt()) {
		t.Fatal("expected initial timestamps to be equal")
	}
}

func TestNewRejectsInvalidInput(t *testing.T) {
	validHash, err := NewContentHash(strings.Repeat("a", SHA256HexLength))
	if err != nil {
		t.Fatal(err)
	}

	invalidHash := ContentHash("invalid")

	tests := []struct {
		name    string
		ownerID OwnerID
		hash    ContentHash
		title   string
		wantErr error
	}{
		{
			name:    "zero owner ID",
			ownerID: OwnerID{},
			hash:    validHash,
			title:   "Test Asset",
			wantErr: ErrInvalidOwnerID,
		},
		{
			name:    "invalid hash",
			ownerID: NewOwnerID(),
			hash:    invalidHash,
			title:   "Test Asset",
			wantErr: ErrInvalidContentHash,
		},
		{
			name:    "empty title",
			ownerID: NewOwnerID(),
			hash:    validHash,
			title:   "    ",
			wantErr: ErrInvalidTitle,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(tt.ownerID, tt.hash, tt.title, "")

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("New() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestAsset_UpdateMetadata(t *testing.T) {
	a := newTestAsset(t)
	createdAt := a.CreatedAt()
	oldUpdatedAt := a.UpdatedAt()

	if err := a.UpdateMetadata("Updated Title", "Updated Description"); err != nil {
		t.Fatalf("UpdateMetadata() error = %v", err)
	}

	if a.Title() != "Updated Title" {
		t.Fatalf("unexpected title: %q", a.Title())
	}

	if a.Description() != "Updated Description" {
		t.Fatalf("unexpected description %q", a.Description())
	}

	if !a.CreatedAt().Equal(createdAt) {
		t.Fatal("CreatedAt should not change")
	}

	if a.UpdatedAt().Before(oldUpdatedAt) {
		t.Fatal("UpdatedAt should not move backwards")
	}
}

func TestAsset_UpdateMetadataRejectsEmptyTitle(t *testing.T) {
	a := newTestAsset(t)
	oldTitle := a.Title()
	oldUpdatedAt := a.UpdatedAt()

	err := a.UpdateMetadata("   ", "Description")

	if !errors.Is(err, ErrInvalidTitle) {
		t.Fatalf("expected ErrInvalidTitle, got %v", err)
	}

	if a.Title() != oldTitle {
		t.Fatal("title should not change")
	}

	if !a.UpdatedAt().Equal(oldUpdatedAt) {
		t.Fatal("UpdatedAt should not change after failed operation")
	}
}

func TestAsset_UpdateContentHash(t *testing.T) {
	a := newTestAsset(t)

	newHash, err := NewContentHash(strings.Repeat("b", SHA256HexLength))
	if err != nil {
		t.Fatal(err)
	}

	if err := a.UpdateContentHash(newHash); err != nil {
		t.Fatalf("UpdateContentHash() error = %v", err)
	}

	if a.ContentHash() != newHash {
		t.Fatal("content hash was not updated")
	}
}

func TestAsset_UpdateContentHashRejectsInvalidHash(t *testing.T) {
	a := newTestAsset(t)
	oldHash := a.ContentHash()

	err := a.UpdateContentHash(ContentHash("invalid"))

	if !errors.Is(err, ErrInvalidContentHash) {
		t.Fatalf("expected ErrInvalidContentHash, got %v", err)
	}

	if a.ContentHash() != oldHash {
		t.Fatal("content hash should not change")
	}
}

func TestAsset_Register(t *testing.T) {
	a := newTestAsset(t)

	if err := a.Register(); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	if a.Status() != StatusRegistered {
		t.Fatalf("unexpected status: %q", a.Status())
	}
}

func TestAsset_RegisterRejectsInvalidTransition(t *testing.T) {
	a := newTestAsset(t)

	if err := a.Register(); err != nil {
		t.Fatal(err)
	}

	err := a.Register()

	if !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestAsset_RegisteredContentHashIsImmutable(t *testing.T) {
	a := newTestAsset(t)

	if err := a.Register(); err != nil {
		t.Fatal(err)
	}

	oldHash := a.ContentHash()
	newHash, err := NewContentHash(strings.Repeat("b", SHA256HexLength))
	if err != nil {
		t.Fatal(err)
	}

	err = a.UpdateContentHash(newHash)

	if !errors.Is(err, ErrContentHashImmutable) {
		t.Fatalf("expected ErrContentHashImmutable, got %v", err)
	}

	if a.ContentHash() != oldHash {
		t.Fatal("content hash should remain unchanged")
	}
}

func TestAsset_RegisteredMetadataCanBeUpdated(t *testing.T) {
	a := newTestAsset(t)

	if err := a.Register(); err != nil {
		t.Fatal(err)
	}

	if err := a.UpdateMetadata("New Title", "New Description"); err != nil {
		t.Fatalf("UpdateMetadata() error = %v", err)
	}

	if a.Title() != "New Title" {
		t.Fatal("title was not updated")
	}

	if a.Description() != "New Description" {
		t.Fatal("description was not updated")
	}
}

func TestAsset_Archive(t *testing.T) {
	a := newTestAsset(t)

	if err := a.Register(); err != nil {
		t.Fatal(err)
	}

	if err := a.Archive(); err != nil {
		t.Fatalf("Archive() error = %v", err)
	}

	if a.Status() != StatusArchived {
		t.Fatalf("unexpected status: %q", a.Status())
	}
}

func TestAsset_ArchiveRejectsDraft(t *testing.T) {
	a := newTestAsset(t)

	err := a.Archive()

	if !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestAsset_ArchivedCannotBeModified(t *testing.T) {
	a := newTestAsset(t)

	if err := a.Register(); err != nil {
		t.Fatal(err)
	}

	if err := a.Archive(); err != nil {
		t.Fatal(err)
	}

	oldTitle := a.Title()
	oldDescription := a.Description()
	oldHash := a.ContentHash()
	oldUpdatedAt := a.UpdatedAt()

	newHash, err := NewContentHash(strings.Repeat("b", SHA256HexLength))
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		fn   func() error
	}{
		{
			name: "update metadata",
			fn: func() error {
				return a.UpdateMetadata("New Title", "New Description")
			},
		},
		{
			name: "update content hash",
			fn: func() error {
				return a.UpdateContentHash(newHash)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.fn()

			if !errors.Is(err, ErrAssetArchived) {
				t.Fatalf("expected ErrAssetArchived, got %v", err)
			}
		})
	}

	if a.Title() != oldTitle {
		t.Fatal("title should not change")
	}

	if a.Description() != oldDescription {
		t.Fatal("description should not change")
	}

	if a.ContentHash() != oldHash {
		t.Fatal("content hash should not change")
	}

	if !a.UpdatedAt().Equal(oldUpdatedAt) {
		t.Fatal("UpdatedAt should not change after failed operations")
	}
}

func TestAsset_UpdatedAtChangesAfterSuccessfulMutation(t *testing.T) {
	a := newTestAsset(t)
	oldUpdatedAt := a.UpdatedAt()

	time.Sleep(time.Millisecond)

	if err := a.UpdateMetadata("Updated Title", "Description"); err != nil {
		t.Fatal(err)
	}

	if !a.UpdatedAt().After(oldUpdatedAt) {
		t.Fatal("expected UpdatedAt to advance")
	}
}
