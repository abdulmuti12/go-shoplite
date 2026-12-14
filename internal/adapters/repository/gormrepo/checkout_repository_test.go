package gormrepo

import (
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/checkout"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func productRows(status string, stock int32, price int64, discount string) *sqlmock.Rows {
	return sqlmock.NewRows([]string{"name", "status", "stock", "price", "discount_percent"}).
		AddRow("Tas Uji", status, stock, price, discount)
}

func expectLockedProduct(mock sqlmock.Sqlmock, productID uint64, rows *sqlmock.Rows, queryErr error) {
	expectation := mock.ExpectQuery("SELECT .* FROM `product` WHERE id = \\? LIMIT \\? FOR UPDATE").
		WithArgs(productID, 1)
	if queryErr != nil {
		expectation.WillReturnError(queryErr)
	} else {
		expectation.WillReturnRows(rows)
	}
}

func TestCheckoutProductValidatesCatalogState(t *testing.T) {
	lock := clause.Locking{Strength: "UPDATE"}
	tests := []struct {
		name       string
		rows       *sqlmock.Rows
		queryErr   error
		expected   int64
		quantity   int32
		wantErr    error
		wantAnyErr bool
	}{
		{name: "valid discounted product", rows: productRows(" ACTIVE ", 5, 100000, "10"), expected: 90000, quantity: 2},
		{name: "missing product", queryErr: gorm.ErrRecordNotFound, expected: 90000, quantity: 1, wantErr: checkout.ErrProduct},
		{name: "inactive product", rows: productRows("inactive", 5, 100000, "10"), expected: 90000, quantity: 1, wantErr: checkout.ErrProduct},
		{name: "changed price", rows: productRows("active", 5, 100000, "10"), expected: 80000, quantity: 1, wantErr: checkout.ErrPrice},
		{name: "insufficient stock", rows: productRows("active", 1, 100000, "10"), expected: 90000, quantity: 2, wantErr: checkout.ErrStock},
		{name: "invalid discount", rows: productRows("active", 5, 100000, "ten"), expected: 90000, quantity: 1, wantAnyErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := mockGorm(t)
			expectLockedProduct(mock, 77, tc.rows, tc.queryErr)
			line, err := checkoutProduct(db, lock, checkout.Item{ProductID: 77, Quantity: tc.quantity, ExpectedPrice: tc.expected})
			if tc.wantAnyErr && err == nil {
				t.Fatal("expected an error")
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("err=%v; want %v", err, tc.wantErr)
			}
			if tc.wantErr == nil && !tc.wantAnyErr {
				if err != nil || line.UnitPrice != 90000 || line.Subtotal != 180000 || line.ProductName != "Tas Uji" {
					t.Fatalf("line=%#v err=%v", line, err)
				}
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestCheckoutAddressUsesOwnedSavedOrCreatesNew(t *testing.T) {
	t.Run("saved address", func(t *testing.T) {
		db, mock := mockGorm(t)
		mock.ExpectQuery("SELECT .* FROM `addresses` WHERE id = \\? AND user_id = \\? LIMIT \\? FOR UPDATE").
			WithArgs(uint64(9), uint64(44), 1).
			WillReturnRows(sqlmock.NewRows([]string{"recipient_name", "phone", "address_line", "city", "province", "postal_code"}).
				AddRow("Budi", "08123456789", "Jl. Uji", "Bandung", "Jawa Barat", "40123"))
		id, address, err := checkoutAddress(db, 44, checkout.Input{AddressID: 9})
		if err != nil || id != 9 || address.City != "Bandung" || address.PostalCode != "40123" {
			t.Fatalf("id=%d address=%#v err=%v", id, address, err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("address belongs to another customer", func(t *testing.T) {
		db, mock := mockGorm(t)
		mock.ExpectQuery("SELECT .* FROM `addresses` WHERE id = \\? AND user_id = \\? LIMIT \\? FOR UPDATE").
			WithArgs(uint64(9), uint64(44), 1).WillReturnError(gorm.ErrRecordNotFound)
		_, _, err := checkoutAddress(db, 44, checkout.Input{AddressID: 9})
		if !errors.Is(err, checkout.ErrAddress) {
			t.Fatalf("err=%v; want ErrAddress", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("new address", func(t *testing.T) {
		db, mock := mockGorm(t)
		db = db.Session(&gorm.Session{SkipDefaultTransaction: true})
		address := &checkout.Address{RecipientName: "Budi", Phone: "08123456789", AddressLine: "Jl. Uji", City: "Bandung", Province: "Jawa Barat", PostalCode: "40123"}
		mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `addresses`")).WillReturnResult(sqlmock.NewResult(31, 1))
		id, saved, err := checkoutAddress(db, 44, checkout.Input{ShippingAddress: address})
		if err != nil || id != 31 || saved != *address {
			t.Fatalf("id=%d address=%#v err=%v", id, saved, err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	})
}

func TestSaveCheckoutLinePersistsOrderAndDecrementsStock(t *testing.T) {
	line := checkout.ReceiptItem{ProductID: 77, OrderCode: "ORD-code", Quantity: 2, Subtotal: 180000}
	for _, tc := range []struct {
		name     string
		stockRow int64
		wantErr  error
	}{
		{name: "success", stockRow: 1},
		{name: "concurrent stock exhaustion", stockRow: 0, wantErr: checkout.ErrStock},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := mockGorm(t)
			db = db.Session(&gorm.Session{SkipDefaultTransaction: true})
			mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `order`")).WillReturnResult(sqlmock.NewResult(23, 1))
			mock.ExpectExec("UPDATE `product` SET .* WHERE id = \\? AND stock >= \\?").WillReturnResult(sqlmock.NewResult(0, tc.stockRow))

			id, err := saveCheckoutLine(db, 44, line, "pending")
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("id=%d err=%v; want %v", id, err, tc.wantErr)
			}
			if tc.wantErr == nil && id != 23 {
				t.Fatalf("order id=%d; want 23", id)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
