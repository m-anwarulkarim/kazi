package logistics

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	FleetTypeMerchantOwn = "merchant_own"
	FleetTypeKaziSystem  = "kazi_system"
	FleetTypeThirdParty  = "third_party"

	CascadeTierMerchantOwn   = "merchant_own"
	CascadeTierKaziSystem    = "kazi_system"
	CascadeTierThirdParty    = "third_party"
	CascadeTierAdminFallback = "admin_fallback"

	LiveStatusEngaged = "engaged"
	LiveStatusFree    = "free"
	LiveStatusOffline = "offline"
)

// ComputeLiveStatus derives the 3-color map status for a rider:
//   - "offline" if the driver is offline, inactive, or suspended
//   - "engaged" if the driver has any active assignment or status == "busy"
//   - "free"    if the driver is online with 0 active assignments
func ComputeLiveStatus(status string, activeTotal int) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "online":
		if activeTotal > 0 {
			return LiveStatusEngaged
		}
		return LiveStatusFree
	case "busy":
		return LiveStatusEngaged
	default:
		return LiveStatusOffline
	}
}

// DefaultMaxWeightKgForVehicle returns the default cargo capacity (kg) for a vehicle type.
func DefaultMaxWeightKgForVehicle(vehicleType string) float64 {
	switch strings.ToLower(strings.TrimSpace(vehicleType)) {
	case "bicycle", "cycle":
		return 5.0
	case "ev_bike":
		return 8.0
	case "motorcycle", "bike", "motorbike":
		return 10.0
	case "car", "ev_car", "premium":
		return 35.0
	case "van":
		return 150.0
	case "truck":
		return 500.0
	default:
		return 10.0
	}
}

// SmartDispatchConfig holds all configurable thresholds for the 4-tier Smart Dispatch Cascade Engine.
type SmartDispatchConfig struct {
	CascadeEnabled            bool    `json:"cascade_enabled"`
	Auto3PLFallbackEnabled    bool    `json:"auto_3pl_fallback_enabled"`
	ShortHopMaxMeters         float64 `json:"short_hop_max_meters"`
	LongHopMinMeters          float64 `json:"long_hop_min_meters"`
	ReturnTripPriorityEnabled bool    `json:"return_trip_priority_enabled"`
	ReturnTripBonusScore      float64 `json:"return_trip_bonus_score"`
	PreAssignWindowMinutes    int     `json:"pre_assign_window_minutes"`
}

// DefaultSmartDispatchConfig returns the safe production defaults matching migration 000165.
func DefaultSmartDispatchConfig() SmartDispatchConfig {
	return SmartDispatchConfig{
		CascadeEnabled:            true,
		Auto3PLFallbackEnabled:    true,
		ShortHopMaxMeters:         200,
		LongHopMinMeters:          3000,
		ReturnTripPriorityEnabled: true,
		ReturnTripBonusScore:      35,
		PreAssignWindowMinutes:    7,
	}
}

// Normalize clamps configurable thresholds into safe operating ranges.
func (c SmartDispatchConfig) Normalize() SmartDispatchConfig {
	if c.ShortHopMaxMeters <= 0 {
		c.ShortHopMaxMeters = 200
	}
	if c.LongHopMinMeters <= 0 {
		c.LongHopMinMeters = 3000
	}
	if c.LongHopMinMeters <= c.ShortHopMaxMeters {
		c.LongHopMinMeters = c.ShortHopMaxMeters + 500
	}
	if c.ReturnTripBonusScore < 0 {
		c.ReturnTripBonusScore = 0
	}
	if c.PreAssignWindowMinutes < 5 {
		c.PreAssignWindowMinutes = 5
	} else if c.PreAssignWindowMinutes > 10 {
		c.PreAssignWindowMinutes = 10
	}
	return c
}

// DispatchOrderContext describes the order being dispatched.
type DispatchOrderContext struct {
	OrderID       uuid.UUID
	MerchantID    uuid.UUID
	PickupLat     float64
	PickupLng     float64
	DropoffLat    float64
	DropoffLng    float64
	TripMeters    float64 // Optional explicit distance; computed via Haversine if <= 0
	CargoWeightKg float64
	PickupZoneID  *uuid.UUID
	DropoffZoneID *uuid.UUID
	CountryID     *uuid.UUID
}

