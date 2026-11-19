package logistics

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/notification"
)

// ── Onboarding ──────────────────────────────────────────────────────

func (s *logisticsService) SubmitOnboarding(ctx context.Context, userID uuid.UUID, req *SubmitOnboardingRequest) (*models.DriverOnboardingApplication, error) {
	existing, _ := s.repo.GetOnboardingByUserID(ctx, userID)
	if existing != nil && existing.Status != models.OnboardingRejected {
		return nil, errors.New("you already have a pending or approved application")
	}

	existingDriver, _ := s.repo.FindDriverByUserID(ctx, userID)
	if existingDriver != nil {
		return nil, errors.New("you are already registered as a driver")
	}

	var cityID *uuid.UUID
	if req.CityID != "" {
		cid, err := uuid.Parse(req.CityID)
		if err != nil {
			return nil, errors.New("invalid city_id")
		}
		cityID = &cid
	}

	var licenseExpiry *time.Time
	if strings.TrimSpace(req.LicenseExpiry) != "" {
		parsed, err := time.Parse("2006-01-02", strings.TrimSpace(req.LicenseExpiry))
		if err != nil {
			return nil, errors.New("invalid license_expiry format: use YYYY-MM-DD")
		}
		licenseExpiry = &parsed
	}

	app := &models.DriverOnboardingApplication{
		UserID:        userID,
		FullName:      "",
		Phone:         "",
		CityID:        cityID,
		VehicleType:   &req.VehicleType,
		VehicleNumber: strPtrIfNotEmpty(strings.TrimSpace(req.VehicleNumber)),
		LicenseNumber: strPtrIfNotEmpty(strings.TrimSpace(req.LicenseNumber)),
		LicenseExpiry: licenseExpiry,
		NIDNumber:     strPtrIfNotEmpty(strings.TrimSpace(req.NIDNumber)),
		Status:        models.OnboardingPending,
	}

	var user struct {
		FullName string `gorm:"column:full_name"`
		Phone    string `gorm:"column:phone"`
	}
	s.db.WithContext(ctx).Table("users").Select("full_name, phone").Where("id = ?", userID).Scan(&user)
	app.FullName = user.FullName
	app.Phone = user.Phone

	if err := s.repo.CreateOnboardingApplication(ctx, app); err != nil {
		return nil, err
	}
	return s.repo.GetOnboardingByUserID(ctx, userID)
}

func (s *logisticsService) UploadOnboardingDoc(ctx context.Context, userID uuid.UUID, req *UploadOnboardingDocRequest) (*models.DriverOnboardingApplication, error) {
	app, err := s.repo.GetOnboardingByUserID(ctx, userID)
	if err != nil || app == nil {
		return nil, errors.New("no onboarding application found")
	}
	if app.Status == models.OnboardingApproved {
		return nil, errors.New("application already approved")
	}
	if app.Status == models.OnboardingRejected {
		return nil, errors.New("rejected application cannot accept documents — please submit a new application")
	}

	fileURL := strings.TrimSpace(req.FileURL)
	if fileURL == "" {
		return nil, errors.New("file_url is required")
	}

	updates := map[string]interface{}{"updated_at": time.Now().UTC()}
	switch req.DocType {
	case "nid_front":
		updates["nid_front_url"] = fileURL
		app.NIDFrontURL = &fileURL
	case "nid_back":
		updates["nid_back_url"] = fileURL
		app.NIDBackURL = &fileURL
	case "license":
		updates["license_url"] = fileURL
		app.LicenseURL = &fileURL
	case "vehicle_photo":
		updates["vehicle_photo_url"] = fileURL
		app.VehiclePhotoURL = &fileURL
	case "selfie":
		updates["selfie_url"] = fileURL
		app.SelfieURL = &fileURL
	default:
		return nil, errors.New("unsupported doc_type")
	}

	allUploaded := app.NIDFrontURL != nil && *app.NIDFrontURL != "" &&
		app.NIDBackURL != nil && *app.NIDBackURL != "" &&
		app.LicenseURL != nil && *app.LicenseURL != "" &&
		app.VehiclePhotoURL != nil && *app.VehiclePhotoURL != "" &&
		app.SelfieURL != nil && *app.SelfieURL != ""

	if allUploaded {
		updates["status"] = models.OnboardingUnderReview
	} else if app.Status == models.OnboardingPending {
		updates["status"] = models.OnboardingDocumentsUploaded
	}

	if err := s.repo.UpdateOnboarding(ctx, app.ID, updates); err != nil {
		return nil, err
	}
	return s.repo.GetOnboardingByUserID(ctx, userID)
}

func (s *logisticsService) GetOnboardingStatus(ctx context.Context, userID uuid.UUID) (*models.DriverOnboardingApplication, error) {
	return s.repo.GetOnboardingByUserID(ctx, userID)
}

func (s *logisticsService) ListOnboardingApplications(ctx context.Context, statusFilter string, limit, offset int) ([]models.DriverOnboardingApplication, int64, error) {
	return s.repo.ListOnboardingApplications(ctx, statusFilter, limit, offset)
}

func (s *logisticsService) ListActiveCities(ctx context.Context) ([]models.City, error) {
	return s.repo.ListActiveCities(ctx)
}

func (s *logisticsService) ReviewOnboarding(ctx context.Context, reviewerID uuid.UUID, req *ReviewOnboardingRequest) error {
	appID, err := uuid.Parse(req.ApplicationID)
	if err != nil {
		return errors.New("invalid application ID")
	}

	if req.Action == "approve" {
		return s.repo.ApproveOnboarding(ctx, appID, reviewerID)
	}

	now := time.Now().UTC()
	return s.repo.UpdateOnboarding(ctx, appID, map[string]interface{}{
		"status":           models.OnboardingRejected,
		"rejection_reason": strings.TrimSpace(req.Reason),
		"reviewed_by":      reviewerID,
		"reviewed_at":      now,
		"updated_at":       now,
	})
}

// ── SOS ─────────────────────────────────────────────────────────────

func (s *logisticsService) TriggerSOS(ctx context.Context, driverID uuid.UUID, req *TriggerSOSRequest) (*models.DriverSOSEvent, error) {
	active, _ := s.repo.GetActiveSOSByDriver(ctx, driverID)
	if active != nil {
		return nil, errors.New("you already have an active SOS event")
	}

	var orderID *uuid.UUID
	if req.OrderID != "" {
		oid, err := uuid.Parse(req.OrderID)
		if err == nil {
			orderID = &oid
		}
	}

	sos := &models.DriverSOSEvent{
		DriverID:    driverID,
		OrderID:     orderID,
		Latitude:    req.Latitude,
		Longitude:   req.Longitude,
		Location:    models.NewGeoPoint(req.Latitude, req.Longitude),
		SOSType:     req.SOSType,
		Description: strPtrIfNotEmpty(strings.TrimSpace(req.Description)),
		Status:      models.SOSStatusActive,
	}

	if err := s.repo.CreateSOSEvent(ctx, sos); err != nil {
		return nil, err
	}

	if s.producer != nil {
		_ = s.producer.Publish(ctx, "driver.sos_triggered", driverID.String(), map[string]interface{}{
			"sos_id":    sos.ID.String(),
			"driver_id": driverID.String(),
			"lat":       req.Latitude,
			"lng":       req.Longitude,
			"type":      req.SOSType,
		})
	}

	go s.notifySOSContacts(context.Background(), driverID, sos)

	return sos, nil
}

