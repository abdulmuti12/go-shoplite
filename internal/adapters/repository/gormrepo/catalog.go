package gormrepo

import (
	"context"
	"gorm.io/gorm"
)

type Catalog struct{ DB *gorm.DB }

func (c Catalog) SyncProductMades(ctx context.Context, productID uint64, madeIDs []uint64) error {
	return c.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if e := tx.Exec("DELETE FROM product_made WHERE product_id=?", productID).Error; e != nil {
			return e
		}
		for _, id := range madeIDs {
			if e := tx.Exec("INSERT INTO product_made (product_id,made_id,created_at,updated_at) VALUES (?,?,NOW(),NOW())", productID, id).Error; e != nil {
				return e
			}
		}
		return nil
	})
}
