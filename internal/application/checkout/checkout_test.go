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

func TestPaymentStatusVocabulary(t *testing.T) {
	for _, status := range []string{"waiting-payment", "paid", "paid-manual", "failed", "refunded", "cancel"} {
		if !ValidPaymentStatus(status) {
			t.Errorf("payment status %q should be valid", status)
		}
	}
	for _, status := range []string{"", "pending", "PAID", "paid-manually", " paid "} {
		if ValidPaymentStatus(status) {
			t.Errorf("payment status %q should be rejected", status)
		}
	}
}

func TestCheckoutInputValidationMatrix(t *testing.T) {
	validAddress := Address{
		RecipientName: " Penerima Uji ", Phone: "0813 5550-1234", AddressLine: " Jl. Uji No. 10 ",
		City: " Bandung ", Province: " Jawa Barat ", PostalCode: "40111",
	}
	base := func() Input {
		address := validAddress
		return Input{RequestID: testRequestID, ProductID: 10, Quantity: 2, ExpectedPrice: 125000, ShippingAddress: &address}
	}
	tests := []struct {
		name   string
		change func(*Input)
		valid  bool
	}{
		{"new address", func(*Input) {}, true},
		{"saved address", func(in *Input) { in.AddressID = 7; in.ShippingAddress = nil }, true},
		{"missing address", func(in *Input) { in.ShippingAddress = nil }, false},
		{"two address sources", func(in *Input) { in.AddressID = 7 }, false},
		{"invalid request id", func(in *Input) { in.RequestID = "not-a-uuid" }, false},
		{"zero product", func(in *Input) { in.ProductID = 0 }, false},
		{"zero quantity", func(in *Input) { in.Quantity = 0 }, false},
		{"negative price", func(in *Input) { in.ExpectedPrice = -1 }, false},
		{"subtotal overflow", func(in *Input) { in.Quantity = 2; in.ExpectedPrice = MaxRupiah }, false},
		{"short phone", func(in *Input) { in.ShippingAddress.Phone = "123" }, false},
		{"invalid phone characters", func(in *Input) { in.ShippingAddress.Phone = "0812-ABC-999" }, false},
		{"invalid postal code", func(in *Input) { in.ShippingAddress.PostalCode = "4011" }, false},
		{"empty trimmed city", func(in *Input) { in.ShippingAddress.City = "  " }, false},
		{"recipient too long", func(in *Input) { in.ShippingAddress.RecipientName = strings.Repeat("a", 101) }, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := base()
			tc.change(&input)
			if err := input.Validate(); (err == nil) != tc.valid {
				t.Fatalf("valid=%v, err=%v, input=%#v", tc.valid, err, input)
			}
			if tc.name == "new address" && (input.ShippingAddress.RecipientName != "Penerima Uji" || input.ShippingAddress.City != "Bandung") {
				t.Fatalf("address was not normalized: %#v", input.ShippingAddress)
			}
		})
	}
}

func TestShippingCostValidation(t *testing.T) {
	address := Address{RecipientName: "Penerima", Phone: "08123456789", AddressLine: "Jl. Uji", City: "Bandung", Province: "Jawa Barat", PostalCode: "40111"}
	in := Input{RequestID: testRequestID, ProductID: 10, Quantity: 1, ExpectedPrice: 125000, ShippingAddress: &address, ShippingCost: 18000, ShippingCourier: "jne", ShippingService: "REG", ShippingName: "JNE Reguler"}
	if err := in.Validate(); err != nil {
		t.Fatalf("valid shipping fields rejected: %v", err)
	}
	for _, cost := range []int64{-1, MaxRupiah + 1} {
		in := Input{RequestID: testRequestID, ProductID: 10, Quantity: 1, ExpectedPrice: 125000, AddressID: 7, ShippingCost: cost}
		if err := in.Validate(); err != ErrInput {
			t.Fatalf("shipping cost %d err=%v; want ErrInput", cost, err)
		}
	}
	in.ShippingCourier = strings.Repeat("x", 101)
	if err := in.Validate(); err != ErrInput {
		t.Fatalf("oversized courier err=%v; want ErrInput", err)
	}
}

func TestCartCheckoutLimitsAndCanonicalOrder(t *testing.T) {
	items := make([]Item, MaxItems)
	for i := range items {
		items[i] = Item{ProductID: uint64(MaxItems - i), Quantity: 1, ExpectedPrice: 1}
	}
	input := Input{RequestID: testRequestID, AddressID: 7, Items: items}
	if err := input.Validate(); err != nil {
		t.Fatal(err)
	}
	for i, item := range input.Items {
		if item.ProductID != uint64(i+1) {
			t.Fatalf("items are not sorted canonically: %#v", input.Items)
		}
	}
	input.Items = append(input.Items, Item{ProductID: MaxItems + 1, Quantity: 1, ExpectedPrice: 1})
	if err := input.Validate(); err == nil {
		t.Fatal("cart above MaxItems was accepted")
	}
}
