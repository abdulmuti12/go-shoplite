package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/theluxuryasia/api-backend-lap-go/internal/application/checkout"
)

type fakePaymentConfirmer struct {
	record map[string]any
	err    error
	id     uint64
	calls  int
}

func (f *fakePaymentConfirmer) ConfirmPayment(_ context.Context, id uint64) (map[string]any, error) {
	f.id, f.calls = id, f.calls+1
	return f.record, f.err
}

func TestConfirmTransactionPayment(t *testing.T) {
	for _, tc := range []struct {
		name, id string
		err      error
		want     int
		calls    int
	}{
		{"success", "17", nil, http.StatusOK, 1},
		{"invalid id", "../../order", nil, http.StatusNotFound, 0},
		{"missing transaction", "17", checkout.ErrPaymentTransaction, http.StatusNotFound, 1},
		{"already finalized", "17", checkout.ErrPaymentNotWaiting, http.StatusConflict, 1},
		{"repository failure", "17", errors.New("write failed"), http.StatusInternalServerError, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			payments := &fakePaymentConfirmer{
				record: map[string]any{"id": uint64(17), "payment_status": checkout.PaymentManual, "status": "processed"},
				err:    tc.err,
			}
			h := &Handler{Payments: payments}
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodPost, "/api/admins/transaction/"+tc.id+"/confirm-payment", nil)
			h.confirmTransactionPayment(w, r, tc.id)
			if w.Code != tc.want || payments.calls != tc.calls {
				t.Fatalf("status=%d calls=%d; want status=%d calls=%d", w.Code, payments.calls, tc.want, tc.calls)
			}
			if tc.want == http.StatusOK {
				var result struct {
					Success bool           `json:"success"`
					Data    map[string]any `json:"data"`
				}
				if json.Unmarshal(w.Body.Bytes(), &result) != nil || !result.Success || result.Data["payment_status"] != checkout.PaymentManual {
					t.Fatalf("unexpected response: %s", w.Body.String())
				}
			}
		})
	}
}

func TestConfirmTransactionPaymentFailsClosedWithoutAtomicRepository(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/admins/transaction/17/confirm-payment", nil)
	(&Handler{}).confirmTransactionPayment(w, r, "17")
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status=%d; want 500", w.Code)
	}
}
