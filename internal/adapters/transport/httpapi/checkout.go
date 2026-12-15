package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"mime"
	"net/http"
	"strconv"

	"github.com/theluxuryasia/api-backend-lap-go/internal/application/checkout"
)

func decodeCheckout(w http.ResponseWriter, r *http.Request) (checkout.Input, int) {
	// A zero checkout price is valid only when the caller explicitly confirms it.
	type line struct {
		checkout.Item
		ExpectedPrice *int64 `json:"expected_unit_price"`
	}
	var body struct {
		checkout.Input
		ExpectedPrice *int64 `json:"expected_unit_price"`
		Items         []line `json:"items"`
	}
	if mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mediaType != "application/json" {
		return body.Input, http.StatusUnsupportedMediaType
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&body)
	if err == nil {
		err = decoder.Decode(new(any))
		if err == nil {
			return body.Input, http.StatusUnprocessableEntity
		}
	}
	var sizeError *http.MaxBytesError
	if errors.As(err, &sizeError) {
		return body.Input, http.StatusRequestEntityTooLarge
	}
	if err != io.EOF {
		return body.Input, http.StatusUnprocessableEntity
	}
	input := body.Input
	if body.ExpectedPrice != nil {
		input.ExpectedPrice = *body.ExpectedPrice
	}
	if body.Items != nil {
		input.Items = make([]checkout.Item, 0, len(body.Items))
		for _, item := range body.Items {
			if item.ExpectedPrice == nil {
				return input, http.StatusUnprocessableEntity
			}
			item.Item.ExpectedPrice = *item.ExpectedPrice
			input.Items = append(input.Items, item.Item)
		}
	} else if body.ExpectedPrice == nil {
		return input, http.StatusUnprocessableEntity
	}
	if input.Validate() != nil {
		return input, http.StatusUnprocessableEntity
	}
	return input, 0
}

func (h *Handler) customerCheckout(w http.ResponseWriter, r *http.Request, requestID string) {
	w.Header().Set("Cache-Control", "no-store")
	actor := ActorFrom(r.Context())
	if r.Method == http.MethodGet {
		if !checkout.ValidRequestID(requestID) {
			writeErr(w, http.StatusNotFound, "Not Found", checkout.ErrReceipt.Error())
			return
		}
		receipt, err := h.Checkout.Receipt(r.Context(), actor.ID, requestID)
		if err != nil {
			h.checkoutError(w, err)
			return
		}
		success(w, receipt, "Pesanan ditemukan.")
		return
	}

	input, status := decodeCheckout(w, r)
	if status != 0 {
		writeErr(w, status, "Validation Error", checkout.ErrInput.Error())
		return
	}
	receipt, created, err := h.Checkout.Place(r.Context(), actor.ID, input)
	if err != nil {
		h.checkoutError(w, err)
		return
	}
	status = http.StatusOK
	if created {
		status = http.StatusCreated
	}
	jsonOut(w, status, map[string]any{"success": true, "message": "Pesanan diterima.", "data": receipt, "status": status})
}

func (h *Handler) customerOrderHistory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	page := 1
	if values, supplied := r.URL.Query()["page"]; supplied {
		value, err := strconv.Atoi(values[0])
		if len(values) != 1 || err != nil || value < 1 || value > math.MaxInt/checkout.HistoryPageSize {
			writeErr(w, http.StatusUnprocessableEntity, "Validation Error", "Nomor halaman pesanan tidak valid.")
			return
		}
		page = value
	}
	history, err := h.Checkout.History(r.Context(), ActorFrom(r.Context()).ID, page)
	if err != nil {
		h.handleError(w, err)
		return
	}
	success(w, history, "Riwayat pesanan ditemukan.")
}

func (h *Handler) checkoutError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, checkout.ErrInput):
		writeErr(w, http.StatusUnprocessableEntity, "Validation Error", err.Error())
	case errors.Is(err, checkout.ErrAddress), errors.Is(err, checkout.ErrReceipt):
		writeErr(w, http.StatusNotFound, "Not Found", err.Error())
	case errors.Is(err, checkout.ErrAccount):
		writeErr(w, http.StatusForbidden, "Forbidden", err.Error())
	case errors.Is(err, checkout.ErrProduct), errors.Is(err, checkout.ErrStock),
		errors.Is(err, checkout.ErrPrice), errors.Is(err, checkout.ErrRequest):
		writeErr(w, http.StatusConflict, "Conflict", err.Error())
	default:
		h.handleError(w, err)
	}
}
