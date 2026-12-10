package logistics

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestSmartDispatch_FourTierCascadePriority(t *testing.T) {
	now := time.Now().UTC()
	cfg := DefaultSmartDispatchConfig()
	merchantA := uuid.New()
	merchantB := uuid.New()

	orderCtx := DispatchOrderContext{
		OrderID:       uuid.New(),
		MerchantID:    merchantA,
		TripMeters:    1200,
		CargoWeightKg: 2.0,
	}

	ownRiderA := DispatchCandidate{
		DriverID:    uuid.New(),
		Status:      "online",
		IsVerified:  true,
		FleetType:   FleetTypeMerchantOwn,
		MerchantID:  &merchantA,
		VehicleType: "motorcycle",
		MaxWeightKg: 10,
		MaxCapacity: 3,
		DistanceKm:  3.0, // Farther than KAZI rider, but Tier 1 still wins
		RatingAvg:   4.5,
	}
	ownRiderOtherMerchant := DispatchCandidate{
		DriverID:    uuid.New(),
		Status:      "online",
		IsVerified:  true,
		FleetType:   FleetTypeMerchantOwn,
		MerchantID:  &merchantB,
		VehicleType: "motorcycle",
		MaxWeightKg: 10,
		MaxCapacity: 3,
		DistanceKm:  0.2,
		RatingAvg:   5.0,
	}
	kaziRider := DispatchCandidate{
		DriverID:    uuid.New(),
		Status:      "online",
		IsVerified:  true,
		FleetType:   FleetTypeKaziSystem,
		VehicleType: "motorcycle",
		MaxWeightKg: 10,
		MaxCapacity: 3,
		DistanceKm:  0.5,
		RatingAvg:   4.9,
	}
	thirdPartyRider := DispatchCandidate{
		DriverID:    uuid.New(),
		Status:      "online",
		IsVerified:  true,
		FleetType:   FleetTypeThirdParty,
		VehicleType: "motorcycle",
		MaxWeightKg: 10,
		MaxCapacity: 3,
		DistanceKm:  0.1,
		RatingAvg:   5.0,
	}

	// Tier 1: Merchant's own rider wins over closer KAZI and 3PL riders
	dec := EvaluateCascade([]DispatchCandidate{thirdPartyRider, kaziRider, ownRiderOtherMerchant, ownRiderA}, orderCtx, cfg, now)
	if dec.Tier != CascadeTierMerchantOwn || dec.Selected == nil || dec.Selected.Candidate.DriverID != ownRiderA.DriverID {
		t.Fatalf("expected Tier 1 merchant_own rider %s, got tier=%s selected=%v", ownRiderA.DriverID, dec.Tier, dec.Selected)
	}

	// Tier 2: Without merchant A's own rider, merchant B's rider is ignored and KAZI system wins over 3PL
	dec = EvaluateCascade([]DispatchCandidate{thirdPartyRider, ownRiderOtherMerchant, kaziRider}, orderCtx, cfg, now)
	if dec.Tier != CascadeTierKaziSystem || dec.Selected == nil || dec.Selected.Candidate.DriverID != kaziRider.DriverID {
		t.Fatalf("expected Tier 2 kazi_system rider %s, got tier=%s selected=%v", kaziRider.DriverID, dec.Tier, dec.Selected)
	}

	// Tier 3: Without Merchant A or KAZI riders, 3PL wins when Auto3PLFallbackEnabled == true
	dec = EvaluateCascade([]DispatchCandidate{ownRiderOtherMerchant, thirdPartyRider}, orderCtx, cfg, now)
	if dec.Tier != CascadeTierThirdParty || dec.Selected == nil || dec.Selected.Candidate.DriverID != thirdPartyRider.DriverID {
		t.Fatalf("expected Tier 3 third_party rider %s, got tier=%s selected=%v", thirdPartyRider.DriverID, dec.Tier, dec.Selected)
	}

	// Tier 3 disabled -> falls through cleanly to Tier 4 admin_fallback
	cfgNo3PL := cfg
	cfgNo3PL.Auto3PLFallbackEnabled = false
	dec = EvaluateCascade([]DispatchCandidate{ownRiderOtherMerchant, thirdPartyRider}, orderCtx, cfgNo3PL, now)
	if dec.Tier != CascadeTierAdminFallback || !dec.FallbackToAdmin || dec.Selected != nil {
		t.Fatalf("expected Tier 4 admin_fallback when 3PL disabled, got tier=%s fallback=%v", dec.Tier, dec.FallbackToAdmin)
	}

	// Tier 4: Empty pool -> graceful admin_fallback (never fails)
	dec = EvaluateCascade(nil, orderCtx, cfg, now)
	if dec.Tier != CascadeTierAdminFallback || !dec.FallbackToAdmin || dec.Selected != nil {
		t.Fatalf("expected Tier 4 admin_fallback on empty pool, got tier=%s fallback=%v", dec.Tier, dec.FallbackToAdmin)
	}
}

