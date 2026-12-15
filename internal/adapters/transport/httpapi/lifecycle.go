package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/theluxuryasia/api-backend-lap-go/internal/application/checkout"
)

func (h *Handler) cancelCustomerOrder(w http.ResponseWriter, r *http.Request, requestID string) {
	w.Header().Set("Cache-Control", "no-store")
	if !checkout.ValidRequestID(requestID) {
		h.lifecycleError(w, checkout.ErrReceipt)
		return
	}
	if err := h.Lifecycle.CancelCustomerOrder(r.Context(), ActorFrom(r.Context()).ID, requestID); err != nil {
		h.lifecycleError(w, err)
		return
	}
	h.invalidateOrderLifecycle()
	success(w, nil, "Pesanan telah dibatalkan.")
}

func (h *Handler) changeOrderFulfillment(w http.ResponseWriter, r *http.Request, rawID, operation string) {
	w.Header().Set("Cache-Control", "no-store")
	id := uintID(rawID)
	if id == 0 || (operation != checkout.Cancel && operation != checkout.Ship && operation != checkout.Deliver && operation != checkout.Refund) {
		h.lifecycleError(w, checkout.ErrPaymentTransaction)
		return
	}
	input := checkout.LifecycleInput{Action: operation}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || decoder.Decode(new(any)) != io.EOF {
		h.lifecycleError(w, checkout.ErrInput)
		return
	}
	record, err := h.Lifecycle.ChangeOrder(r.Context(), id, input)
	if err != nil {
		h.lifecycleError(w, err)
		return
	}
	h.invalidateOrderLifecycle()
	success(w, h.present(r, "transaction", record, false), "Status pesanan diperbarui.")
}

func (h *Handler) invalidateOrderLifecycle() {
	h.invalidateTable("transaction")
	h.invalidateTable("order")
	h.invalidateTable("product")
}

func (h *Handler) lifecycleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, checkout.ErrInput):
		writeErr(w, 422, "Validation Error", "Data tindakan pesanan tidak valid. Cek nama kurir dan nomor resi.")
	case errors.Is(err, checkout.ErrLifecycle):
		writeErr(w, 409, "Conflict", err.Error())
	case errors.Is(err, checkout.ErrReceipt), errors.Is(err, checkout.ErrPaymentTransaction):
		writeErr(w, 404, "Not Found", err.Error())
	default:
		h.handleError(w, err)
	}
}
