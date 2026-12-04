package postgres

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jackc/pgx/v5/pgconn"
	applicationasset "github.com/reginaldchiu/assetproof/internal/application/asset"
	domainasset "github.com/reginaldchiu/assetproof/internal/domain/asset"
)

const testHash = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

type testFixture struct {
	repository *AssetRepository
	mock       sqlmock.Sqlmock
	asset      *domainasset.Asset
	ownerID    domainasset.OwnerID
}

func newTestFixture(t *testing.T) *testFixture {
	t.Helper()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock database: %v", err)
	}

	repository, err := NewAssetRepository(db)
	if err != nil {
		t.Fatalf("create repository: %v", err)
	}

	ownerID := domainasset.NewOwnerID()
	hash, err := domainasset.NewContentHash(testHash)
	if err != nil {
		t.Fatalf("create content hash: %v", err)
	}

	entity, err := domainasset.New(ownerID, hash, "Test asset", "Test description")
	if err != nil {
		t.Fatalf("create asset: %v", err)
	}

	t.Cleanup(func() {
		_ = db.Close()
	})

	return &testFixture{
		repository: repository,
		mock:       mock,
		asset:      entity,
		ownerID:    ownerID,
	}
}

func assetColumns() []string {
	return []string{
		"id",
		"owner_id",
		"content_hash",
		"title",
		"description",
		"status",
		"created_at",
		"updated_at",
	}
}

func assetRow(entity *domainasset.Asset) []driver.Value {
	return []driver.Value{
		entity.ID().String(),
		entity.OwnerID().String(),
		entity.ContentHash().String(),
		entity.Title(),
		entity.Description(),
		string(entity.Status()),
		entity.CreatedAt(),
		entity.UpdatedAt(),
	}
}

func validDatabaseRow() []driver.Value {
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)

	return []driver.Value{
		domainasset.NewID().String(),
		domainasset.NewOwnerID().String(),
		testHash,
		"Test asset",
		"Test description",
		string(domainasset.StatusDraft),
		now,
		now,
	}
}

func expectAllQueriesMet(t *testing.T, mock sqlmock.Sqlmock) {
	t.Helper()

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet SQL expectations: %v", err)
	}
}

// Constructor

func TestNewAssetRepository(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		db, _, err := sqlmock.New()
		if err != nil {
			t.Fatalf("create sqlmock database: %v", err)
		}
		defer db.Close()

		repository, err := NewAssetRepository(db)
		if err != nil {
			t.Fatalf("NewAssetRepository() error = %v", err)
		}

		if repository == nil {
			t.Fatal("NewAssetRepository() returned nil repository")
		}
	})

	t.Run("nil database", func(t *testing.T) {
		repository, err := NewAssetRepository(nil)

		if err == nil {
			t.Fatal("NewAssetRepository() expected an error")
		}

		if repository != nil {
			t.Fatal("NewAssetRepository() expected nil repository")
		}
	})
}

// Create

func TestAssetRepositoryCreate(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		fixture := newTestFixture(t)

		fixture.mock.ExpectExec(`(?s)INSERT INTO assets.*VALUES`).
			WithArgs(
				fixture.asset.ID().String(),
				fixture.asset.OwnerID().String(),
				fixture.asset.ContentHash().String(),
				fixture.asset.Title(),
				fixture.asset.Description(),
				string(fixture.asset.Status()),
				sqlmock.AnyArg(),
				sqlmock.AnyArg(),
			).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err := fixture.repository.Create(context.Background(), fixture.asset)
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}

		expectAllQueriesMet(t, fixture.mock)
	})

	t.Run("nil asset", func(t *testing.T) {
		fixture := newTestFixture(t)

		err := fixture.repository.Create(context.Background(), nil)
		if err == nil {
			t.Fatal("Create() expected an error for nil asset")
		}

		expectAllQueriesMet(t, fixture.mock)
	})

	t.Run("unique constraint violation", func(t *testing.T) {
		fixture := newTestFixture(t)

		fixture.mock.ExpectExec(`(?s)INSERT INTO assets.*VALUES`).
			WillReturnError(&pgconn.PgError{
				Code:    "23505",
				Message: "duplicate key value violates unique constraint",
			})

		err := fixture.repository.Create(context.Background(), fixture.asset)
		if !errors.Is(err, applicationasset.ErrAlreadyExists) {
			t.Fatalf("Create() error = %v, want ErrAlreadyExists", err)
		}

		expectAllQueriesMet(t, fixture.mock)
	})

	t.Run("database error", func(t *testing.T) {
		fixture := newTestFixture(t)
		expectedErr := errors.New("database unavailable")

		fixture.mock.ExpectExec(`(?s)INSERT INTO assets.*VALUES`).
			WillReturnError(expectedErr)

		err := fixture.repository.Create(context.Background(), fixture.asset)
		if !errors.Is(err, expectedErr) {
			t.Fatalf("Create() error = %v, want wrapped database error", err)
		}

		expectAllQueriesMet(t, fixture.mock)
	})
}