func (s *logisticsService) notifySOSContacts(ctx context.Context, driverID uuid.UUID, sos *models.DriverSOSEvent) {
	var driver models.Driver
	if err := s.db.WithContext(ctx).Preload("User").First(&driver, "id = ?", driverID).Error; err != nil {
		return
	}

	if driver.SOSContactPhone != nil && *driver.SOSContactPhone != "" && driver.User != nil {
		if s.producer != nil {
			_ = s.producer.Publish(ctx, events.TopicNotificationSend, driver.UserID.String(), events.NotificationPayload{
				UserID:  driver.UserID.String(),
				Title:   "Emergency SOS Alert",
				Message: fmt.Sprintf("%s triggered an SOS (%s). Location: %s", driver.User.FullName, sos.SOSType, formatLatLng(sos.Latitude, sos.Longitude)),
				Type:    "SOS",
				Channel: "sms",
			})
		}
	}
}

func (s *logisticsService) ResolveSOSEvent(ctx context.Context, callerUserID uuid.UUID, callerRole string, sosID uuid.UUID, status string) error {
	sos, err := s.repo.GetSOSEventByID(ctx, sosID)
	if err != nil {
		return err
	}
	if sos == nil {
		return errors.New("SOS event not found")
	}

	role := strings.ToLower(strings.TrimSpace(callerRole))
	isAdmin := role == "admin" || role == "super_admin"
	if !isAdmin {
		drv, dErr := s.repo.FindDriverByUserID(ctx, callerUserID)
		if dErr != nil || drv == nil || drv.ID != sos.DriverID {
			return errors.New("unauthorized: you can only resolve your own SOS alert")
		}
	}

	target := strings.ToLower(strings.TrimSpace(status))
	if target == "" {
		target = models.SOSStatusResolved
	}
	switch target {
	case models.SOSStatusResolved, models.SOSStatusFalseAlarm:
		// allowed for owning driver or admin
	case models.SOSStatusAcknowledged:
		if !isAdmin {
			return errors.New("unauthorized: only safety dispatch admins can acknowledge SOS alerts")
		}
	default:
		return errors.New("invalid status: must be resolved, false_alarm, or acknowledged")
	}

	return s.repo.UpdateSOSStatus(ctx, sosID, target, &callerUserID)
}

func (s *logisticsService) GetActiveSOSEvents(ctx context.Context) ([]models.DriverSOSEvent, error) {
	return s.repo.ListActiveSOSEvents(ctx, 50)
}

func (s *logisticsService) GetActiveSOSByDriver(ctx context.Context, driverID uuid.UUID) (*models.DriverSOSEvent, error) {
	return s.repo.GetActiveSOSByDriver(ctx, driverID)
}

func (s *logisticsService) GetDriverSOSHistory(ctx context.Context, driverID uuid.UUID) ([]models.DriverSOSEvent, error) {
	return s.repo.GetDriverSOSHistory(ctx, driverID, 20)
}

// Incentives & atomic Cashout implemented in earnings_incentives.go

func (s *logisticsService) GetCashoutSummary(ctx context.Context, driverID uuid.UUID) (*CashoutSummary, error) {
	return s.repo.GetCashoutSummary(ctx, driverID)
}

func (s *logisticsService) GetCashoutHistory(ctx context.Context, driverID uuid.UUID, statusFilter string, limit int) ([]models.DriverCashoutRequest, error) {
	return s.repo.GetDriverCashoutHistory(ctx, driverID, statusFilter, limit)
}

// ── Batch Orders ────────────────────────────────────────────────────

func (s *logisticsService) CreateBatchDelivery(ctx context.Context, driverID uuid.UUID, req *CreateBatchRequest) (*models.BatchDeliveryGroup, error) {
	existing, _ := s.repo.GetActiveBatchByDriver(ctx, driverID)
	if existing != nil {
		return nil, errors.New("you already have an active batch delivery")
	}

	batch := &models.BatchDeliveryGroup{
		DriverID:    driverID,
		Status:      models.BatchStatusActive,
		TotalOrders: len(req.OrderIDs),
	}

	if err := s.repo.CreateBatchGroup(ctx, batch); err != nil {
		return nil, err
	}

	for i, oidStr := range req.OrderIDs {
		oid, err := uuid.Parse(oidStr)
		if err != nil {
			continue
		}

		item := models.BatchDeliveryItem{
			BatchID:        batch.ID,
			OrderID:        oid,
			SequenceNumber: i + 1,
			Status:         models.BatchItemPending,
		}

		s.db.WithContext(ctx).Create(&item)

		s.db.WithContext(ctx).Model(&models.Order{}).Where("id = ?", oid).Update("driver_id", driverID)
	}

	return s.repo.GetActiveBatchByDriver(ctx, driverID)
}

func (s *logisticsService) GetActiveBatch(ctx context.Context, driverID uuid.UUID) (*models.BatchDeliveryGroup, error) {
	return s.repo.GetActiveBatchByDriver(ctx, driverID)
}

func (s *logisticsService) UpdateBatchItem(ctx context.Context, itemID uuid.UUID, status string) error {
	return s.repo.UpdateBatchItemStatus(ctx, itemID, status)
}

