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
		if err == nil {
			cityID = &cid
		}
	}

	app := &models.DriverOnboardingApplication{
		UserID:        userID,
		FullName:      "",
		Phone:         "",
		CityID:        cityID,
		VehicleType:   &req.VehicleType,
		VehicleNumber: strPtrIfNotEmpty(req.VehicleNumber),
		LicenseNumber: strPtrIfNotEmpty(req.LicenseNumber),
		NIDNumber:     strPtrIfNotEmpty(req.NIDNumber),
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
	return app, nil
}

func (s *logisticsService) UploadOnboardingDoc(ctx context.Context, userID uuid.UUID, req *UploadOnboardingDocRequest) error {
	app, err := s.repo.GetOnboardingByUserID(ctx, userID)
	if err != nil || app == nil {
		return errors.New("no onboarding application found")
	}
	if app.Status == models.OnboardingApproved {
		return errors.New("application already approved")
	}

	updates := map[string]interface{}{"updated_at": time.Now().UTC()}
	switch req.DocType {
	case "nid_front":
		updates["nid_front_url"] = req.FileURL
	case "nid_back":
		updates["nid_back_url"] = req.FileURL
	case "license":
		updates["license_url"] = req.FileURL
	case "vehicle_photo":
		updates["vehicle_photo_url"] = req.FileURL
	case "selfie":
		updates["selfie_url"] = req.FileURL
	}

	if app.Status == models.OnboardingPending {
		updates["status"] = models.OnboardingDocumentsUploaded
	}

	return s.repo.UpdateOnboarding(ctx, app.ID, updates)
}

func (s *logisticsService) GetOnboardingStatus(ctx context.Context, userID uuid.UUID) (*models.DriverOnboardingApplication, error) {
	return s.repo.GetOnboardingByUserID(ctx, userID)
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
		"rejection_reason": req.Reason,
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
		SOSType:     req.SOSType,
		Description: strPtrIfNotEmpty(req.Description),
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

	if driver.SOSContactPhone != nil && *driver.SOSContactPhone != "" {
		if s.producer != nil {
			_ = s.producer.Publish(ctx, events.TopicNotificationSend, driverID.String(), events.NotificationPayload{
				UserID:  driverID.String(),
				Title:   "জরুরি SOS সতর্কতা",
				Message: driver.User.FullName + " জরুরি সাহায্য চাচ্ছে। লোকেশন: " + formatLatLng(sos.Latitude, sos.Longitude),
				Type:    "SOS",
				Channel: "sms",
			})
		}
	}
}

func (s *logisticsService) ResolveSOSEvent(ctx context.Context, sosID uuid.UUID, status string, acknowledgedBy *uuid.UUID) error {
	return s.repo.UpdateSOSStatus(ctx, sosID, status, acknowledgedBy)
}

func (s *logisticsService) GetActiveSOSEvents(ctx context.Context) ([]models.DriverSOSEvent, error) {
	return s.repo.ListActiveSOSEvents(ctx, 50)
}

// ── Incentives ──────────────────────────────────────────────────────

func (s *logisticsService) GetDriverIncentives(ctx context.Context, driverID uuid.UUID) ([]IncentiveWithProgress, error) {
	rules, err := s.repo.GetActiveIncentiveRules(ctx)
	if err != nil {
		return nil, err
	}

	today := time.Now().UTC().Truncate(24 * time.Hour)
	progress, _ := s.repo.GetDriverIncentiveProgress(ctx, driverID, today)

	progressMap := make(map[uuid.UUID]models.DriverIncentiveProgress)
	for _, p := range progress {
		progressMap[p.RuleID] = p
	}

	var result []IncentiveWithProgress
	for _, rule := range rules {
		item := IncentiveWithProgress{
			ID:            rule.ID,
			Name:          rule.Name,
			Description:   rule.Description,
			IncentiveType: rule.IncentiveType,
			TargetValue:   rule.TargetValue,
			BonusAmount:   rule.BonusAmount,
			Period:        rule.Period,
			EndsAt:        rule.EndsAt,
		}
		if p, ok := progressMap[rule.ID]; ok {
			item.CurrentValue = p.CurrentValue
			item.IsCompleted = p.IsCompleted
			item.BonusPaid = p.BonusPaid
		}
		result = append(result, item)
	}
	return result, nil
}

