package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theluxuryasia/api-backend-lap-go/internal/application/checkout"
)

func TestCheckoutRequiresExplicitExpectedPrice(t *testing.T) {
	const prefix = `{"request_id":"12345678-1234-4123-8123-123456789abc","address_id":5,`
	for _, tc := range []struct {
		name, body string
		status     int
	}{
		{"free single item", `"product_id":1,"quantity":1,"expected_unit_price":0}`, 0},
		{"free cart item", `"items":[{"product_id":1,"quantity":1,"expected_unit_price":0}]}`, 0},
		{"missing single price", `"product_id":1,"quantity":1}`, http.StatusUnprocessableEntity},
		{"missing cart price", `"items":[{"product_id":1,"quantity":1}]}`, http.StatusUnprocessableEntity},
		{"null price", `"product_id":1,"quantity":1,"expected_unit_price":null}`, http.StatusUnprocessableEntity},
		{"negative price", `"product_id":1,"quantity":1,"expected_unit_price":-1}`, http.StatusUnprocessableEntity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/api/customers/checkout", strings.NewReader(prefix+tc.body))
			r.Header.Set("Content-Type", "application/json")
			if _, status := decodeCheckout(httptest.NewRecorder(), r); status != tc.status {
				t.Errorf("status %d; want %d", status, tc.status)
			}
		})
	}
}

func TestDecodeCheckoutRejectsMalformedOrAmbiguousRequests(t *testing.T) {
	valid := `{"request_id":"12345678-1234-4123-8123-123456789abc","product_id":1,"quantity":1,"expected_unit_price":100,"address_id":5}`
	for _, tc := range []struct {
		name, contentType, body string
		status                  int
	}{
		{"valid media type with charset", "application/json; charset=utf-8", valid, 0},
		{"wrong media type", "text/plain", valid, http.StatusUnsupportedMediaType},
		{"unknown field", "application/json", strings.TrimSuffix(valid, "}") + `,"subtotal":1}`, http.StatusUnprocessableEntity},
		{"two JSON documents", "application/json", valid + `{}`, http.StatusUnprocessableEntity},
		{"truncated JSON", "application/json", strings.TrimSuffix(valid, "}"), http.StatusUnprocessableEntity},
		{"oversized body", "application/json", valid + strings.Repeat(" ", 17<<10), http.StatusRequestEntityTooLarge},
		{"both cart and legacy lines", "application/json", strings.TrimSuffix(valid, "}") + `,"items":[{"product_id":2,"quantity":1,"expected_unit_price":10}]}`, http.StatusUnprocessableEntity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/api/customers/checkout", strings.NewReader(tc.body))
			r.Header.Set("Content-Type", tc.contentType)
			if _, status := decodeCheckout(httptest.NewRecorder(), r); status != tc.status {
				t.Errorf("status %d; want %d", status, tc.status)
			}
		})
	}
}

type fakeCheckoutRepository struct {
	receipt checkout.Receipt
	created bool
	err     error
	actorID uint64
	input   checkout.Input
	id      string
	page    int
	history checkout.OrderHistory
}

func (f *fakeCheckoutRepository) Place(_ context.Context, customerID uint64, input checkout.Input) (checkout.Receipt, bool, error) {
	f.actorID, f.input = customerID, input
	return f.receipt, f.created, f.err
}

func (f *fakeCheckoutRepository) Receipt(_ context.Context, customerID uint64, id string) (checkout.Receipt, error) {
	f.actorID, f.id = customerID, id
	return f.receipt, f.err
}

func (f *fakeCheckoutRepository) History(_ context.Context, customerID uint64, page int) (checkout.OrderHistory, error) {
	f.actorID, f.page = customerID, page
	return f.history, f.err
}

