package gormrepo

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/theluxuryasia/api-backend-lap-go/internal/application/checkout"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ConfirmPayment settles the remaining payment and processes its checkout orders atomically.
// Locking and the waiting-payment predicate also make concurrent confirmations idempotent.
func (r Records) ConfirmPayment(ctx context.Context, id uint64) (record map[string]any, err error) {
	if id == 0 {
		return nil, checkout.ErrPaymentTransaction
	}
	err = r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var payment struct {
			ID            uint64
			OrderID       uint64
			PaymentStatus string
		}
		if e := tx.Table("transaction").Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id", "order_id", "payment_status").Where("id = ?", id).Take(&payment).Error; e != nil {
			if errors.Is(e, gorm.ErrRecordNotFound) {
				return checkout.ErrPaymentTransaction
			}
			return e
		}
		var group struct{ PaymentStatus string }
		if e := tx.Table("checkout_payments").Select("payment_status").Where("id = ?", id).Take(&group).Error; e != nil {
			if errors.Is(e, gorm.ErrRecordNotFound) {
				return checkout.ErrPaymentTransaction
			}
			return e
		}
		if group.PaymentStatus != checkout.PaymentWaiting {
			return checkout.ErrPaymentNotWaiting
		}
		var order struct{ ID uint64 }
		if e := tx.Table("order").Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").
			Where("id = ?", payment.OrderID).Take(&order).Error; e != nil {
			if errors.Is(e, gorm.ErrRecordNotFound) {
				return checkout.ErrPaymentTransaction
			}
			return e
		}
		now := time.Now()
		var members []struct {
			OrderID         uint64
			SourcePaymentID *uint64
		}
		if err := tx.Table("checkout_transaction_orders").Select("order_id", "source_payment_id").Where("transaction_id = ?", id).Order("order_id").Find(&members).Error; err != nil {
			return err
		}
		paymentIDs := []uint64{id}
		orderIDs := []uint64{order.ID}
		for _, member := range members {
			if member.OrderID != order.ID {
				orderIDs = append(orderIDs, member.OrderID)
			}
			if member.SourcePaymentID != nil && *member.SourcePaymentID != id {
				paymentIDs = append(paymentIDs, *member.SourcePaymentID)
			}
		}
		result := tx.Table("transaction").Where("id IN ? AND payment_status = ?", paymentIDs, checkout.PaymentWaiting).
			Updates(map[string]any{"payment_status": checkout.PaymentManual, "status": "processed", "updated_at": now})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected < 1 {
			return checkout.ErrPaymentNotWaiting
		}
		if e := tx.Table("order").Where("id IN ? AND (status IS NULL OR status = ?)", orderIDs, "pending").Updates(map[string]any{"status": "processed", "updated_at": now}).Error; e != nil {
			return e
		}
		record = map[string]any{}
		if e := tx.Table("checkout_payments").Where("id = ?", id).Take(&record).Error; e != nil {
			return e
		}
		normalize(record)
		return nil
	}, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	return record, err
}
