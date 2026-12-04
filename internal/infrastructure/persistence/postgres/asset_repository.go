// Package postgres provides PostgreSQL persistence implementations.
package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	applicationasset "github.com/reginaldchiu/assetproof/internal/application/asset"
	domainasset "github.com/reginaldchiu/assetproof/internal/domain/asset"
)

type AssetRepository struct {
	db *sql.DB
}

func NewAssetRepository(db *sql.DB) (*AssetRepository, error) {
	if db == nil {
		return nil, errors.New("postgres asset repository: database is nil")
	}

	return &AssetRepository{db: db}, nil
}

func (r *AssetRepository) Create(
	ctx context.Context,
	entity *domainasset.Asset,
) error {
	if entity == nil {
		return errors.New("postgres asset repository: asset is nil")
	}

	const query = `
		INSERT INTO assets (
			id,
			owner_id,
			content_hash,
			title,
			description,
			status,
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		entity.ID().String(),
		entity.OwnerID().String(),
		entity.ContentHash().String(),
		entity.Title(),
		entity.Description(),
		string(entity.Status()),
		entity.CreatedAt(),
		entity.UpdatedAt(),
	)
	if err != nil {
		if isUniqueViolation(err) {
			return fmt.Errorf("%w: %v", applicationasset.ErrAlreadyExists, err)
		}

		return fmt.Errorf("create asset: %w", err)
	}

	return nil
}

func (r *AssetRepository) Update(
	ctx context.Context,
	entity *domainasset.Asset,
) error {
	if entity == nil {
		return errors.New("postgres asset repository: asset is nil")
	}

	const query = `
		UPDATE assets
		SET
			content_hash = $1,
			title = $2,
			description = $3,
			status = $4,
			updated_at = $5
		WHERE id = $6
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		entity.ContentHash().String(),
		entity.Title(),
		entity.Description(),
		string(entity.Status()),
		entity.UpdatedAt(),
		entity.ID().String(),
	)
	if err != nil {
		if isUniqueViolation(err) {
			return fmt.Errorf("%w: %v", applicationasset.ErrAlreadyExists, err)
		}

		return fmt.Errorf("update asset: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update asset: get affected rows: %w", err)
	}

	if affected == 0 {
		return applicationasset.ErrNotFound
	}

	return nil
}

func (r *AssetRepository) FindByID(
	ctx context.Context,
	id domainasset.ID,
) (*domainasset.Asset, error) {
	if id.IsZero() {
		return nil, domainasset.ErrInvalidID
	}

	const query = `
		SELECT
			id,
			owner_id,
			content_hash,
			title,
			description,
			status,
			created_at,
			updated_at
		FROM assets
		WHERE id = $1
	`

	entity, err := scanAsset(r.db.QueryRowContext(ctx, query, id.String()))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, applicationasset.ErrNotFound
		}

		return nil, fmt.Errorf("find asset by ID: %w", err)
	}

	return entity, nil
}

func (r *AssetRepository) FindByOwnerID(
	ctx context.Context,
	ownerID domainasset.OwnerID,
) ([]*domainasset.Asset, error) {
	if ownerID.IsZero() {
		return nil, domainasset.ErrInvalidOwnerID
	}

	const query = `
		SELECT
			id,
			owner_id,
			content_hash,
			title,
			description,
			status,
			created_at,
			updated_at
		FROM assets
		WHERE owner_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, ownerID.String())
	if err != nil {
		return nil, fmt.Errorf("find assets by owner ID: %w", err)
	}
	defer rows.Close()

	entities := make([]*domainasset.Asset, 0)

	for rows.Next() {
		entity, err := scanAsset(rows)
		if err != nil {
			return nil, fmt.Errorf("find assets by owner ID: scan asset: %w", err)
		}

		entities = append(entities, entity)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("find assets by owner ID: iterate rows: %w", err)
	}

	return entities, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanAsset(row rowScanner) (*domainasset.Asset, error) {
	var (
		id          string
		ownerID     string
		contentHash string
		title       string
		description string
		status      string
		createdAt   sql.NullTime
		updatedAt   sql.NullTime
	)

	if err := row.Scan(
		&id,
		&ownerID,
		&contentHash,
		&title,
		&description,
		&status,
		&createdAt,
		&updatedAt,
	); err != nil {
		return nil, err
	}

	parsedID, err := domainasset.ParseID(id)
	if err != nil {
		return nil, fmt.Errorf("parse asset ID: %w", err)
	}

	parsedOwnerID, err := domainasset.ParseOwnerID(ownerID)
	if err != nil {
		return nil, fmt.Errorf("parse owner ID: %w", err)
	}

	parsedHash, err := domainasset.NewContentHash(contentHash)
	if err != nil {
		return nil, fmt.Errorf("parse content hash: %w", err)
	}

	if !createdAt.Valid || !updatedAt.Valid {
		return nil, errors.New("asset timestamps cannot be null")
	}

	entity, err := domainasset.Restore(
		parsedID,
		parsedOwnerID,
		parsedHash,
		title,
		description,
		domainasset.Status(status),
		createdAt.Time,
		updatedAt.Time,
	)
	if err != nil {
		return nil, fmt.Errorf("restore asset: %w", err)
	}

	return entity, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
