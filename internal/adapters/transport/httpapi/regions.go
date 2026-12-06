package httpapi

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/theluxuryasia/api-backend-lap-go/internal/application/regions"
)

var regionLists = map[string]struct {
	level                                regions.Level
	table, idField, nameField, parentKey string
}{
	"get-province":    {regions.Province, "master_province", "prov_id", "prov_name", ""},
	"get-city":        {regions.City, "master_city", "city_id", "city_name", "prov_id"},
	"get-districts":   {regions.District, "master_district", "dis_id", "dis_name", "city_id"},
	"get-subdistrict": {regions.Village, "master_subdistrict", "subdis_id", "subdis_name", "dis_id"},
}

const maxClientID = 1<<53 - 1

func regionID(value any) uint64 {
	switch v := value.(type) {
	case string:
		id, err := strconv.ParseUint(strings.TrimSpace(v), 10, 64)
		if err == nil && id <= maxClientID {
			return id
		}
	case float64:
		if v >= 1 && v <= maxClientID && math.Trunc(v) == v {
			return uint64(v)
		}
	}
	return 0
}

func regionSelection(body map[string]any, keys [4]string) (regions.Selection, bool) {
	ids := [4]uint64{}
	for i, key := range keys {
		ids[i] = regionID(body[key])
		if ids[i] == 0 {
			return regions.Selection{}, false
		}
	}
	return regions.Selection{ProvinceID: ids[0], CityID: ids[1], DistrictID: ids[2], VillageID: ids[3]}, true
}

func (h *Handler) location(w http.ResponseWriter, r *http.Request, action string) {
	var body map[string]any
	if r.Method == http.MethodPost {
		var err error
		body, err = parseJSON(r)
		if err != nil {
			writeErr(w, 422, "Validation Error", "Data wilayah tidak valid.")
			return
		}
	}
	if action == "get-postal-code" {
		h.locationPostal(w, r, body)
		return
	}

	list := regionLists[action]
	parent := regionID(body[list.parentKey])
	if list.parentKey != "" && parent == 0 {
		writeErr(w, 422, "Validation Error", "Pilih wilayah induk yang valid.")
		return
	}
	if parent == 0 || parent >= regions.ImportedIDBase {
		entries, err := h.Regions.List(r.Context(), list.level, parent)
		if err != nil {
			h.handleError(w, err)
			return
		}
		if parent != 0 || len(entries) > 0 {
			rows := make([]map[string]any, 0, len(entries))
			for _, entry := range entries {
				row := map[string]any{list.idField: entry.ID, list.nameField: entry.Name, "code": entry.Code}
				if parent != 0 {
					row[list.parentKey] = entry.ParentID
				}
				rows = append(rows, row)
			}
			success(w, rows, "Success Load Data")
			return
		}
	}

	filters := map[string]any{}
	if parent != 0 {
		filters[list.parentKey] = parent
	}
	rows, err := h.CRUD.Repo.All(r.Context(), list.table, filters)
	if err != nil {
		h.handleError(w, err)
		return
	}
	success(w, rows, "Success Load Data")
}

func (h *Handler) locationPostal(w http.ResponseWriter, r *http.Request, body map[string]any) {
	selected, ok := regionSelection(body, [4]string{"prov_id", "city_id", "dis_id", "subdis_id"})
	if !ok {
		writeErr(w, 422, "Validation Error", "Pilihan wilayah wajib diisi.")
		return
	}
	address, err := h.Regions.Resolve(r.Context(), selected)
	if errors.Is(err, regions.ErrNotFound) {
		writeErr(w, 422, "Validation Error", err.Error())
		return
	}
	if err != nil {
		h.handleError(w, err)
		return
	}
	if !regions.ValidPostalCode(address.PostalCode) {
		success(w, nil, "Success Load Data")
		return
	}
	success(w, map[string]any{
		"postal_id": address.PostalID, "postal_code": address.PostalCode, "prov_id": selected.ProvinceID,
		"city_id": selected.CityID, "dis_id": selected.DistrictID, "subdis_id": selected.VillageID,
	}, "Success Load Data")
}

func (h *Handler) applyAddressRegion(w http.ResponseWriter, r *http.Request, body map[string]any) bool {
	selected, ok := regionSelection(body, [4]string{"province_id", "city_id", "district_id", "subdistrict_id"})
	if !ok {
		writeErr(w, 422, "Validation Error", "Pilihan wilayah wajib diisi.")
		return false
	}
	address, err := h.Regions.Resolve(r.Context(), selected)
	if errors.Is(err, regions.ErrNotFound) {
		writeErr(w, 422, "Validation Error", err.Error())
		return false
	}
	if err != nil {
		h.handleError(w, err)
		return false
	}
	postal, err := regions.ResolvePostalCode(address.PostalCode, str(body["postal_code"]))
	if err != nil {
		writeErr(w, 422, "Validation Error", err.Error())
		return false
	}
	body["province_id"], body["province_name"] = selected.ProvinceID, address.Province
	body["city_id"], body["city_name"] = selected.CityID, address.City
	body["district_id"], body["district_name"] = selected.DistrictID, address.District
	body["subdistrict_id"], body["subdistrict_name"] = selected.VillageID, address.Village
	body["postal_code"] = postal
	return true
}
