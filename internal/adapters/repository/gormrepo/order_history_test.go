package gormrepo

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/checkout"
)

func TestOrderHistoryReturnsAccountPageWithCurrentPayment(t *testing.T) {
	db, mock := mockGorm(t)
	rows := sqlmock.NewRows([]string{"request_id", "receipt_json", "transaction_code", "status", "payment_status", "shipping_cost", "total_payment"})
	for i := 0; i <= checkout.HistoryPageSize; i++ {
		id := fmt.Sprintf("12345678-1234-4123-8123-%012d", 21-i)
		rows.AddRow(id, `{"product_name":"Kursi","subtotal":120000,"quantity":2,"status":"pending","payment_status":"waiting-payment","items":[{"product_id":1,"quantity":2,"subtotal":120000}],"shipping_address":{"recipient_name":"Private Recipient"}}`,
			"TRX-1", "processed", checkout.PaymentManual, 30000, 150000)
	}
	mock.ExpectQuery("SELECT .* FROM customer_checkouts AS c JOIN checkout_payments AS payment ON payment.id = c.transaction_id WHERE c.customer_id = \\? ORDER BY c.transaction_id DESC LIMIT \\? OFFSET \\?").
		WithArgs(uint64(44), checkout.HistoryPageSize+1, checkout.HistoryPageSize).WillReturnRows(rows)

	page, err := (Checkouts{DB: db}).History(context.Background(), 44, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Orders) != checkout.HistoryPageSize || !page.HasMore || page.Page != 2 {
		t.Fatalf("unexpected page: %#v", page)
	}
	first := page.Orders[0]
	if first.RequestID != "12345678-1234-4123-8123-000000000021" || first.TransactionCode != "TRX-1" ||
		first.PaymentStatus != checkout.PaymentManual || first.Status != "processed" || first.TotalPayment != 150000 ||
		first.Subtotal != 120000 || first.Quantity != 2 || len(first.Items) != 1 {
		t.Fatalf("unexpected order: %#v", first)
	}
	body, err := json.Marshal(page)
	if err != nil || strings.Contains(string(body), "Private Recipient") || strings.Contains(string(body), "shipping_address") {
		t.Fatalf("unexpected order history payload: %s, %v", body, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