// Update

func TestAssetRepositoryUpdate(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		fixture := newTestFixture(t)

		query := `(?s)UPDATE assets\s+SET\s+content_hash = \$1,\s+title = \$2,\s+description = \$3,\s+status = \$4,\s+updated_at = \$5\s+WHERE id = \$6`

		fixture.mock.ExpectExec(query).
			WithArgs(
				fixture.asset.ContentHash().String(),
				fixture.asset.Title(),
				fixture.asset.Description(),
				string(fixture.asset.Status()),
				sqlmock.AnyArg(),
				fixture.asset.ID().String(),
			).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err := fixture.repository.Update(context.Background(), fixture.asset)
		if err != nil {
			t.Fatalf("Update() error = %v", err)
		}

		expectAllQueriesMet(t, fixture.mock)
	})

	t.Run("nil asset", func(t *testing.T) {
		fixture := newTestFixture(t)

		err := fixture.repository.Update(context.Background(), nil)
		if err == nil {
			t.Fatal("Update() expected an error for nil asset")
		}

		expectAllQueriesMet(t, fixture.mock)
	})

	t.Run("asset not found", func(t *testing.T) {
		fixture := newTestFixture(t)

		fixture.mock.ExpectExec(`(?s)UPDATE assets.*WHERE id = \$6`).
			WillReturnResult(sqlmock.NewResult(0, 0))

		err := fixture.repository.Update(context.Background(), fixture.asset)
		if !errors.Is(err, applicationasset.ErrNotFound) {
			t.Fatalf("Update() error = %v, want ErrNotFound", err)
		}

		expectAllQueriesMet(t, fixture.mock)
	})

	t.Run("database error", func(t *testing.T) {
		fixture := newTestFixture(t)
		expectedErr := errors.New("database unavailable")

		fixture.mock.ExpectExec(`(?s)UPDATE assets.*WHERE id = \$6`).
			WillReturnError(expectedErr)

		err := fixture.repository.Update(context.Background(), fixture.asset)
		if !errors.Is(err, expectedErr) {
			t.Fatalf("Update() error = %v, want wrapped database error", err)
		}

		expectAllQueriesMet(t, fixture.mock)
	})

	t.Run("rows affected error", func(t *testing.T) {
		fixture := newTestFixture(t)
		expectedErr := errors.New("rows affected unavailable")

		fixture.mock.ExpectExec(`(?s)UPDATE assets.*WHERE id = \$6`).
			WillReturnResult(sqlmock.NewErrorResult(expectedErr))

		err := fixture.repository.Update(context.Background(), fixture.asset)
		if !errors.Is(err, expectedErr) {
			t.Fatalf("Update() error = %v, want wrapped RowsAffected error", err)
		}

		expectAllQueriesMet(t, fixture.mock)
	})
}

// FindByID

func TestAssetRepositoryFindByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		fixture := newTestFixture(t)
		row := validDatabaseRow()

		fixture.mock.ExpectQuery(`(?s)SELECT.*FROM assets\s+WHERE id = \$1`).
			WithArgs(row[0]).
			WillReturnRows(
				sqlmock.NewRows(assetColumns()).AddRow(row...),
			)

		entity, err := fixture.repository.FindByID(
			context.Background(),
			mustParseID(t, row[0].(string)),
		)
		if err != nil {
			t.Fatalf("FindByID() error = %v", err)
		}

		if entity == nil {
			t.Fatal("FindByID() returned nil asset")
		}

		if entity.ID().String() != row[0].(string) {
			t.Errorf("asset ID = %s, want %s", entity.ID(), row[0])
		}

		if entity.Status() != domainasset.StatusDraft {
			t.Errorf("asset status = %s, want draft", entity.Status())
		}

		expectAllQueriesMet(t, fixture.mock)
	})

	t.Run("not found", func(t *testing.T) {
		fixture := newTestFixture(t)
		id := domainasset.NewID()

		fixture.mock.ExpectQuery(`(?s)SELECT.*FROM assets\s+WHERE id = \$1`).
			WithArgs(id.String()).
			WillReturnRows(sqlmock.NewRows(assetColumns()))

		entity, err := fixture.repository.FindByID(context.Background(), id)

		if !errors.Is(err, applicationasset.ErrNotFound) {
			t.Fatalf("FindByID() error = %v, want ErrNotFound", err)
		}

		if entity != nil {
			t.Fatal("FindByID() expected nil asset")
		}

		expectAllQueriesMet(t, fixture.mock)
	})

	t.Run("zero ID", func(t *testing.T) {
		fixture := newTestFixture(t)

		entity, err := fixture.repository.FindByID(
			context.Background(),
			domainasset.ID{},
		)

		if !errors.Is(err, domainasset.ErrInvalidID) {
			t.Fatalf("FindByID() error = %v, want ErrInvalidID", err)
		}

		if entity != nil {
			t.Fatal("FindByID() expected nil asset")
		}

		expectAllQueriesMet(t, fixture.mock)
	})

	t.Run("invalid persisted asset", func(t *testing.T) {
		fixture := newTestFixture(t)
		row := validDatabaseRow()
		row[5] = "unknown-status"

		fixture.mock.ExpectQuery(`(?s)SELECT.*FROM assets\s+WHERE id = \$1`).
			WithArgs(row[0]).
			WillReturnRows(
				sqlmock.NewRows(assetColumns()).AddRow(row...),
			)

		entity, err := fixture.repository.FindByID(
			context.Background(),
			mustParseID(t, row[0].(string)),
		)

		if err == nil {
			t.Fatal("FindByID() expected an error for invalid persisted asset")
		}

		if entity != nil {
			t.Fatal("FindByID() expected nil asset")
		}

		expectAllQueriesMet(t, fixture.mock)
	})

	t.Run("query error", func(t *testing.T) {
		fixture := newTestFixture(t)
		id := domainasset.NewID()
		expectedErr := errors.New("database unavailable")

		fixture.mock.ExpectQuery(`(?s)SELECT.*FROM assets\s+WHERE id = \$1`).
			WithArgs(id.String()).
			WillReturnError(expectedErr)

		entity, err := fixture.repository.FindByID(context.Background(), id)

		if !errors.Is(err, expectedErr) {
			t.Fatalf("FindByID() error = %v, want wrapped database error", err)
		}

		if entity != nil {
			t.Fatal("FindByID() expected nil asset")
		}

		expectAllQueriesMet(t, fixture.mock)
	})
}

// FindByOwnerID