func (s *logisticsService) IncrementIncentiveProgress(ctx context.Context, driverID uuid.UUID, incentiveType string) {
	rules, err := s.repo.GetActiveIncentiveRules(ctx)
	if err != nil {
		return
	}

	today := time.Now().UTC().Truncate(24 * time.Hour)
	for _, rule := range rules {
		if rule.IncentiveType == incentiveType {
			_ = s.repo.UpsertIncentiveProgress(ctx, driverID, rule.ID, today, 1, rule.TargetValue)
		}
	}
}

// ── Cashout ─────────────────────────────────────────────────────────

func (s *logisticsService) RequestCashout(ctx context.Context, driverID uuid.UUID, req *RequestCashoutRequest) (*models.DriverCashoutRequest, error) {
	summary, err := s.repo.GetCashoutSummary(ctx, driverID)
	if err != nil {
		return nil, err
	}

	if req.Amount > summary.AvailableBalance {
		return nil, errors.New("insufficient balance for cashout")
	}

	const minCashout = 5000
	if req.Amount < minCashout {
		return nil, errors.New("minimum cashout amount is ৳50")
	}

	cashout := &models.DriverCashoutRequest{
		DriverID:      driverID,
		Amount:        req.Amount,
		Method:        req.Method,
		AccountNumber: req.AccountNumber,
		AccountName:   strPtrIfNotEmpty(req.AccountName),
		Status:        models.CashoutPending,
	}

	if err := s.repo.CreateCashoutRequest(ctx, cashout); err != nil {
		return nil, err
	}
	return cashout, nil
}

func (s *logisticsService) GetCashoutSummary(ctx context.Context, driverID uuid.UUID) (*CashoutSummary, error) {
	return s.repo.GetCashoutSummary(ctx, driverID)
}

