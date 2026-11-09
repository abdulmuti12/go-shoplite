package gormrepo

import (
	"context"
	"errors"
	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/entity"
	"gorm.io/gorm"
	"time"
)

type Identity struct{ DB *gorm.DB }

func (i Identity) AdminByEmail(ctx context.Context, email string) (entity.Admin, error) {
	var a entity.Admin
	e := i.DB.WithContext(ctx).Preload("Roles.Menus").Where("email=?", email).First(&a).Error
	return a, e
}
func (i Identity) AdminByID(ctx context.Context, id uint64) (entity.Admin, error) {
	var a entity.Admin
	e := i.DB.WithContext(ctx).Preload("Roles.Menus").First(&a, id).Error
	return a, e
}
func (i Identity) CustomerByEmail(ctx context.Context, email string) (entity.Customer, error) {
	var a entity.Customer
	e := i.DB.WithContext(ctx).Where("email=?", email).First(&a).Error
	return a, e
}
func (i Identity) CustomerByID(ctx context.Context, id uint64) (entity.Customer, error) {
	var a entity.Customer
	e := i.DB.WithContext(ctx).First(&a, id).Error
	return a, e
}
func (i Identity) SaveAdminLogin(ctx context.Context, id uint64) error {
	return i.DB.WithContext(ctx).Model(&entity.Admin{}).Where("id=?", id).Update("last_login", time.Now()).Error
}
func (i Identity) AddAdmin(ctx context.Context, a entity.Admin, roles []uint64) (entity.Admin, error) {
	e := i.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if e := tx.Create(&a).Error; e != nil {
			return e
		}
		return assignAdminRoles(tx, a.ID, roles)
	})
	return a, e
}
func assignAdminRoles(tx *gorm.DB, id uint64, roles []uint64) error {
	if e := tx.Exec("DELETE FROM admin_role WHERE admin_id = ?", id).Error; e != nil {
		return e
	}
	for _, r := range roles {
		if e := tx.Exec("INSERT INTO admin_role (admin_id,role_id) VALUES (?,?)", id, r).Error; e != nil {
			return e
		}
	}
	return nil
}
func (i Identity) SetAdminRoles(ctx context.Context, id uint64, roles []uint64) error {
	return i.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return assignAdminRoles(tx, id, roles) })
}
func (i Identity) Revoke(ctx context.Context, jti string, exp int64) error {
	if jti == "" {
		return errors.New("token does not have jti")
	}
	return i.DB.WithContext(ctx).Exec("INSERT INTO jwt_revocations (jti,expires_at) VALUES (?,?) ON DUPLICATE KEY UPDATE expires_at=VALUES(expires_at)", jti, time.Unix(exp, 0)).Error
}
func (i Identity) IsRevoked(ctx context.Context, jti string) (bool, error) {
	if jti == "" {
		return false, nil
	}
	var count int64
	e := i.DB.WithContext(ctx).Table("jwt_revocations").Where("jti = ? AND expires_at > ?", jti, time.Now()).Count(&count).Error
	return count > 0, e
}
func (i Identity) SetMenus(ctx context.Context, id uint64, menuIDs []uint64) error {
	return i.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if e := tx.Exec("DELETE FROM role_menu WHERE role_id = ?", id).Error; e != nil {
			return e
		}
		for _, mid := range menuIDs {
			if e := tx.Exec("INSERT INTO role_menu (role_id,menu_id) VALUES (?,?)", id, mid).Error; e != nil {
				return e
			}
		}
		return nil
	})
}
func (i Identity) GetMenu(ctx context.Context) ([]entity.Menu, error) {
	var m []entity.Menu
	e := i.DB.WithContext(ctx).Find(&m).Error
	return m, e
}
func (i Identity) EditRole(ctx context.Context, id uint64) (map[string]any, error) {
	var r entity.Role
	e := i.DB.WithContext(ctx).Preload("Menus").First(&r, id).Error
	if e != nil {
		return nil, e
	}
	var ms []entity.Menu
	if e := i.DB.WithContext(ctx).Find(&ms).Error; e != nil {
		return nil, e
	}
	selected := map[uint64]bool{}
	for _, m := range r.Menus {
		selected[m.ID] = true
	}
	list := make([]map[string]any, 0, len(ms))
	for _, m := range ms {
		list = append(list, map[string]any{"id": m.ID, "name": m.Name, "selected": selected[m.ID]})
	}
	return map[string]any{"name": r.Name, "menus": list}, nil
}
