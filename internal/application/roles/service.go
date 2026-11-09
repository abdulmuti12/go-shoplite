package roles

import (
	"context"
	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/entity"
	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/ports"
)

type Service struct{ Repo ports.Roles }

func (s Service) Menu(ctx context.Context) ([]entity.Menu, error) { return s.Repo.GetMenu(ctx) }
func (s Service) Edit(ctx context.Context, id uint64) (map[string]any, error) {
	return s.Repo.EditRole(ctx, id)
}
func (s Service) Sync(ctx context.Context, id uint64, menuIDs []uint64) error {
	return s.Repo.SetMenus(ctx, id, menuIDs)
}