func (s *logisticsService) GetCashoutHistory(ctx context.Context, driverID uuid.UUID) ([]models.DriverCashoutRequest, error) {
	return s.repo.GetDriverCashoutHistory(ctx, driverID, 20)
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

// ── Heatmap ─────────────────────────────────────────────────────────

type dhakaZoneSeed struct {
	Name       string
	Lat        float64
	Lng        float64
	BaseOrders int
	BaseDriver int
	PeakWeight float64
}

var dhakaDemandZones = []dhakaZoneSeed{
	{Name: "ধানমন্ডি ২৭ ও সাতমসজিদ রোড", Lat: 23.7461, Lng: 90.3742, BaseOrders: 18, BaseDriver: 6, PeakWeight: 1.35},
	{Name: "গুলশান ২ সার্কেল", Lat: 23.7949, Lng: 90.4143, BaseOrders: 22, BaseDriver: 7, PeakWeight: 1.45},
	{Name: "বনানী ১১ নং রোড", Lat: 23.7937, Lng: 90.4066, BaseOrders: 19, BaseDriver: 6, PeakWeight: 1.40},
	{Name: "উত্তরা সেক্টর ৭ ও ১১", Lat: 23.8696, Lng: 90.3982, BaseOrders: 15, BaseDriver: 7, PeakWeight: 1.20},
	{Name: "মিরপুর ১০ সার্কেল", Lat: 23.8069, Lng: 90.3687, BaseOrders: 14, BaseDriver: 6, PeakWeight: 1.15},
	{Name: "বসুন্ধরা আর/এ গেট", Lat: 23.8135, Lng: 90.4242, BaseOrders: 16, BaseDriver: 5, PeakWeight: 1.30},
	{Name: "মোহাম্মদপুর তাজমহল রোড", Lat: 23.7662, Lng: 90.3589, BaseOrders: 11, BaseDriver: 5, PeakWeight: 1.10},
	{Name: "মতিঝিল বাণিজ্যিক এলাকা", Lat: 23.7330, Lng: 90.4172, BaseOrders: 10, BaseDriver: 6, PeakWeight: 1.05},
}

func nearestDhakaZoneName(lat, lng float64) string {
	bestName := "ঢাকা মেট্রো জোন"
	bestDist := 9999.0
	for _, z := range dhakaDemandZones {
		d := haversineDistance(lat, lng, z.Lat, z.Lng)
		if d < bestDist {
			bestDist = d
			bestName = z.Name
		}
	}
	if bestDist > 6.0 {
		return fmt.Sprintf("জোন (%.3f, %.3f)", lat, lng)
	}
	return bestName
}

func enrichHeatmapPoint(p *HeatmapPoint) {
	if p.ZoneName == "" {
		p.ZoneName = nearestDhakaZoneName(p.Latitude, p.Longitude)
	}
	if p.SurgeMultiplier <= 0 {
		p.SurgeMultiplier = 1.0
	}
	p.SurgeMultiplier = math.Round(p.SurgeMultiplier*100) / 100
	p.DemandScore = math.Round(p.DemandScore*10) / 10

	if p.SurgeMultiplier >= 1.4 || p.DemandScore >= 75 {
		p.DemandLevel = "high"
		p.EstimatedWaitMin = 2
		p.RecommendedAction = fmt.Sprintf("এখনই যান — %.1fx সার্জ বোনাস চালু!", p.SurgeMultiplier)
	} else if p.SurgeMultiplier >= 1.15 || p.DemandScore >= 40 {
		p.DemandLevel = "medium"
		p.EstimatedWaitMin = 5
		p.RecommendedAction = "ভালো চাহিদা — দ্রুত অর্ডার পাওয়ার সম্ভাবনা বেশি"
	} else {
		p.DemandLevel = "low"
		p.EstimatedWaitMin = 9
		p.RecommendedAction = "স্বাভাবিক চাহিদা — কাছাকাছি হটস্পটে যেতে পারেন"
	}
}

func (s *logisticsService) GetDemandHeatmap(ctx context.Context, cityID *uuid.UUID) ([]HeatmapPoint, error) {
	var points []HeatmapPoint
	var err error
	if s.repo != nil {
		points, err = s.repo.GetLatestHeatmapData(ctx, cityID)
		if err == nil && len(points) == 0 {
			// Try generating fresh snapshot from live DB orders/drivers
			_ = s.repo.GenerateHeatmapSnapshot(ctx)
			points, _ = s.repo.GetLatestHeatmapData(ctx, cityID)
		}
	}

	// If DB has no active snapshot rows yet, compute intelligent BST time-of-day Dhaka demand grid
	if len(points) == 0 {
		bstNow := time.Now().UTC().Add(6 * time.Hour)
		hour := bstNow.Hour()
		timeMult := 0.85
		switch {
		case hour >= 12 && hour <= 14: // Lunch peak
			timeMult = 1.35
		case hour >= 16 && hour <= 18: // Evening snacks
			timeMult = 1.15
		case hour >= 19 && hour <= 22: // Dinner peak
			timeMult = 1.50
		case hour >= 23 || hour <= 5: // Late night
			timeMult = 0.65
		}

		// Boost with actual active orders count in DB if available
		var livePending int64
		if s.db != nil {
			_ = s.db.WithContext(ctx).Table("orders").
				Where("status IN ('pending','confirmed','preparing','ready','ready_for_pickup')").
				Count(&livePending).Error
		}
		liveBoost := int(livePending / 3)

		points = make([]HeatmapPoint, 0, len(dhakaDemandZones))
		for i, z := range dhakaDemandZones {
			orders := int(math.Round(float64(z.BaseOrders)*timeMult*z.PeakWeight)) + (liveBoost % (i + 3))
			drivers := z.BaseDriver
			if drivers < 1 {
				drivers = 1
			}
			ratio := float64(orders) / float64(drivers)
			surge := 1.0
			switch {
			case ratio >= 4.0:
				surge = 1.6
			case ratio >= 3.0:
				surge = 1.4
			case ratio >= 2.2:
				surge = 1.25
			case ratio >= 1.6:
				surge = 1.1
			}
			score := math.Min(100, math.Max(15, float64(orders)*3.8-float64(drivers)*2.5+surge*15))
			pt := HeatmapPoint{
				Latitude:        z.Lat,
				Longitude:       z.Lng,
				ZoneName:        z.Name,
				DemandScore:     score,
				ActiveOrders:    orders,
				ActiveDrivers:   drivers,
				SurgeMultiplier: surge,
			}
			enrichHeatmapPoint(&pt)
			points = append(points, pt)
		}
		return points, nil
	}

	for i := range points {
		enrichHeatmapPoint(&points[i])
	}
	return points, err
}

func (s *logisticsService) RefreshHeatmap(ctx context.Context) error {
	return s.repo.GenerateHeatmapSnapshot(ctx)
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
	// Urban road-network curvature multiplier (Dhaka streets average ~1.28x straight line)
	roadKm := straightKm * 1.28

	bstNow := time.Now().UTC().Add(6 * time.Hour) // BST = UTC+6
	hour := bstNow.Hour()
	trafficFactor := 1.05
	trafficLevel := "low"
	trafficLabelBn := "স্বাভাবিক ট্রাফিক"
	routeHint := "মূল সড়ক ফাঁকা আছে — সরাসরি রুট ব্যবহার করুন"

	switch {
	case hour >= 8 && hour <= 10:
		trafficFactor = 1.6
		trafficLevel = "heavy"
		trafficLabelBn = "সকালের অফিস যানজট"
		routeHint = "সকালের ব্যস্ত সময় — প্রধান মোড় এড়িয়ে সংযোগ সড়ক নিন"
	case hour >= 12 && hour <= 14:
		trafficFactor = 1.3
		trafficLevel = "moderate"
		trafficLabelBn = "দুপুরের মাঝারি ট্রাফিক"
		routeHint = "লাঞ্চ আওয়ার চলছে — পিকআপের পর দ্রুত রওনা দিন"
	case hour >= 17 && hour <= 20:
		trafficFactor = 1.8
		trafficLevel = "heavy"
		trafficLabelBn = "সন্ধ্যার তীব্র যানজট"
		routeHint = "তীব্র যানজট — বাই-লেন ও শর্টকাট রুট অনুসরণ করলে ৫-৮ মিনিট সাশ্রয় হবে"
	case hour >= 21 && hour <= 22:
		trafficFactor = 1.25
		trafficLevel = "moderate"
		trafficLabelBn = "রাতের মাঝারি ট্রাফিক"
		routeHint = "ডিনার পিক — স্বাভাবিক গতিতে ডেলিভারি সম্ভব"
	}

	avgSpeedKmH := 24.0
	estimatedMinutes := int(math.Ceil(roadKm / avgSpeedKmH * 60 * trafficFactor))
	if estimatedMinutes < 4 {
		estimatedMinutes = 4
	}

	surgeMultiplier := 1.0
	// Derive surge multiplier from live surge_zones or peak hour heuristic
	if s.db != nil {
		var dbSurge float64
		if err := s.db.WithContext(ctx).Raw(`SELECT COALESCE(MAX(multiplier::float), 1.0) FROM surge_zones WHERE (starts_at IS NULL OR starts_at <= now()) AND (ends_at IS NULL OR ends_at >= now())`).Scan(&dbSurge).Error; err == nil && dbSurge > surgeMultiplier {
			surgeMultiplier = dbSurge
		}
	}
	if surgeMultiplier <= 1.0 {
		if hour >= 19 && hour <= 22 {
			surgeMultiplier = 1.35
		} else if hour >= 12 && hour <= 14 {
			surgeMultiplier = 1.2
		}
	}

	arrivalBST := bstNow.Add(time.Duration(estimatedMinutes) * time.Minute)

	return &ETAResponse{
		EstimatedMinutes: estimatedMinutes,
		DistanceKm:       math.Round(straightKm*100) / 100,
		RoadDistanceKm:   math.Round(roadKm*100) / 100,
		SurgeMultiplier:  surgeMultiplier,
		TrafficFactor:    trafficFactor,
		TrafficLevel:     trafficLevel,
		TrafficLabelBn:   trafficLabelBn,
		ArrivalTime:      arrivalBST.Format("03:04 PM"),
		OptimalRouteHint: routeHint,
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
// so the driver must verify it in person from the passenger before starting the trip.
func sanitizeRideForDriver(ride *models.RideTrip) *models.RideTrip {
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

func (s *logisticsService) RequestRide(ctx context.Context, riderID uuid.UUID, req *RequestRideRequest) (*models.RideTrip, error) {
	existing, _ := s.repo.GetActiveRideByRider(ctx, riderID)
	if existing != nil {
		return nil, errors.New("আপনার ইতিমধ্যে একটি সক্রিয় রাইড চলছে")
	}

	distKm := haversineDistance(req.PickupLat, req.PickupLng, req.DropoffLat, req.DropoffLng)
	if distKm < 0.05 {
		distKm = 0.5
	}
	distMeters := int(distKm * 1000)
	estMin := int(math.Max(5, math.Round(distKm*3.5)))
	if eta, err := s.CalculateETA(ctx, req.PickupLat, req.PickupLng, req.DropoffLat, req.DropoffLng); err == nil && eta != nil && eta.EstimatedMinutes > 0 {
		estMin = eta.EstimatedMinutes
	}
	durSeconds := estMin * 60

	fare := s.calculateRideFare(req.VehicleType, distKm)
	payMethod := req.PaymentMethod
	if strings.TrimSpace(payMethod) == "" {
		payMethod = "cash"
	}

	startPIN := generateRideStartPIN()
	metaBytes, _ := json.Marshal(map[string]interface{}{
		"start_pin":         startPIN,
		"estimated_minutes": estMin,
		"distance_km":       math.Round(distKm*100) / 100,
	})
	meta := models.JSON(metaBytes)

	ride := &models.RideTrip{
		RiderID:         riderID,
		VehicleType:     req.VehicleType,
		PickupLocation:  models.GeoPoint{Lat: req.PickupLat, Lng: req.PickupLng},
		PickupAddress:   strPtrIfNotEmpty(req.PickupAddress),
		DropoffLocation: models.GeoPoint{Lat: req.DropoffLat, Lng: req.DropoffLng},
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

	// Broadcast ride request to nearby online drivers via event bus (non-blocking)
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

	// Return freshly preloaded ride so Passenger sees full details + 4-digit start_pin
	loaded, err := s.repo.GetRideTripByID(ctx, ride.ID)
	if err == nil && loaded != nil {
		return loaded, nil
	}
	return ride, nil
}

func (s *logisticsService) GetRideEstimate(ctx context.Context, req *RequestRideRequest) (*RideFareEstimate, error) {
	distKm := haversineDistance(req.PickupLat, req.PickupLng, req.DropoffLat, req.DropoffLng)
	if distKm < 0.05 {
		distKm = 0.5
	}
	fare := s.calculateRideFare(req.VehicleType, distKm)

	eta, _ := s.CalculateETA(ctx, req.PickupLat, req.PickupLng, req.DropoffLat, req.DropoffLng)
	if eta != nil {
		fare.EstimatedMinutes = eta.EstimatedMinutes
	}
	fare.DistanceKm = math.Round(distKm*100) / 100

	return &fare, nil
}

func (s *logisticsService) GetRideByID(ctx context.Context, rideID, requesterUserID uuid.UUID) (*models.RideTrip, error) {
	ride, err := s.repo.GetRideTripByID(ctx, rideID)
	if err != nil || ride == nil {
		return nil, errors.New("রাইড খুঁজে পাওয়া যায়নি")
	}
	if ride.RiderID == requesterUserID {
		return ride, nil
	}
	driver, _ := s.repo.FindDriverByUserID(ctx, requesterUserID)
	if driver != nil && ride.DriverID != nil && *ride.DriverID == driver.ID {
		return sanitizeRideForDriver(ride), nil
	}
	return nil, errors.New("এই রাইড দেখার অনুমতি নেই")
}

func (s *logisticsService) GetAvailableRides(ctx context.Context, driverID uuid.UUID) ([]models.RideTrip, error) {
	rides, err := s.repo.ListAvailableRides(ctx, 25)
	if err != nil {
		return nil, err
	}
	sanitized := make([]models.RideTrip, 0, len(rides))
	for i := range rides {
		sanitized = append(sanitized, *sanitizeRideForDriver(&rides[i]))
	}
	return sanitized, nil
}

func (s *logisticsService) GetDriverActiveRide(ctx context.Context, driverID uuid.UUID) (*models.RideTrip, error) {
	ride, err := s.repo.GetActiveRideByDriver(ctx, driverID)
	if err != nil || ride == nil {
		return nil, err
	}
	return sanitizeRideForDriver(ride), nil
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
	return sanitizeRideForDriver(updated), nil
}

func (s *logisticsService) GetDriverRideHistory(ctx context.Context, driverID uuid.UUID, limit, offset int) ([]models.RideTrip, error) {
	trips, err := s.repo.GetDriverTrips(ctx, driverID, limit, offset)
	if err != nil {
		return nil, err
	}
	out := make([]models.RideTrip, 0, len(trips))
	for i := range trips {
		out = append(out, *sanitizeRideForDriver(&trips[i]))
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
		_ = s.repo.UpdateDriverAvailability(ctx, *ride.DriverID, true)
		// Credit driver_earnings (schema-compliant type='delivery' + description) and increment driver stats
		if s.db != nil && ride.TotalFare > 0 {
			earningType := "delivery"
			desc := fmt.Sprintf("KAZI Ride Trip (%s)", strings.ToUpper(ride.VehicleType))
			earning := models.DriverEarning{
				ID:          uuid.New(),
				PeriodDate:  time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC),
				DriverID:    *ride.DriverID,
				OrderID:     &ride.ID,
				Type:        &earningType,
				Amount:      ride.TotalFare,
				Currency:    "BDT",
				Description: &desc,
			}
			_ = s.db.WithContext(ctx).Create(&earning).Error
			_ = s.db.WithContext(ctx).Exec(
				`UPDATE drivers SET total_deliveries = total_deliveries + 1, total_earnings = total_earnings + $1, updated_at = now() WHERE id = $2`,
				ride.TotalFare, *ride.DriverID,
			).Error
		}
		go s.IncrementIncentiveProgress(context.Background(), *ride.DriverID, "ride_count")
	} else if target == models.RideStatusCancelled && ride.DriverID != nil {
		_ = s.repo.UpdateDriverAvailability(ctx, *ride.DriverID, true)
	}

	updated, err := s.repo.GetRideTripByID(ctx, rideID)
	if err != nil {
		return nil, err
	}
	if isAssignedDriver && !isPassenger {
		return sanitizeRideForDriver(updated), nil
	}
	return updated, nil
}

func (s *logisticsService) GetActiveRide(ctx context.Context, riderID uuid.UUID) (*models.RideTrip, error) {
	return s.repo.GetActiveRideByRider(ctx, riderID)
}

func (s *logisticsService) GetRiderTrips(ctx context.Context, riderID uuid.UUID, limit, offset int) ([]models.RideTrip, error) {
	return s.repo.GetRiderTrips(ctx, riderID, limit, offset)
}

func (s *logisticsService) RateRide(ctx context.Context, rideID uuid.UUID, rating int16, raterUserID uuid.UUID) error {
	if rating < 1 || rating > 5 {
		return errors.New("রেটিং ১ থেকে ৫-এর মধ্যে হতে হবে")
	}
	ride, err := s.repo.GetRideTripByID(ctx, rideID)
	if err != nil || ride == nil {
		return errors.New("রাইড খুঁজে পাওয়া যায়নি")
	}

	field := ""
	isPassengerRatingDriver := false
	if ride.RiderID == raterUserID {
		field = "rating_by_rider"
		isPassengerRatingDriver = true
	} else {
		driver, _ := s.repo.FindDriverByUserID(ctx, raterUserID)
		if driver != nil && ride.DriverID != nil && *ride.DriverID == driver.ID {
			field = "rating_by_driver"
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
	}
	return nil
}

// ── Fare Calculation ────────────────────────────────────────────────

func (s *logisticsService) calculateRideFare(vehicleType string, distKm float64) RideFareEstimate {
	var baseFare, perKmFare int64
	switch vehicleType {
	case models.RideVehicleBike:
		baseFare, perKmFare = 2500, 1200
	case models.RideVehicleCar:
		baseFare, perKmFare = 6000, 2000
	case models.RideVehiclePremium:
		baseFare, perKmFare = 10000, 3500
	default: // shuttle
		baseFare, perKmFare = 1500, 800
	}

	distanceFare := int64(distKm * float64(perKmFare))
	surgeMultiplier := 1.0

	hour := time.Now().UTC().Add(6 * time.Hour).Hour()
	if hour >= 8 && hour <= 10 || hour >= 17 && hour <= 20 {
		surgeMultiplier = 1.3
	}

	totalFare := int64(float64(baseFare+distanceFare) * surgeMultiplier)
	if totalFare < baseFare {
		totalFare = baseFare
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
