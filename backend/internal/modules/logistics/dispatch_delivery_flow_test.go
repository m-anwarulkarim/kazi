package logistics

import (
	"bytes"
	"context"
	"math"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/validator"
)

func TestVerifyHandoverRequestAcceptsFourAndSixDigitPins(t *testing.T) {
	oid := uuid.New().String()
	for _, pin := range []string{"1234", "482913"} {
		body := bytes.NewBufferString(`{"order_id":"` + oid + `","pin":"` + pin + `"}`)
		var req VerifyHandoverRequest
		if err := validator.DecodeAndValidate(body, &req); err != nil {
			t.Fatalf("expected PIN %q to pass validation, got error: %v", pin, err)
		}
	}
	for _, badPin := range []string{"", "123", "1234567"} {
		body := bytes.NewBufferString(`{"order_id":"` + oid + `","pin":"` + badPin + `"}`)
		var req VerifyHandoverRequest
		if err := validator.DecodeAndValidate(body, &req); err == nil {
			t.Fatalf("expected PIN %q to fail validation", badPin)
		}
	}
}

func TestDispatchRingTimeAndCompositeETA(t *testing.T) {
	svc := NewLogisticsService(nil, nil, nil, nil)
	ctx := context.Background()
	confirmedAt := time.Now().UTC()

	// Fallback riderETA is 15m, handoverBuffer is 3m => prep=30m -> ringDelay=12m
	timing, err := svc.CalculateDispatchRingTime(ctx, confirmedAt, 30, 23.7461, 90.3742)
	if err != nil {
		t.Fatalf("CalculateDispatchRingTime failed: %v", err)
	}
	if timing.RingDelayMinutes != 12 || timing.ShouldDispatchNow {
		t.Fatalf("expected 12m delay and ShouldDispatchNow=false, got %+v", timing)
	}

	// Short prep time (10m <= 15m + 3m) => dispatch immediately
	urgent, err := svc.CalculateDispatchRingTime(ctx, confirmedAt, 10, 23.7461, 90.3742)
	if err != nil {
		t.Fatalf("CalculateDispatchRingTime urgent failed: %v", err)
	}
	if urgent.RingDelayMinutes != 0 || !urgent.ShouldDispatchNow {
		t.Fatalf("expected immediate dispatch for 10m prep, got %+v", urgent)
	}

	// Proximity constant guard: 100m apart passes 200m check, 350m fails
	nearKm := haversineDistance(23.7461, 90.3742, 23.7470, 90.3742)
	if nearKm*1000 > maxRestaurantArrivalRadiusMeters {
		t.Fatalf("expected ~100m to be within 200m radius, got %.1fm", nearKm*1000)
	}
	farKm := haversineDistance(23.7461, 90.3742, 23.7495, 90.3742)
	if math.Round(farKm*1000) <= maxRestaurantArrivalRadiusMeters {
		t.Fatalf("expected >300m to exceed 200m radius, got %.1fm", farKm*1000)
	}
}