// EffectiveTripMeters returns the pickup-to-dropoff route distance in meters.
func (o DispatchOrderContext) EffectiveTripMeters() float64 {
	if o.TripMeters > 0 {
		return o.TripMeters
	}
	if (o.PickupLat != 0 || o.PickupLng != 0) && (o.DropoffLat != 0 || o.DropoffLng != 0) {
		return haversineDistance(o.PickupLat, o.PickupLng, o.DropoffLat, o.DropoffLng) * 1000.0
	}
	return 0
}

// DispatchCandidate is a single rider evaluated by the Smart Dispatch Engine.
type DispatchCandidate struct {
	DriverID             uuid.UUID  `json:"driver_id"`
	UserID               uuid.UUID  `json:"user_id,omitempty"`
	Status               string     `json:"status"` // online, busy, offline, suspended
	IsVerified           bool       `json:"is_verified"`
	FleetType            string     `json:"fleet_type"` // merchant_own, kazi_system, third_party
	MerchantID           *uuid.UUID `json:"merchant_id,omitempty"`
	VehicleType          string     `json:"vehicle_type"`
	MaxWeightKg          float64    `json:"max_weight_kg"`
	ActiveOrders         int        `json:"active_orders"`
	MaxCapacity          int        `json:"max_capacity"`
	DistanceKm           float64    `json:"distance_km"` // distance from rider to pickup
	RatingAvg            float64    `json:"rating_avg"`
	TotalDeliveries      int        `json:"total_deliveries"`
	AcceptanceRate       float64    `json:"acceptance_rate"`
	HomeZoneID           *uuid.UUID `json:"home_zone_id,omitempty"`
	CurrentZoneID        *uuid.UUID `json:"current_zone_id,omitempty"`
	CurrentDropoffZoneID *uuid.UUID `json:"current_dropoff_zone_id,omitempty"`
	ETAFreeAt            *time.Time `json:"eta_free_at,omitempty"`
	HasPreAssignedOrder  bool       `json:"has_pre_assigned_order"`
}

// ScoredSmartCandidate is the evaluation output for a single DispatchCandidate.
type ScoredSmartCandidate struct {
	Candidate       DispatchCandidate `json:"candidate"`
	Tier            string            `json:"tier"`
	Score           float64           `json:"score"`
	VehicleBonus    float64           `json:"vehicle_bonus"`
	ReturnBonus     float64           `json:"return_bonus"`
	IsReturningHome bool              `json:"is_returning_home"`
	IsPreAssignment bool              `json:"is_pre_assignment"`
	Eligible        bool              `json:"eligible"`
	RejectReason    string            `json:"reject_reason,omitempty"`
}

// DispatchDecision is the outcome of running the 4-Tier Cascade over a candidate pool.
type DispatchDecision struct {
	Tier            string                 `json:"tier"` // merchant_own | kazi_system | third_party | admin_fallback
	Selected        *ScoredSmartCandidate  `json:"selected,omitempty"`
	Candidates      []ScoredSmartCandidate `json:"candidates"`
	FallbackToAdmin bool                   `json:"fallback_to_admin"`
	FallbackReason  string                 `json:"fallback_reason,omitempty"`
	TripMeters      float64                `json:"trip_meters"`
}

func normalizeVehicleClass(vehicleType string) string {
	switch strings.ToLower(strings.TrimSpace(vehicleType)) {
	case "bicycle", "cycle":
		return "bicycle"
	case "ev_bike":
		return "ev_bike"
	case "motorcycle", "bike", "motorbike":
		return "motorcycle"
	case "car", "ev_car", "premium", "van", "truck":
		return "car"
	default:
		return "motorcycle"
	}
}

