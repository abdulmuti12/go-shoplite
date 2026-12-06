package httpapi

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/theluxuryasia/api-backend-lap-go/internal/application/regions"
	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/ports"
)

type testCustomerAddresses struct {
	customerID, addressID uint64
	values                map[string]any
	err                   error
}

func (s *testCustomerAddresses) SaveCustomerAddress(_ context.Context, customerID, addressID uint64, values map[string]any) (map[string]any, error) {
	s.customerID, s.addressID, s.values = customerID, addressID, values
	return values, s.err
}

func TestEditCustomerAddress(t *testing.T) {
	for _, tc := range []struct {
		name    string
		fields  map[string]any
		saveErr error
		status  int
	}{
		{"keep checkout location", map[string]any{"id": float64(10), "address_detail": "", "is_default": false, "user_id": 99}, nil, 200},
		{"canonical new location", map[string]any{"id": "10", "province_id": "10000000032", "city_id": "10000003273",
			"district_id": "10000327301", "subdistrict_id": "13273011001", "province_name": "Ignored", "postal_code": "40152"}, nil, 200},
		{"other owner", map[string]any{"id": "10", "is_default": true}, ports.ErrCustomerAddressNotFound, 404},
		{"partial location", map[string]any{"id": "10", "postal_code": "40152"}, nil, 422},
		{"missing id", nil, nil, 422},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &testCustomerAddresses{err: tc.saveErr}
			h := Handler{Addresses: store, Regions: &testRegions{address: regions.Address{
				Province: "Jawa Barat", City: "Kota Bandung", District: "Sukasari", Village: "Sukarasa", PostalCode: "40152",
			}}}
			body := map[string]any{"recipient_name": " Penerima ", "phone": "081355501234", "address_line": "Jalan Uji"}
			for key, value := range tc.fields {
				body[key] = value
			}
			r := httptest.NewRequest("POST", "/", nil)
			r = r.WithContext(context.WithValue(r.Context(), actorKey, Actor{ID: 7, Kind: "customer"}))
			w := httptest.NewRecorder()
			h.saveAddress(w, r, true, body)
			if w.Code != tc.status {
				t.Fatalf("status %d, expected %d: %s", w.Code, tc.status, w.Body)
			}
			if tc.status == 422 {
				if store.values != nil {
					t.Fatal("invalid request reached the repository")
				}
				return
			}
			if store.customerID != 7 || store.addressID != 10 || store.values["user_id"] != nil || store.values["recipient_name"] != "Penerima" {
				t.Fatalf("unexpected update: %#v", store)
			}
			if tc.name == "keep checkout location" {
				if _, gotRegion := store.values["postal_code"]; gotRegion || store.values["is_default"] != false || store.values["address_detail"] != "" {
					t.Fatalf("unexpected update for an existing address: %#v", store.values)
				}
			}
			if tc.name == "canonical new location" && (store.values["province_name"] != "Jawa Barat" || store.values["postal_code"] != "40152") {
				t.Fatalf("expected canonical region: %#v", store.values)
			}
		})
	}
}
