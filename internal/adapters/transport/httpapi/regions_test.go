package httpapi

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theluxuryasia/api-backend-lap-go/internal/application/regions"
)

type testRegions struct {
	address regions.Address
	err     error
	seen    regions.Selection
}

func (s *testRegions) List(_ context.Context, _ regions.Level, parent uint64) ([]regions.Entry, error) {
	return []regions.Entry{{ID: 13273011001, Code: "32.73.01.1001", ParentID: parent, Name: "Sukarasa"}}, nil
}

func (s *testRegions) Resolve(_ context.Context, selection regions.Selection) (regions.Address, error) {
	s.seen = selection
	return s.address, s.err
}

func TestImportedRegionListPreservesFrontendFields(t *testing.T) {
	handler := Handler{Regions: &testRegions{}}
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/", strings.NewReader(`{"dis_id":10000327301}`))
	r.Header.Set("Content-Type", "application/json")
	handler.location(w, r, "get-subdistrict")
	var result struct {
		Data []struct {
			ID     uint64 `json:"subdis_id"`
			Name   string `json:"subdis_name"`
			Parent uint64 `json:"dis_id"`
			Code   string `json:"code"`
		}
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if w.Code != 200 || len(result.Data) != 1 || result.Data[0].Name != "Sukarasa" ||
		result.Data[0].ID != 13273011001 || result.Data[0].Parent != 10000327301 || result.Data[0].Code != "32.73.01.1001" {
		t.Fatalf("unexpected region list: %d %s", w.Code, w.Body)
	}
}

func TestApplyAddressRegion(t *testing.T) {
	for _, tc := range []struct {
		name    string
		postal  string
		invalid bool
		err     error
		status  int
	}{
		{"canonical names", "", false, nil, 200},
		{"mismatched hierarchy", "40152", false, regions.ErrNotFound, 422},
		{"mismatched postal code", "40200", false, nil, 422},
		{"fractional ID", "40152", true, nil, 422},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &testRegions{address: regions.Address{Province: "Jawa Barat", City: "Kota Bandung", District: "Sukasari",
				Village: "Sukarasa", PostalCode: "40152"}, err: tc.err}
			h := Handler{Regions: repo}
			body := map[string]any{"province_id": "10000000032", "city_id": float64(10000003273), "district_id": "10000327301",
				"subdistrict_id": float64(13273011001), "province_name": "Ubah nama", "postal_code": tc.postal}
			if tc.invalid {
				body["subdistrict_id"] = float64(1.25)
			}
			w := httptest.NewRecorder()
			ok := h.applyAddressRegion(w, httptest.NewRequest("POST", "/", nil), body)
			if w.Code != tc.status || ok != (tc.status == 200) {
				t.Fatalf("unexpected response: %d %s", w.Code, w.Body)
			}
			if ok && (repo.seen.VillageID != 13273011001 || body["postal_code"] != "40152" || body["province_name"] != "Jawa Barat") {
				t.Fatalf("did not use canonical data: %+v", body)
			}
		})
	}
}