func TestCustomerOrderHistoryUsesSessionAccountAndValidatesPage(t *testing.T) {
	for _, test := range []struct {
		query string
		page  int
		code  int
	}{
		{"", 1, http.StatusOK},
		{"?page=2&customer_id=72", 2, http.StatusOK},
		{"?page=0", 0, http.StatusUnprocessableEntity},
		{"?page=1&page=2", 0, http.StatusUnprocessableEntity},
		{"?page=999999999999999999999", 0, http.StatusUnprocessableEntity},
	} {
		t.Run(test.query, func(t *testing.T) {
			repo := &fakeCheckoutRepository{history: checkout.OrderHistory{Page: test.page, Orders: []checkout.OrderSummary{}}}
			h := &Handler{Checkout: repo}
			r := httptest.NewRequest(http.MethodGet, "/api/customers/orders"+test.query, nil)
			r = r.WithContext(context.WithValue(r.Context(), actorKey, Actor{ID: 44, Kind: "customer"}))
			w := httptest.NewRecorder()
			h.customerOrderHistory(w, r)
			if w.Code != test.code || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("response = %d %s", w.Code, w.Body)
			}
			if test.code != http.StatusOK {
				if repo.actorID != 0 {
					t.Fatal("repository called with invalid pagination")
				}
				return
			}
			if repo.actorID != 44 || repo.page != test.page {
				t.Fatalf("repository received customer=%d page=%d", repo.actorID, repo.page)
			}
		})
	}
}

func TestCustomerCheckoutHandlerCreateRetryAndReceipt(t *testing.T) {
	receipt := checkout.Receipt{RequestID: "12345678-1234-4123-8123-123456789abc", Status: "pending", PaymentStatus: "waiting-payment"}
	for _, tc := range []struct {
		name, method, path, body string
		created                  bool
		wantStatus               int
	}{
		{"created", http.MethodPost, "/api/customers/checkout", `{"request_id":"12345678-1234-4123-8123-123456789abc","product_id":1,"quantity":1,"expected_unit_price":100,"address_id":5}`, true, http.StatusCreated},
		{"idempotent retry", http.MethodPost, "/api/customers/checkout", `{"request_id":"12345678-1234-4123-8123-123456789abc","product_id":1,"quantity":1,"expected_unit_price":100,"address_id":5}`, false, http.StatusOK},
		{"receipt", http.MethodGet, "/api/customers/checkout/12345678-1234-4123-8123-123456789abc", "", false, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeCheckoutRepository{receipt: receipt, created: tc.created}
			h := &Handler{Checkout: repo}
			r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			r.Header.Set("Content-Type", "application/json")
			r = r.WithContext(context.WithValue(r.Context(), actorKey, Actor{ID: 44, Kind: "customer"}))
			w := httptest.NewRecorder()
			id := ""
			if tc.method == http.MethodGet {
				id = receipt.RequestID
			}
			h.customerCheckout(w, r, id)
			if w.Code != tc.wantStatus || w.Header().Get("Cache-Control") != "no-store" || repo.actorID != 44 {
				t.Fatalf("status=%d cache=%q actor=%d", w.Code, w.Header().Get("Cache-Control"), repo.actorID)
			}
			var result struct {
				Success bool             `json:"success"`
				Data    checkout.Receipt `json:"data"`
			}
			if json.Unmarshal(w.Body.Bytes(), &result) != nil || !result.Success || result.Data.PaymentStatus != "waiting-payment" {
				t.Fatalf("unexpected response: %s", w.Body.String())
			}
		})
	}
}

func TestCustomerCheckoutErrorMapping(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want int
	}{
		{checkout.ErrInput, 422}, {checkout.ErrAddress, 404}, {checkout.ErrReceipt, 404},
		{checkout.ErrAccount, 403}, {checkout.ErrProduct, 409}, {checkout.ErrStock, 409},
		{checkout.ErrPrice, 409}, {checkout.ErrRequest, 409}, {errors.New("database unavailable"), 500},
	} {
		w := httptest.NewRecorder()
		(&Handler{}).checkoutError(w, tc.err)
		if w.Code != tc.want {
			t.Errorf("error %v returned %d; want %d", tc.err, w.Code, tc.want)
		}
	}
}

func TestCustomerReceiptRejectsInvalidRequestIDBeforeRepository(t *testing.T) {
	repo := &fakeCheckoutRepository{}
	h := &Handler{Checkout: repo}
	r := httptest.NewRequest(http.MethodGet, "/api/customers/checkout/not-a-uuid", nil)
	r = r.WithContext(context.WithValue(r.Context(), actorKey, Actor{ID: 44, Kind: "customer"}))
	w := httptest.NewRecorder()
	h.customerCheckout(w, r, "not-a-uuid")
	if w.Code != http.StatusNotFound || repo.actorID != 0 {
		t.Fatalf("status=%d repository actor=%d", w.Code, repo.actorID)
	}
}
