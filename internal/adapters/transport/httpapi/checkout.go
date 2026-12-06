package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/theluxuryasia/api-backend-lap-go/internal/application/checkout"
)

func decodeCheckout(w http.ResponseWriter, r *http.Request) (checkout.Input, int) {
	var input checkout.Input
	if mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mediaType != "application/json" {
		return input, http.StatusUnsupportedMediaType
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&input)
	if err == nil {
		err = decoder.Decode(new(any))
		if err == nil {
			return input, http.StatusUnprocessableEntity
		}
	}
	var sizeError *http.MaxBytesError
	if errors.As(err, &sizeError) {
		return input, http.StatusRequestEntityTooLarge
	}
	if err != io.EOF || input.Validate() != nil {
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
