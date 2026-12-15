package gormrepo

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/checkout"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func mockGorm(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	db, err := gorm.Open(mysql.New(mysql.Config{Conn: sqlDB, SkipInitializeWithVersion: true}), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	return db, mock
}

func checkoutRecordRows(record checkoutRecord) *sqlmock.Rows {
	return sqlmock.NewRows([]string{"customer_id", "request_id", "request_hash", "transaction_id", "receipt_json"}).
		AddRow(record.CustomerID, record.RequestID, record.RequestHash, record.TransactionID, record.ReceiptJSON)
}

func TestReceiptRefreshesMutablePaymentStatus(t *testing.T) {
	db, mock := mockGorm(t)
	const id = "12345678-1234-4123-8123-123456789abc"
	snapshot, _ := json.Marshal(checkout.Receipt{RequestID: id, PaymentStatus: checkout.PaymentWaiting, Status: "pending"})
	record := checkoutRecord{CustomerID: 44, RequestID: id, RequestHash: "hash", TransactionID: 17, ReceiptJSON: string(snapshot)}
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `customer_checkouts` WHERE customer_id = ? AND request_id = ? LIMIT ?")).
		WithArgs(uint64(44), id, 1).WillReturnRows(checkoutRecordRows(record))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT `payment_status`,`status`,`transaction_code`,`can_cancel`,`payment_due_at`,`tracking_number`,`tracking_courier`,`shipped_at`,`delivered_at`,`refunded_at` FROM `checkout_payments` WHERE id = ? LIMIT ?")).
		WithArgs(uint64(17), 1).WillReturnRows(sqlmock.NewRows([]string{"payment_status"}).AddRow(checkout.PaymentManual))

	receipt, err := (Checkouts{DB: db}).Receipt(context.Background(), 44, id)
	if err != nil || receipt.PaymentStatus != checkout.PaymentManual {
		t.Fatalf("receipt=%#v err=%v", receipt, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestReceiptDoesNotLeakAnotherCustomersTransaction(t *testing.T) {
	db, mock := mockGorm(t)
	const id = "12345678-1234-4123-8123-123456789abc"
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `customer_checkouts` WHERE customer_id = ? AND request_id = ? LIMIT ?")).
		WithArgs(uint64(99), id, 1).WillReturnError(gorm.ErrRecordNotFound)
	_, err := (Checkouts{DB: db}).Receipt(context.Background(), 99, id)
	if !errors.Is(err, checkout.ErrReceipt) {
		t.Fatalf("err=%v; want ErrReceipt", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestPlaceReplayRefreshesMutablePaymentStatus(t *testing.T) {
	db, mock := mockGorm(t)
	in := checkout.Input{
		RequestID:     "12345678-1234-4123-8123-123456789abc",
		ProductID:     6174676,
		Quantity:      1,
		ExpectedPrice: 125000,
		AddressID:     9,
	}
	payload, _ := json.Marshal(in)
	digest := sha256.Sum256(payload)
	snapshot, _ := json.Marshal(checkout.Receipt{
		RequestID: in.RequestID, PaymentStatus: checkout.PaymentWaiting, Status: "pending",
	})
	record := checkoutRecord{
		CustomerID: 44, RequestID: in.RequestID, RequestHash: hex.EncodeToString(digest[:]),
		TransactionID: 17, ReceiptJSON: string(snapshot),
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT `status` FROM `customers` WHERE id = ? LIMIT ? FOR UPDATE")).
		WithArgs(uint64(44), 1).WillReturnRows(sqlmock.NewRows([]string{"status"}).AddRow("active"))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `customer_checkouts` WHERE customer_id = ? AND request_id = ? LIMIT ?")).
		WithArgs(uint64(44), in.RequestID, 1).WillReturnRows(checkoutRecordRows(record))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT `payment_status`,`status`,`transaction_code`,`can_cancel`,`payment_due_at`,`tracking_number`,`tracking_courier`,`shipped_at`,`delivered_at`,`refunded_at` FROM `checkout_payments` WHERE id = ? LIMIT ?")).
		WithArgs(uint64(17), 1).WillReturnRows(sqlmock.NewRows([]string{"payment_status"}).AddRow(checkout.PaymentManual))
	mock.ExpectCommit()

	receipt, created, err := (Checkouts{DB: db}).Place(context.Background(), 44, in)
	if err != nil || created || receipt.PaymentStatus != checkout.PaymentManual {
		t.Fatalf("receipt=%#v created=%v err=%v", receipt, created, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestConfirmPaymentCommitsTransactionAndOrderTogether(t *testing.T) {
	db, mock := mockGorm(t)
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT `id`,`order_id`,`payment_due_at` FROM `transaction` WHERE id = ? LIMIT ? FOR UPDATE")).
		WithArgs(uint64(17), 1).WillReturnRows(sqlmock.NewRows([]string{"id", "order_id", "payment_status"}).AddRow(17, 23, checkout.PaymentWaiting))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT `payment_status` FROM `checkout_payments` WHERE id = ? LIMIT ?")).WithArgs(uint64(17), 1).WillReturnRows(sqlmock.NewRows([]string{"payment_status"}).AddRow(checkout.PaymentWaiting))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT `id` FROM `order` WHERE id = ? LIMIT ? FOR UPDATE")).
		WithArgs(uint64(23), 1).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(23))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT `order_id`,`source_payment_id` FROM `checkout_transaction_orders` WHERE transaction_id = ? ORDER BY order_id")).
		WithArgs(uint64(17)).WillReturnRows(sqlmock.NewRows([]string{"order_id", "source_payment_id"}).AddRow(23, nil).AddRow(24, nil).AddRow(25, nil))
	mock.ExpectExec("UPDATE `transaction` SET").
		WithArgs(checkout.PaymentManual, "processed", sqlmock.AnyArg(), uint64(17), checkout.PaymentWaiting).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("UPDATE `order` SET").
		WithArgs("processed", sqlmock.AnyArg(), uint64(23), uint64(24), uint64(25), "pending").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `checkout_payments` WHERE id = ? LIMIT ?")).
		WithArgs(uint64(17), 1).WillReturnRows(sqlmock.NewRows([]string{"id", "order_id", "status", "payment_status"}).AddRow(17, 23, "processed", checkout.PaymentManual))
	mock.ExpectCommit()

	record, err := NewRecords(db).ConfirmPayment(context.Background(), 17)
	if err != nil || record["payment_status"] != checkout.PaymentManual || record["status"] != "processed" {
		t.Fatalf("record=%#v err=%v", record, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestConfirmPaymentRollsBackWhenOrderUpdateFails(t *testing.T) {
	db, mock := mockGorm(t)
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT `id`,`order_id`,`payment_due_at` FROM `transaction` WHERE id = ? LIMIT ? FOR UPDATE")).
		WithArgs(uint64(17), 1).WillReturnRows(sqlmock.NewRows([]string{"id", "order_id", "payment_status"}).AddRow(17, 23, checkout.PaymentWaiting))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT `payment_status` FROM `checkout_payments` WHERE id = ? LIMIT ?")).WithArgs(uint64(17), 1).WillReturnRows(sqlmock.NewRows([]string{"payment_status"}).AddRow(checkout.PaymentWaiting))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT `id` FROM `order` WHERE id = ? LIMIT ? FOR UPDATE")).
		WithArgs(uint64(23), 1).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(23))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT `order_id`,`source_payment_id` FROM `checkout_transaction_orders` WHERE transaction_id = ? ORDER BY order_id")).
		WithArgs(uint64(17)).WillReturnRows(sqlmock.NewRows([]string{"order_id", "source_payment_id"}).AddRow(23, nil).AddRow(24, nil).AddRow(25, nil))
	mock.ExpectExec("UPDATE `transaction` SET").
		WithArgs(checkout.PaymentManual, "processed", sqlmock.AnyArg(), uint64(17), checkout.PaymentWaiting).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("UPDATE `order` SET").
		WithArgs("processed", sqlmock.AnyArg(), uint64(23), uint64(24), uint64(25), "pending").WillReturnError(errors.New("order write failed"))
	mock.ExpectRollback()

	_, err := NewRecords(db).ConfirmPayment(context.Background(), 17)
	if err == nil || err.Error() != "order write failed" {
		t.Fatalf("err=%v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestConfirmPaymentRejectsFinalizedStatusWithoutWrites(t *testing.T) {
	db, mock := mockGorm(t)
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT `id`,`order_id`,`payment_due_at` FROM `transaction` WHERE id = ? LIMIT ? FOR UPDATE")).
		WithArgs(uint64(17), 1).WillReturnRows(sqlmock.NewRows([]string{"id", "order_id", "payment_status"}).AddRow(17, 23, checkout.PaymentPaid))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT `payment_status` FROM `checkout_payments` WHERE id = ? LIMIT ?")).WithArgs(uint64(17), 1).WillReturnRows(sqlmock.NewRows([]string{"payment_status"}).AddRow(checkout.PaymentPaid))
	mock.ExpectRollback()
	_, err := NewRecords(db).ConfirmPayment(context.Background(), 17)
	if !errors.Is(err, checkout.ErrPaymentNotWaiting) {
		t.Fatalf("err=%v; want ErrPaymentNotWaiting", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestConfirmPaymentRejectsMissingOrConcurrentTransaction(t *testing.T) {
	t.Run("zero id", func(t *testing.T) {
		db, _ := mockGorm(t)
		_, err := NewRecords(db).ConfirmPayment(context.Background(), 0)
		if !errors.Is(err, checkout.ErrPaymentTransaction) {
			t.Fatalf("err=%v; want ErrPaymentTransaction", err)
		}
	})

	t.Run("missing", func(t *testing.T) {
		db, mock := mockGorm(t)
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta("SELECT `id`,`order_id`,`payment_due_at` FROM `transaction` WHERE id = ? LIMIT ? FOR UPDATE")).
			WithArgs(uint64(17), 1).WillReturnError(gorm.ErrRecordNotFound)
		mock.ExpectRollback()
		_, err := NewRecords(db).ConfirmPayment(context.Background(), 17)
		if !errors.Is(err, checkout.ErrPaymentTransaction) {
			t.Fatalf("err=%v; want ErrPaymentTransaction", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("no waiting payments updated", func(t *testing.T) {
		db, mock := mockGorm(t)
		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta("SELECT `id`,`order_id`,`payment_due_at` FROM `transaction` WHERE id = ? LIMIT ? FOR UPDATE")).
			WithArgs(uint64(17), 1).WillReturnRows(sqlmock.NewRows([]string{"id", "order_id", "payment_status"}).AddRow(17, 23, checkout.PaymentWaiting))
		mock.ExpectQuery(regexp.QuoteMeta("SELECT `payment_status` FROM `checkout_payments` WHERE id = ? LIMIT ?")).
			WithArgs(uint64(17), 1).WillReturnRows(sqlmock.NewRows([]string{"payment_status"}).AddRow(checkout.PaymentWaiting))
		mock.ExpectQuery(regexp.QuoteMeta("SELECT `id` FROM `order` WHERE id = ? LIMIT ? FOR UPDATE")).
			WithArgs(uint64(23), 1).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(23))
		mock.ExpectQuery(regexp.QuoteMeta("SELECT `order_id`,`source_payment_id` FROM `checkout_transaction_orders` WHERE transaction_id = ? ORDER BY order_id")).
			WithArgs(uint64(17)).WillReturnRows(sqlmock.NewRows([]string{"order_id", "source_payment_id"}))
		mock.ExpectExec("UPDATE `transaction` SET").
			WithArgs(checkout.PaymentManual, "processed", sqlmock.AnyArg(), uint64(17), checkout.PaymentWaiting).
			WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectRollback()
		_, err := NewRecords(db).ConfirmPayment(context.Background(), 17)
		if !errors.Is(err, checkout.ErrPaymentNotWaiting) {
			t.Fatalf("err=%v; want ErrPaymentNotWaiting", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	})
}
