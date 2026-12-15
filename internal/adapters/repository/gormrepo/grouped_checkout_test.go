package gormrepo

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/checkout"
)

func TestPlaceGroupsCartIntoOnePayment(t *testing.T) {
	linkError := errors.New("cannot link order to payment")
	for _, tc := range []struct {
		name    string
		linkErr error
	}{
		{name: "one payment for three items"},
		{name: "roll back payment when linking fails", linkErr: linkError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const customerID, addressID = uint64(44), uint64(9)
			input := checkout.Input{
				RequestID:    "12345678-1234-4123-8123-123456789abc",
				AddressID:    addressID,
				ShippingCost: 18000, ShippingCourier: "jne", ShippingService: "REG", ShippingName: "JNE Regular", ShippingETD: "2-3 hari",
				Items: []checkout.Item{
					{ProductID: 10, Quantity: 1, ExpectedPrice: 90000},
					{ProductID: 20, Quantity: 1, ExpectedPrice: 210000},
					{ProductID: 30, Quantity: 2, ExpectedPrice: 50000},
				},
			}
			db, mock := mockGorm(t)
			mock.ExpectBegin()
			mock.ExpectQuery(regexp.QuoteMeta("SELECT `status` FROM `customers` WHERE id = ? LIMIT ? FOR UPDATE")).
				WithArgs(customerID, 1).WillReturnRows(sqlmock.NewRows([]string{"status"}).AddRow("active"))
			mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `customer_checkouts` WHERE customer_id = ? AND request_id = ? LIMIT ?")).
				WithArgs(customerID, input.RequestID, 1).
				WillReturnRows(sqlmock.NewRows([]string{"customer_id", "request_id", "request_hash", "transaction_id", "receipt_json"}))
			expectLockedProduct(mock, 10, productRows("active", 5, 100000, "10"), nil)
			expectLockedProduct(mock, 20, productRows("active", 5, 210000, "0"), nil)
			expectLockedProduct(mock, 30, productRows("active", 5, 50000, "0"), nil)
			mock.ExpectQuery("SELECT .* FROM `addresses` WHERE id = \\? AND user_id = \\? LIMIT \\? FOR UPDATE").
				WithArgs(addressID, customerID, 1).
				WillReturnRows(sqlmock.NewRows([]string{"recipient_name", "phone", "address_line", "city", "province", "postal_code"}).
					AddRow("Budi", "08123456789", "Jl. Uji", "Bandung", "Jawa Barat", "40123"))
			for index, item := range input.Items {
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `order`")).
					WillReturnResult(sqlmock.NewResult(int64(101+index), 1))
				mock.ExpectExec("UPDATE `product` SET .* WHERE id = \\? AND stock >= \\?").
					WithArgs(item.Quantity, sqlmock.AnyArg(), item.ProductID, item.Quantity).
					WillReturnResult(sqlmock.NewResult(0, 1))
			}
			mock.ExpectExec("INSERT INTO `transaction`.*shipping_cost.*").
				WithArgs(101, addressID, 418000, sqlmock.AnyArg(), "pending", checkout.PaymentWaiting, 18000, "jne", "REG", "JNE Regular", "2-3 hari", sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
				WillReturnResult(sqlmock.NewResult(17, 1))
			links := mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `checkout_transaction_orders` (`order_id`,`transaction_id`) VALUES (?,?),(?,?),(?,?)")).
				WithArgs(101, 17, 102, 17, 103, 17)
			if tc.linkErr != nil {
				links.WillReturnError(tc.linkErr)
				mock.ExpectRollback()
			} else {
				links.WillReturnResult(sqlmock.NewResult(0, 3))
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `customer_checkouts` (`customer_id`,`request_id`,`request_hash`,`transaction_id`,`receipt_json`)")).
					WithArgs(customerID, input.RequestID, sqlmock.AnyArg(), 17, sqlmock.AnyArg()).
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()
			}

			receipt, created, err := (Checkouts{DB: db}).Place(context.Background(), customerID, input)
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
			if tc.linkErr != nil {
				if !errors.Is(err, tc.linkErr) || created {
					t.Fatalf("created=%v err=%v; want a rolled-back checkout", created, err)
				}
				return
			}
			if err != nil || !created || receipt.Subtotal != 400000 || receipt.ShippingCost != 18000 || receipt.TotalPayment != 418000 || receipt.Quantity != 4 || len(receipt.Items) != 3 {
				t.Fatalf("receipt=%#v created=%v err=%v", receipt, created, err)
			}
			if !strings.HasPrefix(receipt.TransactionCode, "TRX-") || receipt.PaymentStatus != checkout.PaymentWaiting {
				t.Fatalf("invalid payment on receipt: %#v", receipt)
			}
			if receipt.Items[0].Subtotal != 90000 || receipt.Items[1].Subtotal != 210000 || receipt.Items[2].Subtotal != 100000 {
				t.Fatalf("unexpected item subtotals: %#v", receipt.Items)
			}
		})
	}
}
