package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/ports"
)

func (h *Handler) saveAddress(w http.ResponseWriter, r *http.Request, updating bool, body map[string]any) {
	var addressID uint64
	if updating {
		addressID = regionID(body["id"])
		if addressID == 0 {
			writeErr(w, 422, "Validation Error", "ID alamat tidak valid.")
			return
		}
	}

	values := make(map[string]any)
	for _, key := range []string{"recipient_name", "phone", "address_line", "address_detail"} {
		raw, present := body[key]
		if key == "address_detail" && raw == nil {
			if present {
				values[key] = nil
			}
			continue
		}
		value, isText := raw.(string)
		value = strings.TrimSpace(value)
		if !isText || (value == "" && key != "address_detail") {
			writeErr(w, 422, "Validation Error", key+" tidak valid.")
			return
		}
		values[key] = value
	}
	if raw, present := body["is_default"]; present {
		switch str(raw) {
		case "true", "1":
			values["is_default"] = true
		case "false", "0":
			values["is_default"] = false
		default:
			writeErr(w, 422, "Validation Error", "Pilihan alamat utama tidak valid.")
			return
		}
	}

	// An edit without region fields keeps the original location, including
	// addresses entered manually during checkout and older catalog entries.
	region := make(map[string]any)
	for _, key := range []string{"province_id", "city_id", "district_id", "subdistrict_id", "postal_code"} {
		if value, present := body[key]; present {
			region[key] = value
		}
	}
	if !updating || len(region) > 0 {
		if !h.applyAddressRegion(w, r, region) {
			return
		}
		for key, value := range region {
			values[key] = value
		}
	}

	row, err := h.Addresses.SaveCustomerAddress(r.Context(), ActorFrom(r.Context()).ID, addressID, values)
	if errors.Is(err, ports.ErrCustomerAddressNotFound) {
		writeErr(w, 404, "Not Found", "Alamat tidak ditemukan.")
		return
	}
	if err != nil {
		h.handleError(w, err)
		return
	}
	if updating {
		success(w, row, "Alamat diperbarui.")
		return
	}
	success(w, row, "Address created successfully")
}
