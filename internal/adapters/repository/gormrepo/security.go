package gormrepo

import (
	"context"
	"errors"
	"gorm.io/gorm"
	"time"
)

type Auxiliary struct{ DB *gorm.DB }

func (a Auxiliary) SaveReset(ctx context.Context, email, hash string, exp time.Time) error {
	return a.DB.WithContext(ctx).Exec("INSERT INTO auth_password_resets (email,token_hash,expires_at) VALUES (?,?,?) ON DUPLICATE KEY UPDATE token_hash=VALUES(token_hash),expires_at=VALUES(expires_at)", email, hash, exp).Error
}
func (a Auxiliary) GetReset(ctx context.Context, email string) (string, time.Time, error) {
	var res struct {
		TokenHash string
		ExpiresAt time.Time
	}
	e := a.DB.WithContext(ctx).Table("auth_password_resets").Where("email=?", email).Take(&res).Error
	return res.TokenHash, res.ExpiresAt, e
}
func (a Auxiliary) DeleteReset(ctx context.Context, email string) error {
	return a.DB.WithContext(ctx).Exec("DELETE FROM auth_password_resets WHERE email=?", email).Error
}
func (a Auxiliary) SetAdminPassword(ctx context.Context, email, hash string) error {
	tx := a.DB.WithContext(ctx).Table("admins").Where("email=?", email).Update("password", hash)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return errors.New("admin not found")
	}
	return nil
}
func (a Auxiliary) SetActiveLogo(ctx context.Context, id uint64) error {
	return a.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var found int64
		if e := tx.Table("logos").Where("id=?", id).Count(&found).Error; e != nil {
			return e
		}
		if found == 0 {
			return errors.New("logo not found")
		}
		if e := tx.Table("logos").Where("is_active = ?", true).Update("is_active", false).Error; e != nil {
			return e
		}
		return tx.Table("logos").Where("id=?", id).Update("is_active", true).Error
	})
}