func TestSmartDispatch_DistanceByVehiclePreference(t *testing.T) {
	now := time.Now().UTC()
	cfg := DefaultSmartDispatchConfig()

	makeCand := func(vType string, maxW float64) DispatchCandidate {
		return DispatchCandidate{
			DriverID:        uuid.New(),
			Status:          "online",
			IsVerified:      true,
			FleetType:       FleetTypeKaziSystem,
			VehicleType:     vType,
			MaxWeightKg:     maxW,
			MaxCapacity:     3,
			DistanceKm:      1.0,
			RatingAvg:       4.8,
			AcceptanceRate:  0.9,
			TotalDeliveries: 100,
		}
	}

	bike := makeCand("bicycle", 5)
	evBike := makeCand("ev_bike", 8)
	moto := makeCand("motorcycle", 10)
	car := makeCand("car", 35)
	pool := []DispatchCandidate{car, moto, evBike, bike}

	// 150m short hop: bicycle > ev_bike > motorcycle > car
	shortOrder := DispatchOrderContext{
		OrderID:       uuid.New(),
		TripMeters:    150,
		CargoWeightKg: 1.5,
	}
	shortRanked := SelectSmartDispatchCandidates(pool, shortOrder, cfg, now)
	if len(shortRanked) != 4 {
		t.Fatalf("expected 4 eligible riders for short hop, got %d", len(shortRanked))
	}
	wantShort := []string{"bicycle", "ev_bike", "motorcycle", "car"}
	for i, want := range wantShort {
		if shortRanked[i].Candidate.VehicleType != want {
			t.Fatalf("short hop rank %d: want %s, got %s (score=%.2f)", i, want, shortRanked[i].Candidate.VehicleType, shortRanked[i].Score)
		}
	}

	// 4500m long hop: car > motorcycle > ev_bike > bicycle
	longOrder := DispatchOrderContext{
		OrderID:       uuid.New(),
		TripMeters:    4500,
		CargoWeightKg: 1.5,
	}
	longRanked := SelectSmartDispatchCandidates(pool, longOrder, cfg, now)
	if len(longRanked) != 4 {
		t.Fatalf("expected 4 eligible riders for long hop, got %d", len(longRanked))
	}
	wantLong := []string{"car", "motorcycle", "ev_bike", "bicycle"}
	for i, want := range wantLong {
		if longRanked[i].Candidate.VehicleType != want {
			t.Fatalf("long hop rank %d: want %s, got %s (score=%.2f)", i, want, longRanked[i].Candidate.VehicleType, longRanked[i].Score)
		}
	}
}

