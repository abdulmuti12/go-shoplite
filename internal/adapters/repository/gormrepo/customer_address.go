package gormrepo

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/ports"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r Records) SaveCustomerAddress(ctx context.Context, customerID, addressID uint64, values map[string]any) (map[string]any, error) {
	var row map[string]any
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Serialize primary-address changes for the owner, even when they
		// create or promote different addresses in concurrent requests.
		var customer struct{ ID uint64 }
		lock := clause.Locking{Strength: "UPDATE"}
		if err := tx.Table("customers").Clauses(lock).Select("id").Where("id = ?", customerID).Take(&customer).Error; err != nil {
			return err
		}
		if addressID != 0 {
			var address struct{ ID uint64 }
			err := tx.Table("addresses").Clauses(lock).Select("id").
				Where("user_id = ? AND id = ?", customerID, addressID).Take(&address).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ports.ErrCustomerAddressNotFound
			}
			if err != nil {
				return err
			}
		}
		if main, _ := values["is_default"].(bool); main {
			err := tx.Table("addresses").Where("user_id = ? AND is_default = ? AND id <> ?", customerID, true, addressID).
				Updates(map[string]any{"is_default": false, "updated_at": time.Now()}).Error
			if err != nil {
				return err
			}
		}
		if addressID == 0 {
			values["user_id"] = customerID
			var err error
			row, err = (Records{DB: tx, Columns: r.Columns}).Create(ctx, "addresses", values)
			return err
		}

		values["updated_at"] = time.Now()
		if err := tx.Table("addresses").Where("user_id = ? AND id = ?", customerID, addressID).Updates(values).Error; err != nil {
			return err
		}
		row = map[string]any{}
		if err := tx.Table("addresses").Where("user_id = ? AND id = ?", customerID, addressID).Take(&row).Error; err != nil {
			return err
		}
		normalize(row)
		return nil
	}, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	return row, err
}
