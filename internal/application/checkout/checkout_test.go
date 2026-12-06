package checkout

import (
	"encoding/json"
	"strings"
	"testing"
)

const testRequestID = "12345678-1234-4123-8123-123456789abc"

func TestCartCheckoutValidation(t *testing.T) {
	first := Item{ProductID: 1, Quantity: 2, ExpectedPrice: 125000}
	second := Item{ProductID: 2, Quantity: 1, ExpectedPrice: 10000}
	for _, tc := range []struct {
		name  string
		items []Item
		valid bool
	}{
		{"valid cart", []Item{second, first}, true},
		{"empty cart", []Item{}, false},
		{"duplicate product", []Item{first, first}, false},
		{"combined amount too large", []Item{{1, 1, MaxRupiah}, second}, false},
		{"bad quantity", []Item{{1, 0, 125000}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := Input{RequestID: testRequestID, AddressID: 7, Items: tc.items}
			if err := input.Validate(); (err == nil) != tc.valid {
				t.Fatalf("valid=%v, err=%v", tc.valid, err)
			}
			if tc.valid && (input.Items[0] != first || input.Items[1] != second) {
				t.Fatalf("line locks must be ordered by product: %#v", input.Items)
			}
		})
	}
}

func TestLegacyCheckoutKeepsReceiptKeyInput(t *testing.T) {
	input := Input{RequestID: testRequestID, ProductID: 10, Quantity: 2, ExpectedPrice: 125000, AddressID: 7}
	if err := input.Validate(); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	const expected = `{"request_id":"` + testRequestID + `","product_id":10,"quantity":2,"expected_unit_price":125000,"address_id":7,"shipping_address":null}`
	if string(encoded) != expected || strings.Contains(string(encoded), "items") {
		t.Fatalf("legacy checkout hash input changed: %s", encoded)
	}
	input.Items = []Item{{ProductID: 10, Quantity: 2, ExpectedPrice: 125000}}
	if err := input.Validate(); err == nil {
		t.Fatal("mixed cart and legacy checkout was accepted")
	}
}
