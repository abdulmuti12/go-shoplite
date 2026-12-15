package checkout

import (
	"errors"
	"testing"
	"time"
)

func TestOrderLifecycleTransitions(t *testing.T) {
	now := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	due := now.Add(time.Hour)
	paid := LifecycleState{Status: "processed", PaymentStatus: PaymentManual}
	shipped := LifecycleState{Status: "shipped", PaymentStatus: PaymentManual}
	waiting := LifecycleState{Status: "pending", PaymentStatus: PaymentWaiting, Fulfillment: Fulfillment{CanCancel: true, PaymentDueAt: &due}}
	for _, tc := range []struct {
		name  string
		in    LifecycleInput
		state LifecycleState
		at    time.Time
		want  LifecycleChange
	}{
		{"cancel unpaid", LifecycleInput{Action: Cancel}, waiting, now, LifecycleChange{"cancelled", PaymentCancel, true}},
		{"expiry at deadline", LifecycleInput{Action: Expire}, waiting, due, LifecycleChange{"expired", PaymentCancel, true}},
		{"expiry before deadline denied", LifecycleInput{Action: Expire}, waiting, now, LifecycleChange{}},
		{"cancel partially paid denied", LifecycleInput{Action: Cancel}, LifecycleState{Status: "pending", PaymentStatus: PaymentWaiting}, now, LifecycleChange{}},
		{"cancel paid denied", LifecycleInput{Action: Cancel}, paid, now, LifecycleChange{}},
		{"ship unpaid denied", LifecycleInput{Action: Ship}, waiting, now, LifecycleChange{}},
		{"ship paid", LifecycleInput{Action: Ship}, paid, now, LifecycleChange{Status: "shipped"}},
		{"deliver shipped", LifecycleInput{Action: Deliver}, shipped, now, LifecycleChange{Status: "delivered"}},
		{"refund before shipment", LifecycleInput{Action: Refund}, paid, now, LifecycleChange{"refunded", PaymentRefund, true}},
		{"refund shipped stock stays out", LifecycleInput{Action: Refund}, shipped, now, LifecycleChange{"refunded", PaymentRefund, false}},
		{"refund returned goods", LifecycleInput{Action: Refund, ReturnReceived: true}, shipped, now, LifecycleChange{"refunded", PaymentRefund, true}},
		{"refund already recorded denied", LifecycleInput{Action: Refund}, LifecycleState{Status: "refunded", PaymentStatus: PaymentRefund}, now, LifecycleChange{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			change, err := tc.in.Transition(tc.state, tc.at)
			if tc.want.Status == "" {
				if !errors.Is(err, ErrLifecycle) {
					t.Fatalf("transition returned %v, want lifecycle conflict", err)
				}
			} else if err != nil || change != tc.want {
				t.Fatalf("transition = %#v, %v; want %#v", change, err, tc.want)
			}
		})
	}
}

func TestShippingRequiresValidTracking(t *testing.T) {
	for _, input := range []LifecycleInput{
		{Action: Ship, TrackingCourier: "JNE"},
		{Action: Ship, TrackingNumber: "123"},
		{Action: Ship, TrackingCourier: "JNE", TrackingNumber: "ABC\n123"},
		{Action: Cancel, ReturnReceived: true},
	} {
		if err := input.Validate(); !errors.Is(err, ErrInput) {
			t.Fatalf("input %#v returned %v, want invalid input", input, err)
		}
	}
	valid := LifecycleInput{Action: Ship, TrackingCourier: " JNE ", TrackingNumber: " ABC-123 "}
	if err := valid.Validate(); err != nil || valid.TrackingCourier != "JNE" || valid.TrackingNumber != "ABC-123" {
		t.Fatalf("input %#v returned %v", valid, err)
	}
}