func TestSmartDispatch_CargoWeightAndSlotCapacity(t *testing.T) {
	now := time.Now().UTC()
	cfg := DefaultSmartDispatchConfig()

	bicycle5kg := DispatchCandidate{
		DriverID:    uuid.New(),
		Status:      "online",
		IsVerified:  true,
		FleetType:   FleetTypeKaziSystem,
		VehicleType: "bicycle",
		MaxWeightKg: 5.0,
		MaxCapacity: 2,
		DistanceKm:  0.3,
	}
	moto10kgFull := DispatchCandidate{
		DriverID:     uuid.New(),
		Status:       "online",
		IsVerified:   true,
		FleetType:    FleetTypeKaziSystem,
		VehicleType:  "motorcycle",
		MaxWeightKg:  10.0,
		ActiveOrders: 3,
		MaxCapacity:  3, // Full slots, no ETA -> must be rejected
		DistanceKm:   0.2,
	}
	moto10kgOpen := DispatchCandidate{
		DriverID:     uuid.New(),
		Status:       "online",
		IsVerified:   true,
		FleetType:    FleetTypeKaziSystem,
		VehicleType:  "motorcycle",
		MaxWeightKg:  10.0,
		ActiveOrders: 1,
		MaxCapacity:  3,
		DistanceKm:   1.5,
	}
	car35kg := DispatchCandidate{
		DriverID:    uuid.New(),
		Status:      "online",
		IsVerified:  true,
		FleetType:   FleetTypeKaziSystem,
		VehicleType: "car",
		MaxWeightKg: 35.0,
		MaxCapacity: 2,
		DistanceKm:  2.0,
	}

	// 7kg order: rejects 5kg bicycle and full-slot motorcycle; keeps open motorcycle and car
	order7kg := DispatchOrderContext{
		OrderID:       uuid.New(),
		TripMeters:    1200,
		CargoWeightKg: 7.0,
	}
	ranked7 := SelectSmartDispatchCandidates([]DispatchCandidate{bicycle5kg, moto10kgFull, moto10kgOpen, car35kg}, order7kg, cfg, now)
	if len(ranked7) != 2 {
		t.Fatalf("expected 2 eligible riders for 7kg order, got %d", len(ranked7))
	}
	for _, r := range ranked7 {
		if r.Candidate.DriverID == bicycle5kg.DriverID {
			t.Fatalf("5kg bicycle must be rejected for 7kg cargo")
		}
		if r.Candidate.DriverID == moto10kgFull.DriverID {
			t.Fatalf("full-capacity motorcycle without ETA must be rejected")
		}
	}

	// 15kg order: requires car/van (rejects bicycle & 10kg motorcycles)
	order15kg := DispatchOrderContext{
		OrderID:       uuid.New(),
		TripMeters:    1200,
		CargoWeightKg: 15.0,
	}
	ranked15 := SelectSmartDispatchCandidates([]DispatchCandidate{bicycle5kg, moto10kgOpen, car35kg}, order15kg, cfg, now)
	if len(ranked15) != 1 || ranked15[0].Candidate.DriverID != car35kg.DriverID {
		t.Fatalf("expected only 35kg car for 15kg order, got %d candidates", len(ranked15))
	}
}

func TestSmartDispatch_CrossZoneReturnPriority(t *testing.T) {
	now := time.Now().UTC()
	cfg := DefaultSmartDispatchConfig()

	zoneGulshan := uuid.New()
	zoneDhanmondi := uuid.New()

	orderCtx := DispatchOrderContext{
		OrderID:       uuid.New(),
		TripMeters:    1500,
		CargoWeightKg: 2.0,
		PickupZoneID:  &zoneDhanmondi,
		DropoffZoneID: &zoneGulshan,
	}

	// Closer local rider (not returning home)
	closerLocal := DispatchCandidate{
		DriverID:      uuid.New(),
		Status:        "online",
		IsVerified:    true,
		FleetType:     FleetTypeKaziSystem,
		VehicleType:   "motorcycle",
		MaxWeightKg:   10,
		MaxCapacity:   3,
		DistanceKm:    0.5,
		RatingAvg:     4.8,
		HomeZoneID:    &zoneDhanmondi,
		CurrentZoneID: &zoneDhanmondi,
	}

	// Farther cross-zone rider whose home is Gulshan, currently finishing in Dhanmondi
	returningRider := DispatchCandidate{
		DriverID:             uuid.New(),
		Status:               "online",
		IsVerified:           true,
		FleetType:            FleetTypeKaziSystem,
		VehicleType:          "motorcycle",
		MaxWeightKg:          10,
		MaxCapacity:          3,
		DistanceKm:           2.5,
		RatingAvg:            4.8,
		HomeZoneID:           &zoneGulshan,
		CurrentDropoffZoneID: &zoneDhanmondi,
	}

	ranked := SelectSmartDispatchCandidates([]DispatchCandidate{closerLocal, returningRider}, orderCtx, cfg, now)
	if len(ranked) != 2 {
		t.Fatalf("expected 2 eligible riders, got %d", len(ranked))
	}
	if ranked[0].Candidate.DriverID != returningRider.DriverID || !ranked[0].IsReturningHome || ranked[0].ReturnBonus != cfg.ReturnTripBonusScore {
		t.Fatalf("expected returning rider %s to outrank closer rider, got top=%s (isReturning=%v, bonus=%.1f, score=%.2f vs %.2f)",
			returningRider.DriverID, ranked[0].Candidate.DriverID, ranked[0].IsReturningHome, ranked[0].ReturnBonus, ranked[0].Score, ranked[1].Score)
	}
}

