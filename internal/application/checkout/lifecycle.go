package checkout

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const PaymentWindow = 24 * time.Hour

const (
	Cancel  = "cancel"
	Expire  = "expire"
	Ship    = "ship"
	Deliver = "deliver"
	Refund  = "refund"
)

var (
	ErrLifecycle  = errors.New("Tindakan ini tidak tersedia untuk status pesanan saat ini.")
	ErrPaymentDue = errors.New("Batas pembayaran sudah lewat.")
	resiPattern   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ._/-]{0,99}$`)
)

type Fulfillment struct {
	CanCancel       bool       `json:"can_cancel"`
	PaymentDueAt    *time.Time `json:"payment_due_at,omitempty"`
	TrackingNumber  string     `json:"tracking_number,omitempty"`
	TrackingCourier string     `json:"tracking_courier,omitempty"`
	ShippedAt       *time.Time `json:"shipped_at,omitempty"`
	DeliveredAt     *time.Time `json:"delivered_at,omitempty"`
	RefundedAt      *time.Time `json:"refunded_at,omitempty"`
}

type LifecycleInput struct {
	Action          string `json:"-"`
	TrackingNumber  string `json:"tracking_number"`
	TrackingCourier string `json:"tracking_courier"`
	ReturnReceived  bool   `json:"return_received"`
}

func (in *LifecycleInput) Validate() error {
	in.TrackingNumber = strings.TrimSpace(in.TrackingNumber)
	in.TrackingCourier = strings.TrimSpace(in.TrackingCourier)
	switch in.Action {
	case Ship:
		if !resiPattern.MatchString(in.TrackingNumber) || in.TrackingCourier == "" ||
			utf8.RuneCountInString(in.TrackingCourier) > 100 || strings.IndexFunc(in.TrackingCourier, unicode.IsControl) >= 0 {
			return ErrInput
		}
	case Cancel, Expire, Deliver, Refund:
	default:
		return ErrInput
	}
	if (in.Action != Refund && in.ReturnReceived) ||
		(in.Action != Ship && (in.TrackingNumber != "" || in.TrackingCourier != "")) {
		return ErrInput
	}
	return nil
}

type LifecycleState struct {
	Status, PaymentStatus string
	Fulfillment
}

type LifecycleChange struct {
	Status, PaymentStatus string
	RestoreStock          bool
}

func (in LifecycleInput) Transition(state LifecycleState, now time.Time) (LifecycleChange, error) {
	paid := state.PaymentStatus == PaymentPaid || state.PaymentStatus == PaymentManual
	due := state.PaymentDueAt != nil && !now.Before(*state.PaymentDueAt)
	switch in.Action {
	case Cancel, Expire:
		if state.Status == "pending" && state.CanCancel && (in.Action == Cancel || due) {
			status := "cancelled"
			if due {
				status = "expired"
			}
			return LifecycleChange{Status: status, PaymentStatus: PaymentCancel, RestoreStock: true}, nil
		}
	case Ship:
		if paid && state.Status == "processed" {
			return LifecycleChange{Status: "shipped"}, nil
		}
	case Deliver:
		if paid && state.Status == "shipped" {
			return LifecycleChange{Status: "delivered"}, nil
		}
	case Refund:
		if paid && (state.Status == "processed" || state.Status == "shipped" || state.Status == "delivered" || state.Status == "completed") {
			return LifecycleChange{Status: "refunded", PaymentStatus: PaymentRefund,
				RestoreStock: state.Status == "processed" || in.ReturnReceived}, nil
		}
	}
	return LifecycleChange{}, ErrLifecycle
}

type LifecycleRepository interface {
	ChangeOrder(context.Context, uint64, LifecycleInput) (map[string]any, error)
	CancelCustomerOrder(context.Context, uint64, string) error
}
