package logistics

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"math"
	"time"
)

// ── Heatmap (100% Real PostgreSQL Zones + Orders + Drivers + Surge) ──

func enrichHeatmapPoint(p *HeatmapPoint) {
	if p.ZoneName == "" {
		p.ZoneName = fmt.Sprintf("Zone (%.3f, %.3f)", p.Latitude, p.Longitude)
	}
	if p.SurgeMultiplier <= 0 {
		p.SurgeMultiplier = 1.0
	}
	p.SurgeMultiplier = math.Round(p.SurgeMultiplier*100) / 100
	p.DemandScore = math.Round(p.DemandScore*10) / 10
	p.IsSurgeActive = p.SurgeMultiplier > 1.0

	if p.SurgeMultiplier >= 1.35 || p.DemandScore >= 65 || p.ActiveOrders >= 5 {
		p.DemandLevel = "high"
		p.EstimatedWaitMin = 2
		if p.IsSurgeActive {
			p.RecommendedAction = fmt.Sprintf("Head here now — %.2fx live surge active!", p.SurgeMultiplier)
			p.RecommendedActionBn = p.RecommendedAction
		} else {
			p.RecommendedAction = fmt.Sprintf("High demand — %d live orders waiting", p.ActiveOrders)
			p.RecommendedActionBn = p.RecommendedAction
		}
	} else if p.SurgeMultiplier >= 1.1 || p.DemandScore >= 25 || p.ActiveOrders >= 2 {
		p.DemandLevel = "medium"
		p.EstimatedWaitMin = 5
		p.RecommendedAction = "Steady demand — fast order assignment likely"
		p.RecommendedActionBn = p.RecommendedAction
	} else {
		p.DemandLevel = "low"
		if p.ActiveOrders > 0 {
			p.EstimatedWaitMin = 8
			p.RecommendedAction = "Normal activity — moderate order flow"
			p.RecommendedActionBn = p.RecommendedAction
		} else {
			p.EstimatedWaitMin = 12
			p.RecommendedAction = "Quiet zone — check nearby high-demand zones"
			p.RecommendedActionBn = p.RecommendedAction
		}
	}
}

func (s *logisticsService) GetDemandHeatmap(ctx context.Context, cityID *uuid.UUID) ([]HeatmapPoint, error) {
	if s.repo == nil {
		return []HeatmapPoint{}, nil
	}
	points, err := s.repo.GetLiveZoneHeatmap(ctx, cityID)
	if err != nil {
		return nil, err
	}
	if points == nil {
		points = []HeatmapPoint{}
	}
	for i := range points {
		enrichHeatmapPoint(&points[i])
	}
	return points, nil
}

func (s *logisticsService) RefreshHeatmap(ctx context.Context) error {
	if s.repo == nil {
		return nil
	}
	return s.repo.GenerateHeatmapSnapshot(ctx)
}

// ── Shift Scheduling & Bookings ─────────────────────────────────────

func (s *logisticsService) GetDriverShiftsOverview(ctx context.Context, driverID uuid.UUID) (*DriverShiftsOverview, error) {
	bstNow := time.Now().UTC().Add(6 * time.Hour)
	today := time.Date(bstNow.Year(), bstNow.Month(), bstNow.Day(), 0, 0, 0, 0, time.UTC)
	tomorrow := today.AddDate(0, 0, 1)

	if err := s.repo.EnsureUpcomingShiftSlots(ctx, []time.Time{today, tomorrow}); err != nil {
		return nil, err
	}
	slots, err := s.repo.ListShiftSlotsForDriver(ctx, driverID, today, tomorrow)
	if err != nil {
		return nil, err
	}
	if slots == nil {
		slots = []ShiftSlotResponse{}
	}
	bookedCount := 0
	for _, sl := range slots {
		if sl.IsBooked {
			bookedCount++
		}
	}
	recentSessions, _ := s.repo.GetRecentDriverShifts(ctx, driverID, 10)
	if recentSessions == nil {
		recentSessions = []models.DriverShift{}
	}
	return &DriverShiftsOverview{
		Slots:          slots,
		BookedCount:    bookedCount,
		RecentSessions: recentSessions,
	}, nil
}

func (s *logisticsService) BookDriverShift(ctx context.Context, driverID, slotID uuid.UUID) (*ShiftSlotResponse, error) {
	return s.repo.BookShiftSlot(ctx, driverID, slotID)
}

func (s *logisticsService) RequestDriverShiftCancellation(ctx context.Context, driverID, slotID uuid.UUID, reason string) error {
	return s.repo.RequestShiftCancellation(ctx, driverID, slotID, reason)
}

func (s *logisticsService) CancelDriverShift(ctx context.Context, driverID, slotID uuid.UUID) error {
	return s.repo.CancelShiftBooking(ctx, driverID, slotID)
}

func (s *logisticsService) AdminListShiftCancellations(ctx context.Context, status string) ([]AdminShiftCancellationItem, error) {
	return s.repo.ListShiftCancellationsForAdmin(ctx, status)
}