func vehicleDistanceBonus(vehicleType string, tripMeters float64, cfg SmartDispatchConfig) float64 {
	vClass := normalizeVehicleClass(vehicleType)
	// Short hop (e.g. <= 200m): bicycle (+30) > ev_bike (+22) > motorcycle (+12) > car/ev_car (+2)
	if tripMeters > 0 && tripMeters <= cfg.ShortHopMaxMeters {
		switch vClass {
		case "bicycle":
			return 30
		case "ev_bike":
			return 22
		case "motorcycle":
			return 12
		case "car":
			return 2
		}
	}
	// Long hop (e.g. >= 3000m): car/ev_car (+30) > motorcycle (+22) > ev_bike (+10) > bicycle (-15)
	if tripMeters >= cfg.LongHopMinMeters {
		switch vClass {
		case "car":
			return 30
		case "motorcycle":
			return 22
		case "ev_bike":
			return 10
		case "bicycle":
			return -15
		}
	}
	// Medium hop: motorcycle (+25) > ev_bike (+22) > bicycle (+12) > car/ev_car (+10)
	switch vClass {
	case "motorcycle":
		return 25
	case "ev_bike":
		return 22
	case "bicycle":
		return 12
	case "car":
		return 10
	default:
		return 10
	}
}

// ScoreDispatchCandidate deterministically evaluates and scores a single rider for an order.
func ScoreDispatchCandidate(candidate DispatchCandidate, orderCtx DispatchOrderContext, cfg SmartDispatchConfig, now time.Time) ScoredSmartCandidate {
	cfg = cfg.Normalize()
	if now.IsZero() {
		now = time.Now().UTC()
	}

	fleet := strings.ToLower(strings.TrimSpace(candidate.FleetType))
	if fleet == "" {
		fleet = FleetTypeKaziSystem
	}

	out := ScoredSmartCandidate{
		Candidate: candidate,
		Tier:      fleet,
	}

	if !candidate.IsVerified {
		out.RejectReason = "not_verified"
		return out
	}

	status := strings.ToLower(strings.TrimSpace(candidate.Status))
	if status != "online" && status != "busy" {
		out.RejectReason = "driver_offline"
		return out
	}

	// Rule 3: Cargo weight hard-filter
	maxWeight := candidate.MaxWeightKg
	if maxWeight <= 0 {
		maxWeight = DefaultMaxWeightKgForVehicle(candidate.VehicleType)
	}
	if orderCtx.CargoWeightKg > 0 && maxWeight < orderCtx.CargoWeightKg {
		out.RejectReason = "exceeds_max_weight"
		return out
	}

	// Rule 3 & Rule 4: Multi-order slot capacity & Pre-Assignment Window (5-10 min)
	maxCap := candidate.MaxCapacity
	if maxCap <= 0 {
		maxCap = 1
	}

	needsPreAssign := status == "busy" || candidate.ActiveOrders >= maxCap
	if needsPreAssign {
		if candidate.HasPreAssignedOrder {
			out.RejectReason = "already_has_pre_assigned_order"
			return out
		}
		if candidate.ETAFreeAt == nil {
			out.RejectReason = "at_capacity_no_eta"
			return out
		}
		window := time.Duration(cfg.PreAssignWindowMinutes) * time.Minute
		timeUntilFree := candidate.ETAFreeAt.Sub(now)
		if timeUntilFree > window || !candidate.ETAFreeAt.After(now.Add(-2*time.Minute)) {
			out.RejectReason = "outside_pre_assign_window"
			return out
		}
		out.IsPreAssignment = true
	}

	// Base proximity, quality, reliability, experience, and load score
	distKm := candidate.DistanceKm
	if distKm < 0 {
		distKm = 0
	}
	distScore := (1.0 - math.Min(distKm, 10.0)/10.0) * 35.0

	rating := candidate.RatingAvg
	if rating <= 0 {
		rating = 4.0
	}
	if rating > 5.0 {
		rating = 5.0
	}
	ratingScore := rating * 5.0

	accRate := candidate.AcceptanceRate
	if accRate <= 0 {
		accRate = 0.8
	}
	if accRate > 1.0 {
		accRate = 1.0
	}
	accScore := accRate * 15.0

	expScore := math.Min(float64(candidate.TotalDeliveries)/500.0, 1.0) * 10.0

	loadRatio := math.Min(float64(candidate.ActiveOrders)/float64(maxCap), 1.0)
	loadScore := (1.0 - loadRatio) * 10.0

	// Rule 2: Distance x Vehicle preference scoring
	tripMeters := orderCtx.EffectiveTripMeters()
	vBonus := vehicleDistanceBonus(candidate.VehicleType, tripMeters, cfg)
	out.VehicleBonus = vBonus

	// Rule 4: Cross-Zone Return Priority
	var returnBonus float64
	if cfg.ReturnTripPriorityEnabled && candidate.HomeZoneID != nil && orderCtx.DropoffZoneID != nil && *candidate.HomeZoneID == *orderCtx.DropoffZoneID {
		currentZone := candidate.CurrentDropoffZoneID
		if currentZone == nil {
			currentZone = candidate.CurrentZoneID
		}
		if currentZone == nil {
			currentZone = orderCtx.PickupZoneID
		}
		if currentZone != nil && *currentZone != *candidate.HomeZoneID {
			out.IsReturningHome = true
			returnBonus = cfg.ReturnTripBonusScore
		}
	}
	out.ReturnBonus = returnBonus

	preAssignPenalty := 0.0
	if out.IsPreAssignment {
		preAssignPenalty = 3.0
	}

	totalScore := distScore + ratingScore + accScore + expScore + loadScore + vBonus + returnBonus - preAssignPenalty
	out.Score = math.Round(totalScore*100) / 100
	out.Eligible = true
	return out
}

