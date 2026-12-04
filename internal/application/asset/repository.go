// Package asset provides defines application-level asset persistence contracts.
package asset

import (
	"context"

	domainasset "github.com/reginaldchiu/assetproof/internal/domain/asset"
)

type Repository interface {
	Create(ctx context.Context, entity *domainasset.Asset) error

	Update(ctx context.Context, entity *domainasset.Asset) error

	FindByID(
		ctx context.Context,
		id domainasset.ID,
	) (*domainasset.Asset, error)

	FindByOwnerID(
		ctx context.Context,
		ownerID domainasset.OwnerID,
	) ([]*domainasset.Asset, error)
}
