package ports

import (
	"context"
	"errors"
	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/entity"
	"time"
)

var ErrCustomerAddressNotFound = errors.New("customer address not found")

type CustomerAddressWriter interface {
	SaveCustomerAddress(ctx context.Context, customerID, addressID uint64, values map[string]any) (map[string]any, error)
}

type Query struct {
	Table         string
	Filters       map[string]string
	Search        string
	From, To      string // date range filter on created_at (format YYYY-MM-DD)
	Page, PerPage int
	Order         string
}
type Page struct {
	Rows          []map[string]any
	Total         int64
	Page, PerPage int
}

// Generic persistence port. Table/columns are validated against the domain entity registry.
type Records interface {
	List(ctx context.Context, q Query) (Page, error)
	Find(ctx context.Context, table string, id any) (map[string]any, error)
	Create(ctx context.Context, table string, values map[string]any) (map[string]any, error)
	Update(ctx context.Context, table string, id any, values map[string]any) (map[string]any, error)
	Delete(ctx context.Context, table string, id any) error
	All(ctx context.Context, table string, filters map[string]any) ([]map[string]any, error)
	Count(ctx context.Context, table string, filters map[string]any) (int64, error)
}
type Identity interface {
	AdminByEmail(context.Context, string) (entity.Admin, error)
	AdminByID(context.Context, uint64) (entity.Admin, error)
	CustomerByEmail(context.Context, string) (entity.Customer, error)
	CustomerByID(context.Context, uint64) (entity.Customer, error)
	SaveAdminLogin(context.Context, uint64) error
	AddAdmin(context.Context, entity.Admin, []uint64) (entity.Admin, error)
	Revoke(context.Context, string, int64) error
	IsRevoked(context.Context, string) (bool, error)
}
type Roles interface {
	SetMenus(context.Context, uint64, []uint64) error
	SetAdminRoles(context.Context, uint64, []uint64) error
	GetMenu(context.Context) ([]entity.Menu, error)
	EditRole(context.Context, uint64) (map[string]any, error)
}

type PasswordResets interface {
	SaveReset(context.Context, string, string, time.Time) error
	GetReset(context.Context, string) (string, time.Time, error)
	DeleteReset(context.Context, string) error
	SetAdminPassword(context.Context, string, string) error
}
type Content interface {
	SetActiveLogo(context.Context, uint64) error
}