// SelectSmartDispatchCandidates scores, filters, and deterministically ranks eligible candidates.
func SelectSmartDispatchCandidates(candidates []DispatchCandidate, orderCtx DispatchOrderContext, cfg SmartDispatchConfig, now time.Time) []ScoredSmartCandidate {
	var eligible []ScoredSmartCandidate
	for _, c := range candidates {
		scored := ScoreDispatchCandidate(c, orderCtx, cfg, now)
		if scored.Eligible {
			eligible = append(eligible, scored)
		}
	}
	sort.SliceStable(eligible, func(i, j int) bool {
		if eligible[i].Score != eligible[j].Score {
			return eligible[i].Score > eligible[j].Score
		}
		if eligible[i].Candidate.DistanceKm != eligible[j].Candidate.DistanceKm {
			return eligible[i].Candidate.DistanceKm < eligible[j].Candidate.DistanceKm
		}
		if eligible[i].Candidate.ActiveOrders != eligible[j].Candidate.ActiveOrders {
			return eligible[i].Candidate.ActiveOrders < eligible[j].Candidate.ActiveOrders
		}
		return eligible[i].Candidate.DriverID.String() < eligible[j].Candidate.DriverID.String()
	})
	return eligible
}

// EvaluateCascade runs Rule 1 (4-Tier Cascade) over candidates and returns a deterministic DispatchDecision.
// Tiers:
//  1. merchant_own (fleet_type == 'merchant_own' && merchant_id == order.MerchantID)
//  2. kazi_system  (fleet_type == 'kazi_system')
//  3. third_party  (fleet_type == 'third_party' when Auto3PLFallbackEnabled == true)
//  4. admin_fallback (graceful fallback — never fails dispatch)
func EvaluateCascade(candidates []DispatchCandidate, orderCtx DispatchOrderContext, cfg SmartDispatchConfig, now time.Time) DispatchDecision {
	cfg = cfg.Normalize()
	if now.IsZero() {
		now = time.Now().UTC()
	}
	tripMeters := orderCtx.EffectiveTripMeters()

	if !cfg.CascadeEnabled {
		var pool []DispatchCandidate
		for _, c := range candidates {
			ft := strings.ToLower(strings.TrimSpace(c.FleetType))
			if ft == FleetTypeThirdParty && !cfg.Auto3PLFallbackEnabled {
				continue
			}
			if ft == FleetTypeMerchantOwn && (c.MerchantID == nil || orderCtx.MerchantID == uuid.Nil || *c.MerchantID != orderCtx.MerchantID) {
				continue
			}
			pool = append(pool, c)
		}
		ranked := SelectSmartDispatchCandidates(pool, orderCtx, cfg, now)
		if len(ranked) > 0 {
			best := ranked[0]
			return DispatchDecision{
				Tier:       best.Tier,
				Selected:   &best,
				Candidates: ranked,
				TripMeters: tripMeters,
			}
		}
		return DispatchDecision{
			Tier:            CascadeTierAdminFallback,
			Candidates:      nil,
			FallbackToAdmin: true,
			FallbackReason:  "No eligible riders available; escalated to Dispatch Center",
			TripMeters:      tripMeters,
		}
	}

	var tier1, tier2, tier3 []DispatchCandidate
	for _, c := range candidates {
		ft := strings.ToLower(strings.TrimSpace(c.FleetType))
		switch ft {
		case FleetTypeMerchantOwn:
			if c.MerchantID != nil && orderCtx.MerchantID != uuid.Nil && *c.MerchantID == orderCtx.MerchantID {
				tier1 = append(tier1, c)
			}
		case FleetTypeThirdParty:
			tier3 = append(tier3, c)
		default:
			// Empty or kazi_system goes to Tier 2
			tier2 = append(tier2, c)
		}
	}

	// Tier 1: Merchant Own Fleet
	if ranked := SelectSmartDispatchCandidates(tier1, orderCtx, cfg, now); len(ranked) > 0 {
		for i := range ranked {
			ranked[i].Tier = CascadeTierMerchantOwn
		}
		best := ranked[0]
		return DispatchDecision{
			Tier:       CascadeTierMerchantOwn,
			Selected:   &best,
			Candidates: ranked,
			TripMeters: tripMeters,
		}
	}

	// Tier 2: KAZI System Fleet
	if ranked := SelectSmartDispatchCandidates(tier2, orderCtx, cfg, now); len(ranked) > 0 {
		for i := range ranked {
			ranked[i].Tier = CascadeTierKaziSystem
		}
		best := ranked[0]
		return DispatchDecision{
			Tier:       CascadeTierKaziSystem,
			Selected:   &best,
			Candidates: ranked,
			TripMeters: tripMeters,
		}
	}

	// Tier 3: Third-Party (3PL) Fleet (only if enabled; falls through cleanly to Tier 4 if none)
	if cfg.Auto3PLFallbackEnabled {
		if ranked := SelectSmartDispatchCandidates(tier3, orderCtx, cfg, now); len(ranked) > 0 {
			for i := range ranked {
				ranked[i].Tier = CascadeTierThirdParty
			}
			best := ranked[0]
			return DispatchDecision{
				Tier:       CascadeTierThirdParty,
				Selected:   &best,
				Candidates: ranked,
				TripMeters: tripMeters,
			}
		}
	}

	// Tier 4: Admin Manual Fallback
	return DispatchDecision{
		Tier:            CascadeTierAdminFallback,
		Candidates:      nil,
		FallbackToAdmin: true,
		FallbackReason:  "No eligible merchant, KAZI, or 3PL riders available; escalated to Dispatch Center",
		TripMeters:      tripMeters,
	}
}

