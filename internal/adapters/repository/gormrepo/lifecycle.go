package gormrepo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/theluxuryasia/api-backend-lap-go/internal/application/checkout"
	"gorm.io/gorm"
)

func (r Records) ChangeOrder(ctx context.Context, id uint64, input checkout.LifecycleInput) (record map[string]any, err error) {
	if err = input.Validate(); err != nil {
		return nil, err
	}
	err = r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := applyLifecycle(tx, id, input); err != nil {
			return err
		}
		var err error
		record, err = paymentRecord(tx, id)
		return err
	}, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	return record, err
}

func (r Records) CancelCustomerOrder(ctx context.Context, customerID uint64, requestID string) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var record checkoutRecord
		err := tx.Table("customer_checkouts").Select("transaction_id").
			Where("customer_id = ? AND request_id = ?", customerID, requestID).Take(&record).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return checkout.ErrReceipt
		}
		if err != nil {
			return err
		}
		return applyLifecycle(tx, record.TransactionID, checkout.LifecycleInput{Action: checkout.Cancel})
	}, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
}

func applyLifecycle(tx *gorm.DB, id uint64, input checkout.LifecycleInput) error {
	payment, err := lockPayment(tx, id)
	if err != nil {
		return err
	}
	var state checkout.LifecycleState
	err = tx.Table("checkout_payments").Select("status", "payment_status", "can_cancel", "payment_due_at").
		Where("id = ? AND checkout_managed = 1", id).Take(&state).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return checkout.ErrPaymentTransaction
	}
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	change, err := input.Transition(state, now)
	if err != nil {
		return err
	}
	orderIDs, paymentIDs, err := checkoutLinks(tx, id, payment.OrderID)
	if err != nil {
		return err
	}
	if change.RestoreStock {
		if err := restoreStock(tx, orderIDs); err != nil {
			return err
		}
	}
	updates := map[string]any{"status": change.Status, "updated_at": now}
	if change.PaymentStatus != "" {
		updates["payment_status"] = change.PaymentStatus
	}
	if err := tx.Table("transaction").Where("id IN ?", paymentIDs).Updates(updates).Error; err != nil {
		return err
	}
	switch input.Action {
	case checkout.Ship:
		updates = map[string]any{"tracking_number": input.TrackingNumber, "tracking_courier": input.TrackingCourier, "shipped_at": now}
	case checkout.Deliver:
		updates = map[string]any{"delivered_at": now}
	case checkout.Refund:
		updates = map[string]any{"refunded_at": now}
	default:
		updates = nil
	}
	if updates != nil {
		if err := tx.Table("transaction").Where("id = ?", id).Updates(updates).Error; err != nil {
			return err
		}
	}
	return tx.Table("order").Where("id IN ?", orderIDs).
		Updates(map[string]any{"status": change.Status, "updated_at": now}).Error
}

func restoreStock(tx *gorm.DB, orderIDs []uint64) error {
	var lines []struct {
		IDProduct uint64
		Quantity  int64
		LineCount int
	}
	// Match checkout's product lock order so concurrent purchases and releases
	// acquire product locks in the same order.
	if err := tx.Table("order").Select("id_product, SUM(qty) AS quantity, COUNT(*) AS line_count").
		Where("id IN ? AND qty > 0 AND id_product > 0", orderIDs).
		Group("id_product").Order("id_product").Scan(&lines).Error; err != nil {
		return err
	}
	orderCount := 0
	for _, line := range lines {
		orderCount += line.LineCount
	}
	if orderCount != len(orderIDs) {
		return errors.New("checkout has missing or invalid stock lines")
	}
	for _, line := range lines {
		if err := tx.Table("product").Where("id = ?", line.IDProduct).
			Updates(map[string]any{"stock": gorm.Expr("stock + ?", line.Quantity), "updated_at": time.Now()}).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r Records) ExpirePendingOrders(ctx context.Context) error {
	var ids []uint64
	err := r.DB.WithContext(ctx).Table("transaction").
		Where("payment_status = ? AND payment_due_at <= ?", checkout.PaymentWaiting, time.Now().UTC()).
		Order("payment_due_at, id").Limit(100).Pluck("id", &ids).Error
	if err != nil {
		return err
	}
	var failures []error
	for _, id := range ids {
		err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			return applyLifecycle(tx, id, checkout.LifecycleInput{Action: checkout.Expire})
		}, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
		if err != nil && !errors.Is(err, checkout.ErrLifecycle) && !errors.Is(err, checkout.ErrPaymentTransaction) {
			failures = append(failures, fmt.Errorf("expire transaction %d: %w", id, err))
		}
	}
	return errors.Join(failures...)
}
