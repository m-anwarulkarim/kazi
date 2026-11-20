package order

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCollectAndApplyGeo(t *testing.T) {
	m1, d1, d2 := uuid.New(), uuid.New(), uuid.New()
	d1s, d2s := d1.String(), d2.String()
	mlat := 23.8
	resps := []OrderResponse{
		{RestaurantID: m1.String(), RiderID: &d1s, Status: StatusOnTheWay},
		{RestaurantID: m1.String(), RiderID: &d2s, Status: "delivered"},
		{RestaurantID: uuid.New().String(), MerchantLat: &mlat, Status: StatusPending},
	}

	mIDs, rIDs := collectGeoLookups(resps)
	if len(mIDs) != 1 || mIDs[0] != m1 {
		t.Fatalf("expected one distinct merchant lookup, got %v", mIDs)
	}
	if len(rIDs) != 1 || rIDs[0] != d1 {
		t.Fatalf("expected only the active order's rider, got %v", rIDs)
	}

	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	applyGeo(resps,
		map[uuid.UUID]geoPoint{m1: {Lat: 23.75, Lng: 90.37}},
		map[uuid.UUID]geoPoint{d1: {Lat: 23.76, Lng: 90.38, At: &at}, d2: {Lat: 1, Lng: 1}},
	)

	if resps[0].MerchantLat == nil || *resps[0].MerchantLat != 23.75 {
		t.Fatal("merchant coords not applied")
	}
	if resps[0].RiderLat == nil || *resps[0].RiderLng != 90.38 || resps[0].RiderLocationAt == nil {
		t.Fatal("rider coords/timestamp not applied")
	}
	if resps[1].RiderLat != nil {
		t.Fatal("delivered order must not expose rider position")
	}
	if *resps[2].MerchantLat != 23.8 {
		t.Fatal("existing merchant coords must be kept")
	}
}