// ── DB Helpers ──────────────────────────────────────────────────────────────

func parseSettingBool(raw string, fallback bool) bool {
	s := strings.TrimSpace(strings.Trim(raw, `"`))
	switch strings.ToLower(s) {
	case "true", "1", "yes", "on":
		return true
	case "false", "0", "no", "off":
		return false
	default:
		return fallback
	}
}

func parseSettingInt(raw string, fallback int) int {
	s := strings.TrimSpace(strings.Trim(raw, `"`))
	if v, err := strconv.Atoi(s); err == nil {
		return v
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return int(math.Round(f))
	}
	return fallback
}

func parseSettingFloat(raw string, fallback float64) float64 {
	s := strings.TrimSpace(strings.Trim(raw, `"`))
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}
	return fallback
}

// LoadSmartDispatchConfig reads all dispatch.* settings from system_settings, falling back to safe defaults.
func LoadSmartDispatchConfig(ctx context.Context, db *gorm.DB) SmartDispatchConfig {
	cfg := DefaultSmartDispatchConfig()
	if db == nil {
		return cfg
	}
	var rows []struct {
		Key   string `gorm:"column:key"`
		Value string `gorm:"column:value"`
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT key, value
		FROM system_settings
		WHERE setting_group = 'dispatch' OR key LIKE 'dispatch.%'
	`).Scan(&rows).Error; err != nil {
		return cfg
	}
	for _, r := range rows {
		shortKey := strings.TrimPrefix(strings.TrimSpace(r.Key), "dispatch.")
		switch shortKey {
		case "cascade_enabled":
			cfg.CascadeEnabled = parseSettingBool(r.Value, cfg.CascadeEnabled)
		case "auto_3pl_fallback_enabled":
			cfg.Auto3PLFallbackEnabled = parseSettingBool(r.Value, cfg.Auto3PLFallbackEnabled)
		case "short_hop_max_meters":
			cfg.ShortHopMaxMeters = parseSettingFloat(r.Value, cfg.ShortHopMaxMeters)
		case "long_hop_min_meters":
			cfg.LongHopMinMeters = parseSettingFloat(r.Value, cfg.LongHopMinMeters)
		case "return_trip_priority_enabled":
			cfg.ReturnTripPriorityEnabled = parseSettingBool(r.Value, cfg.ReturnTripPriorityEnabled)
		case "return_trip_bonus_score":
			cfg.ReturnTripBonusScore = parseSettingFloat(r.Value, cfg.ReturnTripBonusScore)
		case "pre_assign_window_minutes":
			cfg.PreAssignWindowMinutes = parseSettingInt(r.Value, cfg.PreAssignWindowMinutes)
		}
	}
	return cfg.Normalize()
}

// SyncDriverActiveOrders recomputes drivers.current_active_orders from active orders, rides,
// and parcels, and clears current_dropoff_zone_id / eta_free_at whenever active orders drop to 0.
func SyncDriverActiveOrders(ctx context.Context, db *gorm.DB, driverID uuid.UUID) (int, error) {
	if db == nil || driverID == uuid.Nil {
		return 0, nil
	}
	var count int
	if err := db.WithContext(ctx).Raw(`
		SELECT (
			(SELECT COUNT(*) FROM orders WHERE driver_id = ? AND status NOT IN ('delivered','cancelled','refunded')) +
			(SELECT COUNT(*) FROM ride_trips WHERE driver_id = ? AND status NOT IN ('completed','cancelled')) +
			(SELECT COUNT(*) FROM parcel_orders WHERE driver_id = ? AND status NOT IN ('delivered','cancelled'))
		)::int
	`, driverID, driverID, driverID).Scan(&count).Error; err != nil {
		return 0, err
	}

	updates := map[string]interface{}{
		"current_active_orders": count,
		"updated_at":            time.Now().UTC(),
	}
	if count == 0 {
		updates["current_dropoff_zone_id"] = nil
		updates["eta_free_at"] = nil
	}
	if err := db.WithContext(ctx).Table("drivers").Where("id = ?", driverID).Updates(updates).Error; err != nil {
		return count, err
	}
	return count, nil
}

// UpdateDriverActiveDropoffMeta records the rider's current dropoff zone and estimated free time
// so cross-zone return scoring and pre-assignment windows have fresh metadata.
func UpdateDriverActiveDropoffMeta(ctx context.Context, db *gorm.DB, driverID uuid.UUID, dropoffZoneID *uuid.UUID, etaMinutes int) error {
	if db == nil || driverID == uuid.Nil {
		return nil
	}
	now := time.Now().UTC()
	updates := map[string]interface{}{
		"updated_at": now,
	}
	if dropoffZoneID != nil && *dropoffZoneID != uuid.Nil {
		updates["current_dropoff_zone_id"] = *dropoffZoneID
	}
	if etaMinutes > 0 {
		etaFree := now.Add(time.Duration(etaMinutes) * time.Minute)
		updates["eta_free_at"] = etaFree
	}
	if len(updates) == 1 {
		return nil
	}
	return db.WithContext(ctx).Table("drivers").Where("id = ?", driverID).Updates(updates).Error
}

// PromotePreAssignedOrder atomically promotes the earliest pre-assigned order for driverID
// into an active assignment when the rider completes their current delivery.
// Guards against races using: WHERE id = ? AND pre_assigned_driver_id = ? AND driver_id IS NULL.
func PromotePreAssignedOrder(ctx context.Context, db *gorm.DB, driverID uuid.UUID) (*uuid.UUID, error) {
	if db == nil || driverID == uuid.Nil {
		return nil, nil
	}
	var promotedOrderID *uuid.UUID
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row struct {
			ID                    uuid.UUID  `gorm:"column:id"`
			DropoffZoneID         *uuid.UUID `gorm:"column:dropoff_zone_id"`
			EstimatedDeliveryTime *int       `gorm:"column:estimated_delivery_time"`
		}
		if err := tx.Raw(`
			SELECT id, dropoff_zone_id, estimated_delivery_time
			FROM orders
			WHERE pre_assigned_driver_id = ?
			  AND driver_id IS NULL
			  AND status NOT IN ('delivered','cancelled','refunded')
			ORDER BY pre_assigned_at ASC NULLS LAST, created_at ASC
			LIMIT 1
			FOR UPDATE SKIP LOCKED
		`, driverID).Scan(&row).Error; err != nil {
			return err
		}
		if row.ID == uuid.Nil {
			return nil
		}

		now := time.Now().UTC()
		res := tx.Exec(`
			UPDATE orders
			SET driver_id = ?, pre_assigned_driver_id = NULL, pre_assigned_at = NULL, updated_at = ?
			WHERE id = ? AND pre_assigned_driver_id = ? AND driver_id IS NULL
		`, driverID, now, row.ID, driverID)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}

		etaMins := 20
		if row.EstimatedDeliveryTime != nil && *row.EstimatedDeliveryTime > 0 {
			etaMins = *row.EstimatedDeliveryTime
		}
		driverUpdates := map[string]interface{}{
			"status":     "busy",
			"eta_free_at": now.Add(time.Duration(etaMins) * time.Minute),
			"updated_at": now,
		}
		if row.DropoffZoneID != nil && *row.DropoffZoneID != uuid.Nil {
			driverUpdates["current_dropoff_zone_id"] = *row.DropoffZoneID
		}
		if err := tx.Table("drivers").Where("id = ?", driverID).Updates(driverUpdates).Error; err != nil {
			return err
		}

		if _, err := SyncDriverActiveOrders(ctx, tx, driverID); err != nil {
			return err
		}

		idCopy := row.ID
		promotedOrderID = &idCopy
		return nil
	})
	return promotedOrderID, err
}

// ClearDriverPreAssignments clears any queued pre-assignment held by driverID (e.g. when going offline or cancelling).
func ClearDriverPreAssignments(ctx context.Context, db *gorm.DB, driverID uuid.UUID) (int64, error) {
	if db == nil || driverID == uuid.Nil {
		return 0, nil
	}
	res := db.WithContext(ctx).Exec(`
		UPDATE orders
		SET pre_assigned_driver_id = NULL, pre_assigned_at = NULL, updated_at = now()
		WHERE pre_assigned_driver_id = ?
	`, driverID)
	return res.RowsAffected, res.Error
}

// TriggerAdminFallback marks an order as Tier 4 (admin_fallback) and inserts an open anomaly_alerts
// record for manual Dispatch Center intervention.
func TriggerAdminFallback(ctx context.Context, db *gorm.DB, orderID uuid.UUID, reason string) error {
	if db == nil || orderID == uuid.Nil {
		return nil
	}
	if strings.TrimSpace(reason) == "" {
		reason = "No eligible merchant, KAZI, or 3PL riders available; manual Dispatch Center assignment required."
	}

	_ = db.WithContext(ctx).Exec(`
		UPDATE orders
		SET dispatch_cascade_tier = ?, updated_at = now()
		WHERE id = ?
	`, CascadeTierAdminFallback, orderID).Error

	var orderNumber string
	_ = db.WithContext(ctx).Raw(`SELECT COALESCE(order_number, '') FROM orders WHERE id = ?`, orderID).Scan(&orderNumber).Error
	if orderNumber == "" {
		orderNumber = orderID.String()[:8]
	}

	metaBytes, _ := json.Marshal(map[string]interface{}{
		"order_id":     orderID.String(),
		"order_number": orderNumber,
		"cascade_tier": CascadeTierAdminFallback,
		"reason":       reason,
	})

	return db.WithContext(ctx).Exec(`
		INSERT INTO anomaly_alerts (id, alert_type, severity, title, description, status, metadata, created_at)
		VALUES (gen_random_uuid(), 'dispatch_admin_fallback', 'high', ?, ?, 'open', ?::jsonb, now())
	`,
		fmt.Sprintf("Dispatch Fallback Required: Order %s", orderNumber),
		reason,
		string(metaBytes),
	).Error
}