func (s *logisticsService) AdminReviewShiftCancellation(ctx context.Context, bookingID, adminUserID uuid.UUID, approve bool, notes string) (*AdminShiftCancellationItem, error) {
	reviewed, err := s.repo.ReviewShiftCancellation(ctx, bookingID, adminUserID, approve, notes)
	if err != nil {
		return nil, err
	}
	if reviewed != nil {
		go func() {
			notifTitle := "Shift Cancellation Approved"
			notifBody := fmt.Sprintf("Your %s shift cancellation has been approved.", reviewed.ShiftTitle)
			if !approve {
				notifTitle = "Shift Cancellation Rejected"
				notifBody = fmt.Sprintf("Your cancellation request for the %s shift could not be approved. Please attend your shift on time.", reviewed.ShiftTitle)
				if notes != "" {
					notifBody += fmt.Sprintf(" Reason: %s", notes)
				}
			}
			_ = s.db.Exec(`
				INSERT INTO notifications (id, user_id, type, title, body, data, channel, is_read, sent_at, created_at)
				SELECT gen_random_uuid(), user_id, 'shift_cancellation_reviewed', ?, ?, '{}', 'in_app', false, now(), now()
				FROM drivers WHERE id = ?`,
				notifTitle, notifBody, reviewed.DriverID,
			)
		}()
	}
	return reviewed, nil
}

func (s *logisticsService) AdminGetShiftsOverview(ctx context.Context) (*AdminShiftsOverviewResponse, error) {
	return s.repo.GetAdminShiftsOverview(ctx)
}

// ── Smart Dispatch ──────────────────────────────────────────────────

func (s *logisticsService) SmartDispatch(ctx context.Context, orderID uuid.UUID, lat, lng float64) error {
	candidates, err := s.repo.FindSmartDispatchCandidates(ctx, lat, lng, 5.0, 5)
	if err != nil || len(candidates) == 0 {
		return s.AutoAssignDriver(ctx, orderID, lat, lng)
	}

	best := candidates[0]
	return s.AcceptDeliveryJob(ctx, best.DriverID, orderID)
}

func (s *logisticsService) GetDispatchCandidates(ctx context.Context, lat, lng float64) ([]SmartDispatchCandidate, error) {
	return s.repo.FindSmartDispatchCandidates(ctx, lat, lng, 5.0, 10)
}

// ── Dynamic ETA ─────────────────────────────────────────────────────

func (s *logisticsService) CalculateETA(ctx context.Context, fromLat, fromLng, toLat, toLng float64) (*ETAResponse, error) {
	straightKm := haversineDistance(fromLat, fromLng, toLat, toLng)
	// Urban road-network curvature multiplier (urban streets average ~1.28x straight line)
	roadKm := straightKm * 1.28

	bstNow := time.Now().UTC().Add(6 * time.Hour) // BST = UTC+6
	hour := bstNow.Hour()
	trafficFactor := 1.05
	trafficLevel := "low"
	trafficLabel := "Smooth Traffic"
	trafficLabelBn := trafficLabel
	routeHint := "Main roads are clear — take the direct route"
	routeHintBn := routeHint

	switch {
	case hour >= 8 && hour <= 10:
		trafficFactor = 1.6
		trafficLevel = "heavy"
		trafficLabel = "Morning Office Traffic"
		trafficLabelBn = trafficLabel
		routeHint = "Morning rush hour — avoid major intersections and use connector roads"
		routeHintBn = routeHint
	case hour >= 12 && hour <= 14:
		trafficFactor = 1.3
		trafficLevel = "moderate"
		trafficLabel = "Midday Moderate Traffic"
		trafficLabelBn = trafficLabel
		routeHint = "Lunch rush active — depart promptly after kitchen handover"
		routeHintBn = routeHint
	case hour >= 17 && hour <= 20:
		trafficFactor = 1.8
		trafficLevel = "heavy"
		trafficLabel = "Evening Peak Congestion"
		trafficLabelBn = trafficLabel
		routeHint = "Heavy evening traffic — using by-lanes can save 5–8 minutes"
		routeHintBn = routeHint
	case hour >= 21 && hour <= 22:
		trafficFactor = 1.25
		trafficLevel = "moderate"
		trafficLabel = "Evening Moderate Traffic"
		trafficLabelBn = trafficLabel
		routeHint = "Dinner peak — smooth pace possible on main corridors"
		routeHintBn = routeHint
	}

	avgSpeedKmH := 24.0
	estimatedMinutes := int(math.Ceil(roadKm / avgSpeedKmH * 60 * trafficFactor))
	if estimatedMinutes < 4 {
		estimatedMinutes = 4
	}

	// Real active surge multiplier from DB (1.0 when none active), cached briefly
	surgeMultiplier := s.liveSurgeMultiplier()

	arrivalBST := bstNow.Add(time.Duration(estimatedMinutes) * time.Minute)

	return &ETAResponse{
		EstimatedMinutes:   estimatedMinutes,
		DistanceKm:         math.Round(straightKm*100) / 100,
		RoadDistanceKm:     math.Round(roadKm*100) / 100,
		SurgeMultiplier:    surgeMultiplier,
		TrafficFactor:      trafficFactor,
		TrafficLevel:       trafficLevel,
		TrafficLabel:       trafficLabel,
		TrafficLabelBn:     trafficLabelBn,
		ArrivalTime:        arrivalBST.Format("03:04 PM"),
		OptimalRouteHint:   routeHint,
		OptimalRouteHintBn: routeHintBn,
	}, nil
}
