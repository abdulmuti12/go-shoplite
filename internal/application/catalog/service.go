package catalog

import "context"

type ProductRelations interface {
	SyncProductMades(ctx context.Context, productID uint64, madeIDs []uint64) error
}
type Service struct{ Repository ProductRelations }

func (s Service) SyncMades(ctx context.Context, id uint64, values []uint64) error {
	return s.Repository.SyncProductMades(ctx, id, values)
}