func TestAssetRepositoryFindByOwnerID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		fixture := newTestFixture(t)

		first := validDatabaseRow()
		second := validDatabaseRow()
		second[1] = first[1]

		fixture.mock.ExpectQuery(`(?s)SELECT.*FROM assets\s+WHERE owner_id = \$1\s+ORDER BY created_at DESC`).
			WithArgs(first[1]).
			WillReturnRows(
				sqlmock.NewRows(assetColumns()).
					AddRow(first...).
					AddRow(second...),
			)

		entities, err := fixture.repository.FindByOwnerID(
			context.Background(),
			mustParseOwnerID(t, first[1].(string)),
		)
		if err != nil {
			t.Fatalf("FindByOwnerID() error = %v", err)
		}

		if len(entities) != 2 {
			t.Fatalf("FindByOwnerID() returned %d assets, want 2", len(entities))
		}

		if entities[0].OwnerID() != entities[1].OwnerID() {
			t.Fatal("returned assets have different owner IDs")
		}

		expectAllQueriesMet(t, fixture.mock)
	})

	t.Run("empty result", func(t *testing.T) {
		fixture := newTestFixture(t)
		ownerID := domainasset.NewOwnerID()

		fixture.mock.ExpectQuery(`(?s)SELECT.*FROM assets\s+WHERE owner_id = \$1`).
			WithArgs(ownerID.String()).
			WillReturnRows(sqlmock.NewRows(assetColumns()))

		entities, err := fixture.repository.FindByOwnerID(
			context.Background(),
			ownerID,
		)
		if err != nil {
			t.Fatalf("FindByOwnerID() error = %v", err)
		}

		if entities == nil {
			t.Fatal("FindByOwnerID() should return an empty slice, not nil")
		}

		if len(entities) != 0 {
			t.Fatalf("FindByOwnerID() returned %d assets, want 0", len(entities))
		}

		expectAllQueriesMet(t, fixture.mock)
	})

	t.Run("zero owner ID", func(t *testing.T) {
		fixture := newTestFixture(t)

		entities, err := fixture.repository.FindByOwnerID(
			context.Background(),
			domainasset.OwnerID{},
		)

		if !errors.Is(err, domainasset.ErrInvalidOwnerID) {
			t.Fatalf("FindByOwnerID() error = %v, want ErrInvalidOwnerID", err)
		}

		if entities != nil {
			t.Fatal("FindByOwnerID() expected nil slice")
		}

		expectAllQueriesMet(t, fixture.mock)
	})

	t.Run("scan error", func(t *testing.T) {
		fixture := newTestFixture(t)
		row := validDatabaseRow()
		row[2] = "invalid-hash"

		fixture.mock.ExpectQuery(`(?s)SELECT.*FROM assets\s+WHERE owner_id = \$1`).
			WithArgs(row[1]).
			WillReturnRows(
				sqlmock.NewRows(assetColumns()).AddRow(row...),
			)

		entities, err := fixture.repository.FindByOwnerID(
			context.Background(),
			mustParseOwnerID(t, row[1].(string)),
		)

		if err == nil {
			t.Fatal("FindByOwnerID() expected an error for invalid row")
		}

		if entities != nil {
			t.Fatal("FindByOwnerID() expected nil slice on scan error")
		}

		expectAllQueriesMet(t, fixture.mock)
	})

	t.Run("rows iteration error", func(t *testing.T) {
		fixture := newTestFixture(t)

		row := validDatabaseRow()
		expectedErr := errors.New("row iteration failed")

		rows := sqlmock.NewRows(assetColumns()).
			AddRow(row...).
			RowError(0, expectedErr)

		fixture.mock.ExpectQuery(`(?s)SELECT.*FROM assets\s+WHERE owner_id = \$1`).
			WithArgs(row[1]).
			WillReturnRows(rows)

		entities, err := fixture.repository.FindByOwnerID(
			context.Background(),
			mustParseOwnerID(t, row[1].(string)),
		)

		if !errors.Is(err, expectedErr) {
			t.Fatalf("FindByOwnerID() error = %v, want wrapped rows error", err)
		}

		if entities != nil {
			t.Fatal("FindByOwnerID() expected nil slice on iteration error")
		}

		expectAllQueriesMet(t, fixture.mock)
	})

	t.Run("query error", func(t *testing.T) {
		fixture := newTestFixture(t)
		ownerID := domainasset.NewOwnerID()
		expectedErr := errors.New("database unavailable")

		fixture.mock.ExpectQuery(`(?s)SELECT.*FROM assets\s+WHERE owner_id = \$1`).
			WithArgs(ownerID.String()).
			WillReturnError(expectedErr)

		entities, err := fixture.repository.FindByOwnerID(
			context.Background(),
			ownerID,
		)

		if !errors.Is(err, expectedErr) {
			t.Fatalf("FindByOwnerID() error = %v, want wrapped database error", err)
		}

		if entities != nil {
			t.Fatal("FindByOwnerID() expected nil slice")
		}

		expectAllQueriesMet(t, fixture.mock)
	})
}

// Helpers

func mustParseID(t *testing.T, value string) domainasset.ID {
	t.Helper()

	id, err := domainasset.ParseID(value)
	if err != nil {
		t.Fatalf("ParseID() error = %v", err)
	}

	return id
}

func mustParseOwnerID(t *testing.T, value string) domainasset.OwnerID {
	t.Helper()

	id, err := domainasset.ParseOwnerID(value)
	if err != nil {
		t.Fatalf("ParseOwnerID() error = %v", err)
	}

	return id
}

// Compile-time check that test fixtures use the expected SQL driver types.
var (
	_ *sql.DB
	_ = fmt.Sprintf
	_ = regexp.QuoteMeta
	_ = strings.TrimSpace
)
