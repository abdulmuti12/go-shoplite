package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