func TestSmartDispatch_PreAssignmentWindow(t *testing.T) {
	now := time.Now().UTC()
	cfg := DefaultSmartDispatchConfig()
	cfg.PreAssignWindowMinutes = 7

	orderCtx := DispatchOrderContext{
		OrderID:       uuid.New(),
		TripMeters:    1200,
		CargoWeightKg: 2.0,
	}

	eta6Min := now.Add(6 * time.Minute)
	eta12Min := now.Add(12 * time.Minute)

	busy6Min := DispatchCandidate{
		DriverID:            uuid.New(),
		Status:              "busy",
		IsVerified:          true,
		FleetType:           FleetTypeKaziSystem,
		VehicleType:         "motorcycle",
		MaxWeightKg:         10,
		ActiveOrders:        1,
		MaxCapacity:         1,
		DistanceKm:          1.0,
		ETAFreeAt:           &eta6Min,
		HasPreAssignedOrder: false,
	}
	busy12Min := DispatchCandidate{
		DriverID:            uuid.New(),
		Status:              "busy",
		IsVerified:          true,
		FleetType:           FleetTypeKaziSystem,
		VehicleType:         "motorcycle",
		MaxWeightKg:         10,
		ActiveOrders:        1,
		MaxCapacity:         1,
		DistanceKm:          0.3,
		ETAFreeAt:           &eta12Min,
		HasPreAssignedOrder: false,
	}
	busyAlreadyPreAssigned := DispatchCandidate{
		DriverID:            uuid.New(),
		Status:              "busy",
		IsVerified:          true,
		FleetType:           FleetTypeKaziSystem,
		VehicleType:         "motorcycle",
		MaxWeightKg:         10,
		ActiveOrders:        1,
		MaxCapacity:         1,
		DistanceKm:          0.2,
		ETAFreeAt:           &eta6Min,
		HasPreAssignedOrder: true,
	}

	res6 := ScoreDispatchCandidate(busy6Min, orderCtx, cfg, now)
	if !res6.Eligible || !res6.IsPreAssignment {
		t.Fatalf("expected 6 min ETA busy rider to be eligible for pre-assignment under 7 min window, got eligible=%v preAssign=%v reason=%s",
			res6.Eligible, res6.IsPreAssignment, res6.RejectReason)
	}

	res12 := ScoreDispatchCandidate(busy12Min, orderCtx, cfg, now)
	if res12.Eligible {
		t.Fatalf("expected 12 min ETA busy rider to be rejected under 7 min window")
	}

	resAlready := ScoreDispatchCandidate(busyAlreadyPreAssigned, orderCtx, cfg, now)
	if resAlready.Eligible {
		t.Fatalf("expected busy rider who already has a pre-assigned order to be rejected")
	}
}

func TestComputeLiveStatus(t *testing.T) {
	if got := ComputeLiveStatus("online", 0); got != LiveStatusFree {
		t.Fatalf("online with 0 active: want %s, got %s", LiveStatusFree, got)
	}
	if got := ComputeLiveStatus("online", 2); got != LiveStatusEngaged {
		t.Fatalf("online with 2 active: want %s, got %s", LiveStatusEngaged, got)
	}
	if got := ComputeLiveStatus("busy", 0); got != LiveStatusEngaged {
		t.Fatalf("busy: want %s, got %s", LiveStatusEngaged, got)
	}
	if got := ComputeLiveStatus("offline", 0); got != LiveStatusOffline {
		t.Fatalf("offline: want %s, got %s", LiveStatusOffline, got)
	}
	if got := ComputeLiveStatus("suspended", 1); got != LiveStatusOffline {
		t.Fatalf("suspended: want %s, got %s", LiveStatusOffline, got)
	}
}