func (s *logisticsService) CompleteBatch(ctx context.Context, batchID uuid.UUID) error {
	return s.repo.CompleteBatch(ctx, batchID)
}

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
			p.RecommendedActionBn = fmt.Sprintf("এখনই যান — %.2fx লাইভ সার্জ বোনাস চালু!", p.SurgeMultiplier)
		} else {
			p.RecommendedAction = fmt.Sprintf("High demand — %d live orders waiting", p.ActiveOrders)
			p.RecommendedActionBn = fmt.Sprintf("উচ্চ চাহিদা — %dটি সক্রিয় অর্ডার রয়েছে", p.ActiveOrders)
		}
	} else if p.SurgeMultiplier >= 1.1 || p.DemandScore >= 25 || p.ActiveOrders >= 2 {
		p.DemandLevel = "medium"
		p.EstimatedWaitMin = 5
		p.RecommendedAction = "Steady demand — fast order assignment likely"
		p.RecommendedActionBn = "ভালো চাহিদা — দ্রুত অর্ডার পাওয়ার সম্ভাবনা বেশি"
	} else {
		p.DemandLevel = "low"
		if p.ActiveOrders > 0 {
			p.EstimatedWaitMin = 8
			p.RecommendedAction = "Normal activity — moderate order flow"
			p.RecommendedActionBn = "স্বাভাবিক চাহিদা — মাঝারি অর্ডার প্রবাহ"
		} else {
			p.EstimatedWaitMin = 12
			p.RecommendedAction = "Quiet zone — check nearby high-demand zones"
			p.RecommendedActionBn = "কম চাহিদা — কাছাকাছি ব্যস্ত জোনে যেতে পারেন"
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

func (s *logisticsService) CancelDriverShift(ctx context.Context, driverID, slotID uuid.UUID) error {
	return s.repo.CancelShiftBooking(ctx, driverID, slotID)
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
	trafficLabelBn := "স্বাভাবিক ট্রাফিক"
	routeHint := "Main roads are clear — take the direct route"
	routeHintBn := "মূল সড়ক ফাঁকা আছে — সরাসরি রুট ব্যবহার করুন"

	switch {
	case hour >= 8 && hour <= 10:
		trafficFactor = 1.6
		trafficLevel = "heavy"
		trafficLabel = "Morning Office Traffic"
		trafficLabelBn = "সকালের অফিস যানজট"
		routeHint = "Morning rush hour — avoid major intersections and use connector roads"
		routeHintBn = "সকালের ব্যস্ত সময় — প্রধান মোড় এড়িয়ে সংযোগ সড়ক নিন"
	case hour >= 12 && hour <= 14:
		trafficFactor = 1.3
		trafficLevel = "moderate"
		trafficLabel = "Midday Moderate Traffic"
		trafficLabelBn = "দুপুরের মাঝারি ট্রাফিক"
		routeHint = "Lunch rush active — depart promptly after kitchen handover"
		routeHintBn = "লাঞ্চ আওয়ার চলছে — পিকআপের পর দ্রুত রওনা দিন"
	case hour >= 17 && hour <= 20:
		trafficFactor = 1.8
		trafficLevel = "heavy"
		trafficLabel = "Evening Peak Congestion"
		trafficLabelBn = "সন্ধ্যার তীব্র যানজট"
		routeHint = "Heavy evening traffic — using by-lanes can save 5–8 minutes"
		routeHintBn = "তীব্র যানজট — বাই-লেন ও শর্টকাট রুট অনুসরণ করলে ৫-৮ মিনিট সাশ্রয় হবে"
	case hour >= 21 && hour <= 22:
		trafficFactor = 1.25
		trafficLevel = "moderate"
		trafficLabel = "Evening Moderate Traffic"
		trafficLabelBn = "রাতের মাঝারি ট্রাফিক"
		routeHint = "Dinner peak — smooth pace possible on main corridors"
		routeHintBn = "ডিনার পিক — স্বাভাবিক গতিতে ডেলিভারি সম্ভব"
	}

	avgSpeedKmH := 24.0
	estimatedMinutes := int(math.Ceil(roadKm / avgSpeedKmH * 60 * trafficFactor))
	if estimatedMinutes < 4 {
		estimatedMinutes = 4
	}

	// Strictly read real active surge multiplier from DB (1.0 when none active)
	surgeMultiplier := 1.0
	if s.db != nil {
		var dbSurge float64
		if err := s.db.WithContext(ctx).Raw(`
			SELECT COALESCE(MAX(COALESCE(surge_multiplier, multiplier)::float8), 1.0)
			FROM surge_zones
			WHERE is_active = true
			  AND (starts_at IS NULL OR starts_at <= now())
			  AND (ends_at IS NULL OR ends_at >= now())`).Scan(&dbSurge).Error; err == nil && dbSurge > surgeMultiplier {
			surgeMultiplier = dbSurge
		}
	}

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

// ── Ride-hailing (Industry Best-Practice Two-Sided Handshake) ───────

func generateRideStartPIN() string {
	n, err := rand.Int(rand.Reader, big.NewInt(9000))
	if err != nil {
		return "4829"
	}
	return fmt.Sprintf("%04d", 1000+n.Int64())
}

// sanitizeRideForDriver hides the passenger's 4-digit start_pin from the driver
// and hides passenger phone & email until the ride has been accepted.
func sanitizeRideForDriver(ride *models.RideTrip, isAccepted bool) *models.RideTrip {
	if ride == nil {
		return nil
	}
	copied := *ride
	if len(ride.Metadata) > 0 {
		var metaMap map[string]interface{}
		if err := json.Unmarshal(ride.Metadata, &metaMap); err == nil && metaMap != nil {
			delete(metaMap, "start_pin")
			metaMap["pin_required"] = true
			if b, err := json.Marshal(metaMap); err == nil {
				copied.Metadata = models.JSON(b)
			}
		}
	}
	if copied.Rider != nil {
		rCopied := *copied.Rider
		if !isAccepted {
			rCopied.Phone = ""
			rCopied.Email = nil
		}
		copied.Rider = &rCopied
	}
	return &copied
}

// sanitizeRideForPassenger removes the driver's confidential documents, NID, license number,
// bank details, total earnings, and personal email from passenger-facing responses.
func sanitizeRideForPassenger(ride *models.RideTrip) *models.RideTrip {
	if ride == nil {
		return nil
	}
	copied := *ride
	if ride.Driver != nil {
		dCopied := *ride.Driver
		dCopied.NIDNumber = nil
		dCopied.LicenseNumber = nil
		dCopied.LicenseExpiry = nil
		dCopied.TotalEarnings = 0
		dCopied.BankAccount = nil
		dCopied.SOSContactName = nil
		dCopied.SOSContactPhone = nil
		dCopied.Documents = nil

		if ride.Driver.User != nil {
			uCopied := *ride.Driver.User
			uCopied.Email = nil
			dCopied.User = &uCopied
		}
		copied.Driver = &dCopied
	}
	return &copied
}

func extractRideStartPIN(raw models.JSON) string {
	if len(raw) == 0 {
		return ""
	}
	var metaMap map[string]interface{}
	if err := json.Unmarshal(raw, &metaMap); err != nil || metaMap == nil {
		return ""
	}
	if v, ok := metaMap["start_pin"].(string); ok {
		return v
	}
	return ""
}

func isValidBangladeshCoord(lat, lng float64) bool {
	return lat >= 20.5 && lat <= 26.7 && lng >= 88.0 && lng <= 92.8
}

func (s *logisticsService) RequestRide(ctx context.Context, riderID uuid.UUID, req *RequestRideRequest) (*models.RideTrip, error) {
	existing, _ := s.repo.GetActiveRideByRider(ctx, riderID)
	if existing != nil {
		return nil, errors.New("আপনার ইতিমধ্যে একটি সক্রিয় রাইড চলছে")
	}

	pickupLat, pickupLng := req.PickupLat, req.PickupLng
	dropoffLat, dropoffLng := req.DropoffLat, req.DropoffLng
	if !isValidBangladeshCoord(pickupLat, pickupLng) {
		return nil, errors.New("পিকআপ অবস্থানটি বাংলাদেশ সার্ভিস জোনের বাইরে বা অবৈধ স্থানাঙ্ক")
	}
	if !isValidBangladeshCoord(dropoffLat, dropoffLng) {
		return nil, errors.New("গন্তব্য অবস্থানটি বাংলাদেশ সার্ভিস জোনের বাইরে বা অবৈধ স্থানাঙ্ক")
	}

	distKm := haversineDistance(pickupLat, pickupLng, dropoffLat, dropoffLng)
	if distKm < 0.20 {
		return nil, errors.New("পিকআপ ও গন্তব্য অবস্থান অত্যন্ত কাছাকাছি (কমপক্ষে ২০০ মিটার দূরত্ব হতে হবে)")
	}
	if distKm > 250.0 {
		return nil, errors.New("রাইড-হেইলিংয়ের সর্বোচ্চ দূরত্ব ২৫০ কিমি অতিক্রম করেছে")
	}

	// Approximate realistic road routing distance for Bangladesh cities
	roadDistKm := math.Round(distKm*1.30*100) / 100
	distMeters := int(roadDistKm * 1000)
	estMin := int(math.Max(5, math.Round(roadDistKm*3.5)))
	if eta, err := s.CalculateETA(ctx, pickupLat, pickupLng, dropoffLat, dropoffLng); err == nil && eta != nil && eta.EstimatedMinutes > 0 {
		estMin = eta.EstimatedMinutes
	}
	durSeconds := estMin * 60

	fare := s.calculateRideFare(req.VehicleType, roadDistKm)

	payMethod := strings.ToLower(strings.TrimSpace(req.PaymentMethod))
	if payMethod == "" {
		payMethod = "cash"
	}
	switch payMethod {
	case "cash", "wallet", "bkash", "nagad", "card":
		// valid
	default:
		return nil, errors.New("অবৈধ পেমেন্ট মেথড (ক্যাশ, কাজী ওয়ালেট বা বিকাশ নির্বাচন করুন)")
	}

	if payMethod == "wallet" {
		var w models.Wallet
		if err := s.db.WithContext(ctx).Where("user_id = ? AND is_active = true", riderID).First(&w).Error; err != nil {
			return nil, errors.New("আপনার কোনো সক্রিয় ওয়ালেট নেই — ওয়ালেট তৈরি বা টপ-আপ করুন")
		}
		if w.Balance < fare.TotalFare {
			return nil, fmt.Errorf("আপনার ওয়ালেটে পর্যাপ্ত ব্যালেন্স নেই (প্রয়োজন ৳%d, বর্তমান ব্যালেন্স ৳%d)। ওয়ালেট টপ-আপ করুন অথবা ক্যাশ বেছে নিন।", fare.TotalFare/100, w.Balance/100)
		}
	}

	startPIN := generateRideStartPIN()
	metaBytes, _ := json.Marshal(map[string]interface{}{
		"start_pin":         startPIN,
		"estimated_minutes": estMin,
		"distance_km":       roadDistKm,
	})
	meta := models.JSON(metaBytes)

	ride := &models.RideTrip{
		RiderID:         riderID,
		VehicleType:     req.VehicleType,
		PickupLocation:  models.GeoPoint{Lat: pickupLat, Lng: pickupLng},
		PickupAddress:   strPtrIfNotEmpty(req.PickupAddress),
		DropoffLocation: models.GeoPoint{Lat: dropoffLat, Lng: dropoffLng},
		DropoffAddress:  strPtrIfNotEmpty(req.DropoffAddress),
		DistanceMeters:  &distMeters,
		DurationSeconds: &durSeconds,
		BaseFare:        fare.BaseFare,
		SurgeMultiplier: fare.SurgeMultiplier,
		TotalFare:       fare.TotalFare,
		PaymentMethod:   strPtrIfNotEmpty(payMethod),
		Status:          models.RideStatusRequested,
		Metadata:        meta,
	}

	if err := s.repo.CreateRideTrip(ctx, ride); err != nil {
		return nil, err
	}

	// Broadcast ride request to nearby online drivers via event bus and in-app notifications
	if s.producer != nil {
		go func(r *models.RideTrip) {
			_ = s.producer.Publish(context.Background(), "ride.requested", r.ID.String(), map[string]interface{}{
				"ride_id":      r.ID.String(),
				"vehicle_type": r.VehicleType,
				"pickup_lat":   r.PickupLocation.Lat,
				"pickup_lng":   r.PickupLocation.Lng,
				"total_fare":   r.TotalFare,
			})
		}(ride)
	}

	go func(r *models.RideTrip) {
		var nearbyDrivers []struct {
			UserID uuid.UUID `gorm:"column:user_id"`
		}
		_ = s.db.Raw(`
			SELECT d.user_id
			FROM drivers d
			WHERE d.deleted_at IS NULL
			  AND d.is_verified = true
			  AND d.status IN ('online', 'busy')
			  AND d.user_id <> ?
			ORDER BY
				CASE WHEN d.current_location IS NOT NULL
					THEN ST_Distance(d.current_location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography)
					ELSE 999999999 END ASC
			LIMIT 5
		`, r.RiderID, r.PickupLocation.Lng, r.PickupLocation.Lat).Scan(&nearbyDrivers)

		pAddress := "পিকআপ পয়েন্ট"
		if r.PickupAddress != nil && *r.PickupAddress != "" {
			pAddress = *r.PickupAddress
		}
		dAddress := "গন্তব্য পয়েন্ট"
		if r.DropoffAddress != nil && *r.DropoffAddress != "" {
			dAddress = *r.DropoffAddress
		}
		fareBDT := r.TotalFare / 100
		for _, nd := range nearbyDrivers {
			if nd.UserID == uuid.Nil {
				continue
			}
			dataMap := map[string]interface{}{
				"entity_type":  "ride",
				"entity_id":    r.ID.String(),
				"vehicle_type": r.VehicleType,
				"total_fare":   r.TotalFare,
			}
			dataJSON, _ := json.Marshal(dataMap)
			title := "কাছেই নতুন রাইড রিকোয়েস্ট!"
			bodyText := fmt.Sprintf("পিকআপ: %s → গন্তব্য: %s (ভাড়া: ৳%d)", pAddress, dAddress, fareBDT)
			_ = s.db.Exec(`
				INSERT INTO notifications (id, user_id, type, title, body, data, channel, is_read, sent_at, created_at)
				VALUES (gen_random_uuid(), ?, 'ride_requested', ?, ?, ?::jsonb, 'push', false, now(), now())
			`, nd.UserID, title, bodyText, string(dataJSON))
			if s.rdb != nil {
				_ = s.rdb.Del(context.Background(), fmt.Sprintf("notif:unread:%s", nd.UserID.String()))
				notification.PublishRealtime(context.Background(), s.rdb, nd.UserID, notification.NotifWSMessage{
					Type:      "notification",
					NotifType: "ride_requested",
					Title:     title,
					Body:      bodyText,
					Data:      json.RawMessage(dataJSON),
					Timestamp: time.Now().UTC().Unix(),
				})
			}
			if s.pusher != nil {
				pctx, pcancel := context.WithTimeout(context.Background(), 10*time.Second)
				var tokens []string
				if err := s.db.WithContext(pctx).Model(&models.PushToken{}).
					Where("user_id = ? AND is_active = true", nd.UserID).Pluck("token", &tokens).Error; err == nil && len(tokens) > 0 {
					pushData := map[string]string{
						"type":      "ride_requested",
						"ride_id":   r.ID.String(),
						"click_url": "/rider/rides",
					}
					_ = s.pusher.SendMulti(pctx, tokens, title, bodyText, pushData)
				}
				pcancel()
			}
		}
	}(ride)

	// Return freshly preloaded ride so Passenger sees full details + 4-digit start_pin
	loaded, err := s.repo.GetRideTripByID(ctx, ride.ID)
	if err == nil && loaded != nil {
		return sanitizeRideForPassenger(loaded), nil
	}
	return sanitizeRideForPassenger(ride), nil
}

func (s *logisticsService) GetRideEstimate(ctx context.Context, req *RequestRideRequest) (*RideFareEstimate, error) {
	pickupLat, pickupLng := req.PickupLat, req.PickupLng
	dropoffLat, dropoffLng := req.DropoffLat, req.DropoffLng
	if !isValidBangladeshCoord(pickupLat, pickupLng) {
		return nil, errors.New("পিকআপ অবস্থানটি বাংলাদেশ সার্ভিস জোনের বাইরে বা অবৈধ স্থানাঙ্ক")
	}
	if !isValidBangladeshCoord(dropoffLat, dropoffLng) {
		return nil, errors.New("গন্তব্য অবস্থানটি বাংলাদেশ সার্ভিস জোনের বাইরে বা অবৈধ স্থানাঙ্ক")
	}

	distKm := haversineDistance(pickupLat, pickupLng, dropoffLat, dropoffLng)
	if distKm < 0.20 {
		return nil, errors.New("পিকআপ ও গন্তব্য অবস্থান অত্যন্ত কাছাকাছি (কমপক্ষে ২০০ মিটার দূরত্ব হতে হবে)")
	}
	if distKm > 250.0 {
		return nil, errors.New("রাইড-হেইলিংয়ের সর্বোচ্চ দূরত্ব ২৫০ কিমি অতিক্রম করেছে")
	}

	roadDistKm := math.Round(distKm*1.30*100) / 100
	fare := s.calculateRideFare(req.VehicleType, roadDistKm)

	eta, _ := s.CalculateETA(ctx, pickupLat, pickupLng, dropoffLat, dropoffLng)
	if eta != nil && eta.EstimatedMinutes > 0 {
		fare.EstimatedMinutes = eta.EstimatedMinutes
	} else {
		fare.EstimatedMinutes = int(math.Max(5, math.Round(roadDistKm*3.5)))
	}
	fare.DistanceKm = roadDistKm

	return &fare, nil
}

func (s *logisticsService) GetRideByID(ctx context.Context, rideID, requesterUserID uuid.UUID) (*models.RideTrip, error) {
	ride, err := s.repo.GetRideTripByID(ctx, rideID)
	if err != nil || ride == nil {
		return nil, errors.New("রাইড খুঁজে পাওয়া যায়নি")
	}
	if ride.RiderID == requesterUserID {
		return sanitizeRideForPassenger(ride), nil
	}
	driver, _ := s.repo.FindDriverByUserID(ctx, requesterUserID)
	if driver != nil && ride.DriverID != nil && *ride.DriverID == driver.ID {
		return sanitizeRideForDriver(ride, true), nil
	}
	return nil, errors.New("এই রাইড দেখার অনুমতি নেই")
}

func rideMatchesDriverVehicle(driverVehicle, rideVehicle string) bool {
	dv := strings.ToLower(strings.TrimSpace(driverVehicle))
	rv := strings.ToLower(strings.TrimSpace(rideVehicle))
	switch rv {
	case "bike":
		return dv == "motorcycle" || dv == "bicycle" || dv == "scooter" || dv == "ev_bike"
	case "car", "premium":
		return dv == "car" || dv == "ev_car"
	case "shuttle":
		return dv == "van" || dv == "truck" || dv == "car"
	default:
		return false
	}
}

func (s *logisticsService) GetAvailableRides(ctx context.Context, driverID uuid.UUID) ([]models.RideTrip, error) {
	rides, err := s.repo.ListAvailableRides(ctx, 25)
	if err != nil {
		return nil, err
	}
	driver, _ := s.repo.FindDriverByID(ctx, driverID)

	matched := make([]models.RideTrip, 0, len(rides))
	for i := range rides {
		// Never show a driver their own passenger ride booking in their captain queue
		if driver != nil && rides[i].RiderID == driver.UserID {
			continue
		}
		// Privacy: driver hasn't accepted yet, strip passenger phone & email
		clean := *sanitizeRideForDriver(&rides[i], false)
		if driver != nil && driver.VehicleType != nil {
			// Strict vehicle compatibility
			if !rideMatchesDriverVehicle(*driver.VehicleType, clean.VehicleType) {
				continue
			}
			// Distance filter: If driver has GPS location, only show within 15 km
			if driver.CurrentLocation != nil && (driver.CurrentLocation.Lat != 0 || driver.CurrentLocation.Lng != 0) {
				dKm := haversineDistance(driver.CurrentLocation.Lat, driver.CurrentLocation.Lng, clean.PickupLocation.Lat, clean.PickupLocation.Lng)
				if dKm > 15.0 {
					continue
				}
			}
		}
		matched = append(matched, clean)
	}
	return matched, nil
}

func (s *logisticsService) GetDriverActiveRide(ctx context.Context, driverID uuid.UUID) (*models.RideTrip, error) {
	ride, err := s.repo.GetActiveRideByDriver(ctx, driverID)
	if err != nil || ride == nil {
		return nil, err
	}
	return sanitizeRideForDriver(ride, true), nil
}

func (s *logisticsService) AcceptRide(ctx context.Context, driverID, rideID uuid.UUID) (*models.RideTrip, error) {
	// Ensure driver doesn't already have an active ride
	existing, _ := s.repo.GetActiveRideByDriver(ctx, driverID)
	if existing != nil {
		return nil, errors.New("আপনার ইতিমধ্যে একটি সক্রিয় রাইড চলছে — সেটি সম্পন্ন করে নতুন রাইড নিন")
	}

	// Prevent driver from accepting their own passenger booking
	ride, err := s.repo.GetRideTripByID(ctx, rideID)
	if err != nil || ride == nil {
		return nil, errors.New("রাইড খুঁজে পাওয়া যায়নি")
	}
	driver, err := s.repo.FindDriverByID(ctx, driverID)
	if err != nil || driver == nil {
		return nil, errors.New("ড্রাইভার প্রোফাইল পাওয়া যায়নি")
	}
	if ride.RiderID == driver.UserID {
		return nil, errors.New("নিজের বুক করা রাইড নিজে গ্রহণ করা যাবে না")
	}

	// Verify vehicle type compatibility
	if driver.VehicleType != nil && !rideMatchesDriverVehicle(*driver.VehicleType, ride.VehicleType) {
		return nil, fmt.Errorf("আপনার নিবন্ধিত বাহনের ধরন (%s) দিয়ে এই %s রাইড গ্রহণ করা যাবে না", *driver.VehicleType, ride.VehicleType)
	}

	// Atomic compare-and-swap accept (race-condition safe)
	accepted, err := s.repo.AcceptRideAtomic(ctx, rideID, driverID)
	if err != nil {
		return nil, err
	}
	if !accepted {
		return nil, errors.New("দুঃখিত! রাইডটি ইতিমধ্যে অন্য ড্রাইভার গ্রহণ করেছে বা বাতিল হয়ে গেছে")
	}

	// Mark driver busy
	_ = s.repo.UpdateDriverAvailability(ctx, driverID, false)

	// Notify passenger
	if s.producer != nil {
		driverName := "আপনার ড্রাইভার"
		if driver.User != nil && driver.User.FullName != "" {
			driverName = driver.User.FullName
		}
		go func(passengerID uuid.UUID, dName string) {
			_ = s.producer.Publish(context.Background(), events.TopicNotificationSend, passengerID.String(), events.NotificationPayload{
				UserID:  passengerID.String(),
				Title:   "রাইড কনফার্ম হয়েছে!",
				Message: dName + " আপনার রাইডটি গ্রহণ করেছেন এবং পিকআপে আসছেন।",
				Type:    "RIDE_ACCEPTED",
				Channel: "push",
			})
		}(ride.RiderID, driverName)
	}

	updated, err := s.repo.GetRideTripByID(ctx, rideID)
	if err != nil || updated == nil {
		return nil, errors.New("রাইড লোড করা যায়নি")
	}
	return sanitizeRideForDriver(updated, true), nil
}

func (s *logisticsService) GetDriverRideHistory(ctx context.Context, driverID uuid.UUID, limit, offset int) ([]models.RideTrip, error) {
	trips, err := s.repo.GetDriverTrips(ctx, driverID, limit, offset)
	if err != nil {
		return nil, err
	}
	out := make([]models.RideTrip, 0, len(trips))
	for i := range trips {
		out = append(out, *sanitizeRideForDriver(&trips[i], true))
	}
	return out, nil
}

func (s *logisticsService) UpdateRideStatus(ctx context.Context, rideID uuid.UUID, req *RideStatusUpdate, updaterUserID uuid.UUID) (*models.RideTrip, error) {
	ride, err := s.repo.GetRideTripByID(ctx, rideID)
	if err != nil || ride == nil {
		return nil, errors.New("রাইড খুঁজে পাওয়া যায়নি")
	}

	isPassenger := ride.RiderID == updaterUserID
	driver, _ := s.repo.FindDriverByUserID(ctx, updaterUserID)
	isAssignedDriver := driver != nil && ride.DriverID != nil && *ride.DriverID == driver.ID

	if !isPassenger && !isAssignedDriver {
		return nil, errors.New("এই রাইডের স্ট্যাটাস পরিবর্তন করার অনুমতি আপনার নেই")
	}

	// Cannot mutate terminal states
	if ride.Status == models.RideStatusCompleted || ride.Status == models.RideStatusCancelled {
		return nil, errors.New("এই রাইডটি ইতিমধ্যে সম্পন্ন বা বাতিল হয়ে গেছে")
	}

	target := req.Status
	updates := map[string]interface{}{"status": target}
	now := time.Now().UTC()

	switch target {
	case models.RideStatusDriverArriving:
		if !isAssignedDriver {
			return nil, errors.New("শুধুমাত্র অ্যাসাইনড ড্রাইভার Arriving স্ট্যাটাস দিতে পারবে")
		}
		if ride.Status != models.RideStatusAccepted {
			return nil, errors.New("শুধুমাত্র Accepted রাইডেই Arriving দেওয়া যাবে")
		}

	case models.RideStatusInProgress:
		if !isAssignedDriver {
			return nil, errors.New("শুধুমাত্র অ্যাসাইনড ড্রাইভার যাত্রা শুরু করতে পারবে")
		}
		if ride.Status != models.RideStatusAccepted && ride.Status != models.RideStatusDriverArriving {
			return nil, errors.New("রাইডটি যাত্রা শুরুর অবস্থায় নেই")
		}
		// Enforce 4-digit Start-Trip Safety PIN verification
		if expectedPin := extractRideStartPIN(ride.Metadata); expectedPin != "" {
			providedPin := strings.TrimSpace(req.PIN)
			if providedPin == "" {
				return nil, errors.New("যাত্রা শুরু করতে প্যাসেঞ্জারের ৪-ডিজিট স্টার্ট পিন দিন")
			}
			if providedPin != expectedPin {
				return nil, errors.New("স্টার্ট পিন সঠিক নয়! প্যাসেঞ্জারের কাছ থেকে সঠিক ৪-ডিজিট পিন জেনে নিন")
			}
		}
		updates["picked_up_at"] = now

	case models.RideStatusCompleted:
		if !isAssignedDriver {
			return nil, errors.New("শুধুমাত্র অ্যাসাইনড ড্রাইভার ট্রিপ সম্পন্ন করতে পারবে")
		}
		if ride.Status != models.RideStatusInProgress {
			return nil, errors.New("ট্রিপ শুরু হওয়ার আগে সম্পন্ন করা যাবে না")
		}
		updates["completed_at"] = now

	case models.RideStatusCancelled:
		if ride.Status == models.RideStatusInProgress && isPassenger {
			return nil, errors.New("চলমান যাত্রা প্যাসেঞ্জার বাতিল করতে পারবে না")
		}
		if isAssignedDriver && !isPassenger && (ride.Status == models.RideStatusAccepted || ride.Status == models.RideStatusDriverArriving) {
			// Driver is cancelling after accepting, but before trip starts.
			// Do NOT cancel the passenger's whole ride; reset to requested so other drivers can pick it up!
			updates["status"] = models.RideStatusRequested
			updates["driver_id"] = nil
			updates["accepted_at"] = nil
			reason := "ড্রাইভার রাইড বাতিল করেছেন"
			if strings.TrimSpace(req.Reason) != "" {
				reason = strings.TrimSpace(req.Reason)
			}
			updates["cancel_reason"] = reason

			if err := s.repo.UpdateRideTrip(ctx, rideID, updates); err != nil {
				return nil, err
			}
			if ride.DriverID != nil {
				s.refreshDriverAvailability(ctx, *ride.DriverID)
			}

			// Notify passenger that another driver is being searched
			if s.producer != nil {
				go func(passengerID uuid.UUID) {
					_ = s.producer.Publish(context.Background(), events.TopicNotificationSend, passengerID.String(), events.NotificationPayload{
						UserID:  passengerID.String(),
						Title:   "ড্রাইভার পুনরায় খোঁজা হচ্ছে",
						Message: "আপনার পূর্বের ড্রাইভার রাইডটি বাতিল করেছেন। নিকটস্থ অন্য ড্রাইভারদের কাছে রিকোয়েস্ট পাঠানো হচ্ছে।",
						Type:    "RIDE_REDISPATCH",
						Channel: "push",
					})
				}(ride.RiderID)
			}

			updated, _ := s.repo.GetRideTripByID(ctx, rideID)
			return sanitizeRideForDriver(updated, false), nil
		}

		updates["cancelled_at"] = now
		if isAssignedDriver && !isPassenger {
			updates["cancelled_by"] = "driver"
		} else {
			updates["cancelled_by"] = "rider"
		}
		if strings.TrimSpace(req.Reason) != "" {
			updates["cancel_reason"] = strings.TrimSpace(req.Reason)
		}

	default:
		return nil, errors.New("অবৈধ রাইড স্ট্যাটাস")
	}

	if err := s.repo.UpdateRideTrip(ctx, rideID, updates); err != nil {
		return nil, err
	}

	// Side effects on terminal transitions
	if target == models.RideStatusCompleted && ride.DriverID != nil {
		// 1. Process Passenger Wallet deduction if payment method is wallet
		if ride.PaymentMethod != nil && strings.EqualFold(*ride.PaymentMethod, "wallet") && ride.TotalFare > 0 && s.db != nil {
			var w models.Wallet
			if err := s.db.WithContext(ctx).Where("user_id = ? AND is_active = true", ride.RiderID).First(&w).Error; err == nil {
				balanceAfter := w.Balance - ride.TotalFare
				if err := s.db.WithContext(ctx).Model(&w).Update("balance", balanceAfter).Error; err == nil {
					refType := "ride"
					desc := fmt.Sprintf("KAZI Ride Trip (%s)", strings.ToUpper(ride.VehicleType))
					txLog := models.WalletTransaction{
						ID:            uuid.New(),
						WalletID:      w.ID,
						Type:          models.WalletTxDebit,
						Amount:        ride.TotalFare,
						BalanceAfter:  balanceAfter,
						ReferenceType: &refType,
						ReferenceID:   &ride.ID,
						Description:   &desc,
						CreatedAt:     now,
					}
					_ = s.db.WithContext(ctx).Create(&txLog).Error
					if s.rdb != nil {
						_ = s.rdb.Del(ctx, fmt.Sprintf("wallet:balance:%s", ride.RiderID.String()))
					}
					if s.producer != nil {
						go func(pID uuid.UUID, fare int64) {
							_ = s.producer.Publish(context.Background(), events.TopicNotificationSend, pID.String(), events.NotificationPayload{
								UserID:  pID.String(),
								Title:   "ওয়ালেট থেকে ভাড়া পরিশোধ",
								Message: fmt.Sprintf("আপনার রাইডের ভাড়া ৳%d ওয়ালেট থেকে সফলভাবে কাটা হয়েছে।", fare/100),
								Type:    "PAYMENT_SUCCESS",
								Channel: "push",
							})
						}(ride.RiderID, ride.TotalFare)
					}
				}
			}
		}

		// 2. Credit driver_earnings idempotently in BST date bucket, update driver totals & active shift
		if s.db != nil && ride.TotalFare > 0 {
			var existingCnt int64
			_ = s.db.WithContext(ctx).Model(&models.DriverEarning{}).
				Where("driver_id = ? AND order_id = ? AND type = 'delivery'", *ride.DriverID, ride.ID).
				Count(&existingCnt).Error

			if existingCnt == 0 {
				earningType := "delivery"
				desc := fmt.Sprintf("KAZI Ride Trip (%s)", strings.ToUpper(ride.VehicleType))
				earning := models.DriverEarning{
					ID:          uuid.New(),
					PeriodDate:  bstDateForPeriod("daily"),
					DriverID:    *ride.DriverID,
					OrderID:     &ride.ID,
					Type:        &earningType,
					Amount:      ride.TotalFare,
					Currency:    "BDT",
					Description: &desc,
					CreatedAt:   now,
				}
				_ = s.db.WithContext(ctx).Create(&earning).Error
				_ = s.db.WithContext(ctx).Exec(
					`UPDATE drivers SET total_deliveries = total_deliveries + 1, total_earnings = total_earnings + $1, updated_at = now() WHERE id = $2`,
					ride.TotalFare, *ride.DriverID,
				).Error
				_ = s.db.WithContext(ctx).Exec(`
					UPDATE driver_shifts
					SET total_deliveries = total_deliveries + 1,
					    total_earned = total_earned + $1
					WHERE driver_id = $2 AND ended_at IS NULL`, ride.TotalFare, *ride.DriverID).Error
			}
		}
		s.refreshDriverAvailability(ctx, *ride.DriverID)
		s.RecordTripIncentives(ctx, *ride.DriverID, ride.TotalFare)
	} else if target == models.RideStatusCancelled && ride.DriverID != nil {
		s.refreshDriverAvailability(ctx, *ride.DriverID)
	}

	s.notifyRideTransition(ctx, ride, target, isPassenger)

	updated, err := s.repo.GetRideTripByID(ctx, rideID)
	if err != nil {
		return nil, err
	}
	if isAssignedDriver && !isPassenger {
		return sanitizeRideForDriver(updated, true), nil
	}
	return sanitizeRideForPassenger(updated), nil
}

func (s *logisticsService) GetActiveRide(ctx context.Context, riderID uuid.UUID) (*models.RideTrip, error) {
	ride, err := s.repo.GetActiveRideByRider(ctx, riderID)
	if err != nil || ride == nil {
		return nil, err
	}
	return sanitizeRideForPassenger(ride), nil
}

func (s *logisticsService) GetRiderTrips(ctx context.Context, riderID uuid.UUID, limit, offset int) ([]models.RideTrip, error) {
	trips, err := s.repo.GetRiderTrips(ctx, riderID, limit, offset)
	if err != nil {
		return nil, err
	}
	out := make([]models.RideTrip, 0, len(trips))
	for i := range trips {
		out = append(out, *sanitizeRideForPassenger(&trips[i]))
	}
	return out, nil
}

func (s *logisticsService) RateRide(ctx context.Context, rideID uuid.UUID, rating int16, raterUserID uuid.UUID) error {
	if rating < 1 || rating > 5 {
		return errors.New("রেটিং ১ থেকে ৫-এর মধ্যে হতে হবে")
	}
	ride, err := s.repo.GetRideTripByID(ctx, rideID)
	if err != nil || ride == nil {
		return errors.New("রাইড খুঁজে পাওয়া যায়নি")
	}
	if ride.Status != models.RideStatusCompleted {
		return errors.New("শুধুমাত্র সম্পন্ন রাইডেই রেটিং দেওয়া যাবে")
	}

	field := ""
	isPassengerRatingDriver := false
	if ride.RiderID == raterUserID {
		field = "rating_by_rider"
		isPassengerRatingDriver = true
		if ride.RatingByRider != nil {
			return errors.New("আপনি ইতিমধ্যে এই রাইডে রেটিং দিয়েছেন")
		}
	} else {
		driver, _ := s.repo.FindDriverByUserID(ctx, raterUserID)
		if driver != nil && ride.DriverID != nil && *ride.DriverID == driver.ID {
			field = "rating_by_driver"
			if ride.RatingByDriver != nil {
				return errors.New("আপনি ইতিমধ্যে এই প্যাসেঞ্জারকে রেটিং দিয়েছেন")
			}
		}
	}
	if field == "" {
		return errors.New("এই রাইডে রেটিং দেওয়ার অনুমতি আপনার নেই")
	}

	if err := s.repo.UpdateRideTrip(ctx, rideID, map[string]interface{}{field: rating}); err != nil {
		return err
	}

	// Recalculate driver's live average rating when passenger rates the driver
	if isPassengerRatingDriver && ride.DriverID != nil && s.db != nil {
		_ = s.db.WithContext(ctx).Exec(`
			UPDATE drivers
			SET rating_avg = COALESCE((
				SELECT ROUND(AVG(rating_by_rider)::numeric, 2)
				FROM ride_trips
				WHERE driver_id = $1 AND rating_by_rider IS NOT NULL
			), rating_avg)
			WHERE id = $1
		`, *ride.DriverID).Error
		if rating == 5 {
			s.RecordRatingIncentive(ctx, *ride.DriverID)
		}
	}
	return nil
}

// ── Fare Calculation ────────────────────────────────────────────────

func (s *logisticsService) calculateRideFare(vehicleType string, distKm float64) RideFareEstimate {
	var baseFare, perKmFare int64
	var minFare int64
	switch vehicleType {
	case models.RideVehicleBike:
		baseFare, perKmFare, minFare = 3000, 1500, 4000
	case models.RideVehicleCar:
		baseFare, perKmFare, minFare = 7000, 2500, 10000
	case models.RideVehiclePremium:
		baseFare, perKmFare, minFare = 12000, 4000, 18000
	case models.RideVehicleShuttle:
		baseFare, perKmFare, minFare = 15000, 3500, 20000
	default:
		baseFare, perKmFare, minFare = 3000, 1500, 4000
	}

	if s.db != nil {
		var cfg struct {
			BaseFare  int64
			PerKmRate int64
			MinFare   int64
		}
		cfgType := "ride_" + vehicleType
		if err := s.db.Raw(`
			SELECT base_fare, per_km_rate, min_fare
			FROM pricing_configs
			WHERE (config_type = ? OR config_type = ?) AND is_active = true
			ORDER BY CASE WHEN config_type = ? THEN 0 ELSE 1 END, created_at DESC
			LIMIT 1
		`, cfgType, "ride", cfgType).Scan(&cfg).Error; err == nil && cfg.BaseFare > 0 {
			baseFare = cfg.BaseFare
			if cfg.PerKmRate > 0 {
				perKmFare = cfg.PerKmRate
			}
			if cfg.MinFare > 0 {
				minFare = cfg.MinFare
			} else {
				minFare = baseFare
			}
		}
	}

	distanceFare := int64(distKm * float64(perKmFare))
	surgeMultiplier := 1.0

	if s.db != nil {
		var liveSurge float64
		if err := s.db.Raw(`
			SELECT COALESCE(MAX(COALESCE(surge_multiplier, multiplier)::float8), 1.0)
			FROM surge_zones
			WHERE is_active = true
			  AND (starts_at IS NULL OR starts_at <= now())
			  AND (ends_at IS NULL OR ends_at >= now())
		`).Scan(&liveSurge).Error; err == nil && liveSurge > 1.0 {
			surgeMultiplier = liveSurge
		}
	}

	// Dynamic peak surge is only applied if configured in pricing_configs (peak_multiplier > 1.0)
	if surgeMultiplier <= 1.0 && s.db != nil {
		var peakCfg float64
		_ = s.db.Raw(`
			SELECT COALESCE(MAX(peak_multiplier::float8), 1.0)
			FROM pricing_configs
			WHERE config_type LIKE 'ride%' AND is_active = true
		`).Scan(&peakCfg)
		if peakCfg > 1.0 {
			hour := time.Now().UTC().Add(6 * time.Hour).Hour()
			if (hour >= 8 && hour <= 10) || (hour >= 17 && hour <= 20) {
				surgeMultiplier = peakCfg
			}
		}
	}

	totalFare := int64(float64(baseFare+distanceFare) * surgeMultiplier)
	if totalFare < minFare {
		totalFare = minFare
	}

	return RideFareEstimate{
		BaseFare:        baseFare,
		DistanceFare:    distanceFare,
		SurgeMultiplier: surgeMultiplier,
		TotalFare:       totalFare,
	}
}

// ── Helpers ─────────────────────────────────────────────────────────

func strPtrIfNotEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func haversineDistance(lat1, lng1, lat2, lng2 float64) float64 {
	const R = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180
	dLng := (lng2 - lng1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}

func formatLatLng(lat, lng float64) string {
	return fmt.Sprintf("%.4f, %.4f", lat, lng)
}

// notifyRideTransition tells the other party about a ride status change. The generic
// notification.send topic is persisted, pushed and streamed by the worker.
func (s *logisticsService) notifyRideTransition(ctx context.Context, ride *models.RideTrip, target string, byPassenger bool) {
	if s.producer == nil || ride == nil {
		return
	}
	var title, body string
	toPassenger := !byPassenger
	switch target {
	case models.RideStatusDriverArriving:
		title, body = "ড্রাইভার আসছেন", "আপনার ড্রাইভার পিকআপ পয়েন্টের দিকে আসছেন।"
	case models.RideStatusInProgress:
		title, body = "রাইড শুরু হয়েছে", "আপনার যাত্রা শুরু হয়েছে। নিরাপদ যাত্রা কামনা করছি!"
	case models.RideStatusCompleted:
		title, body = "রাইড সম্পন্ন!", fmt.Sprintf("আপনার রাইড শেষ হয়েছে। মোট ভাড়া ৳%d। ড্রাইভারকে রেটিং দিন।", ride.TotalFare/100)
		toPassenger = true
	case models.RideStatusCancelled:
		title, body = "রাইড বাতিল হয়েছে", "রাইডটি বাতিল করা হয়েছে।"
	default:
		return
	}

	var recipient uuid.UUID
	if toPassenger {
		recipient = ride.RiderID
	} else if ride.DriverID != nil {
		var users []uuid.UUID
		_ = s.db.WithContext(ctx).Raw(`SELECT user_id FROM drivers WHERE id = ?`, *ride.DriverID).Scan(&users).Error
		if len(users) > 0 {
			recipient = users[0]
		}
	}
	if recipient == uuid.Nil {
		return
	}
	go func(uid uuid.UUID) {
		_ = s.producer.Publish(context.Background(), events.TopicNotificationSend, uid.String(), events.NotificationPayload{
			UserID:  uid.String(),
			Title:   title,
			Message: body,
			Type:    "RIDE_STATUS",
			Channel: "push",
		})
	}(recipient)
}
