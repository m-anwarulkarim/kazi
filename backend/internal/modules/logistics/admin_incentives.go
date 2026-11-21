package logistics

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// ── Admin Incentive DTOs ──────────────────────────────────────────────────────

type AdminIncentiveRuleDTO struct {
	ID            uuid.UUID  `json:"id"`
	Name          string     `json:"name"`
	Description   *string    `json:"description,omitempty"`
	CityID        *uuid.UUID `json:"city_id,omitempty"`
	CityName      *string    `json:"city_name,omitempty"`
	IncentiveType string     `json:"incentive_type"`
	TargetValue   int        `json:"target_value"`
	BonusAmount   int64      `json:"bonus_amount"`
	Currency      string     `json:"currency"`
	Period        string     `json:"period"`
	PeakStartHour *int16     `json:"peak_start_hour,omitempty"`
	PeakEndHour   *int16     `json:"peak_end_hour,omitempty"`
	MinRating     *float64   `json:"min_rating,omitempty"`
	ZoneID        *uuid.UUID `json:"zone_id,omitempty"`
	IsActive      bool       `json:"is_active"`
	StartsAt      *time.Time `json:"starts_at,omitempty"`
	EndsAt        *time.Time `json:"ends_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	// Real-time Aggregated Stats
	ParticipantsCount int   `json:"participants_count"`
	CompletedCount    int   `json:"completed_count"`
	ClaimedCount      int   `json:"claimed_count"`
	TotalBonusPaid    int64 `json:"total_bonus_paid"`
}

type AdminIncentivesOverviewResponse struct {
	Rules []AdminIncentiveRuleDTO `json:"rules"`
	KPIs  AdminIncentiveKPIs      `json:"kpis"`
}

type AdminIncentiveKPIs struct {
	ActiveCampaigns           int   `json:"active_campaigns"`
	TotalRidersParticipating  int   `json:"total_riders_participating"`
	TotalQuestsCompleted      int   `json:"total_quests_completed"`
	TotalBonusPaid            int64 `json:"total_bonus_paid"`
}

type CreateIncentiveRuleRequest struct {
	Name          string     `json:"name"`
	Description   *string    `json:"description,omitempty"`
	CityID        *uuid.UUID `json:"city_id,omitempty"`
	IncentiveType string     `json:"incentive_type"`
	TargetValue   int        `json:"target_value"`
	BonusAmount   int64      `json:"bonus_amount"`
	Currency      string     `json:"currency,omitempty"`
	Period        string     `json:"period"`
	PeakStartHour *int16     `json:"peak_start_hour,omitempty"`
	PeakEndHour   *int16     `json:"peak_end_hour,omitempty"`
	MinRating     *float64   `json:"min_rating,omitempty"`
	ZoneID        *uuid.UUID `json:"zone_id,omitempty"`
	IsActive      *bool      `json:"is_active,omitempty"`
	StartsAt      *time.Time `json:"starts_at,omitempty"`
	EndsAt        *time.Time `json:"ends_at,omitempty"`
}

type UpdateIncentiveRuleRequest struct {
	Name          *string    `json:"name,omitempty"`
	Description   *string    `json:"description,omitempty"`
	CityID        *uuid.UUID `json:"city_id,omitempty"`
	IncentiveType *string    `json:"incentive_type,omitempty"`
	TargetValue   *int       `json:"target_value,omitempty"`
	BonusAmount   *int64     `json:"bonus_amount,omitempty"`
	Period        *string    `json:"period,omitempty"`
	PeakStartHour *int16     `json:"peak_start_hour,omitempty"`
	PeakEndHour   *int16     `json:"peak_end_hour,omitempty"`
	MinRating     *float64   `json:"min_rating,omitempty"`
	ZoneID        *uuid.UUID `json:"zone_id,omitempty"`
	IsActive      *bool      `json:"is_active,omitempty"`
	StartsAt      *time.Time `json:"starts_at,omitempty"`
	EndsAt        *time.Time `json:"ends_at,omitempty"`
}

type IncentiveParticipantDTO struct {
	ID           uuid.UUID  `json:"id"`
	DriverID     uuid.UUID  `json:"driver_id"`
	DriverName   string     `json:"driver_name"`
	DriverPhone  string     `json:"driver_phone"`
	VehicleType  string     `json:"vehicle_type"`
	PeriodDate   string     `json:"period_date"`
	CurrentValue int        `json:"current_value"`
	TargetValue  int        `json:"target_value"`
	ProgressPct  int        `json:"progress_pct"`
	IsCompleted  bool       `json:"is_completed"`
	BonusPaid    bool       `json:"bonus_paid"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

// ── Handlers ──────────────────────────────────────────────────────────────────

// AdminGetIncentives returns all rules with aggregated participation stats & overall KPIs.
func (h *LogisticsHandler) AdminGetIncentives(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var rules []models.DriverIncentiveRule
	if err := h.service.(*logisticsService).db.WithContext(ctx).
		Order("is_active DESC, created_at DESC").
		Find(&rules).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch incentive rules: "+err.Error())
		return
	}

	// Fetch per-rule aggregate stats
	type RuleStat struct {
		RuleID       uuid.UUID `gorm:"column:rule_id"`
		Participants int       `gorm:"column:participants"`
		Completed    int       `gorm:"column:completed"`
		Claimed      int       `gorm:"column:claimed"`
		TotalPaid    int64     `gorm:"column:total_paid"`
	}

	var stats []RuleStat
	_ = h.service.(*logisticsService).db.WithContext(ctx).Raw(`
		SELECT 
			p.rule_id,
			COUNT(DISTINCT p.driver_id) AS participants,
			COUNT(CASE WHEN p.is_completed THEN 1 END) AS completed,
			COUNT(CASE WHEN p.bonus_paid THEN 1 END) AS claimed,
			COALESCE(SUM(CASE WHEN p.bonus_paid THEN r.bonus_amount ELSE 0 END), 0) AS total_paid
		FROM driver_incentive_progress p
		JOIN driver_incentive_rules r ON p.rule_id = r.id
		GROUP BY p.rule_id
	`).Scan(&stats)

	statMap := make(map[uuid.UUID]RuleStat, len(stats))
	for _, s := range stats {
		statMap[s.RuleID] = s
	}

	// Fetch city names
	var cities []models.City
	_ = h.service.(*logisticsService).db.WithContext(ctx).Select("id, name").Find(&cities)
	cityMap := make(map[uuid.UUID]string, len(cities))
	for _, c := range cities {
		cityMap[c.ID] = c.Name
	}

	dtos := make([]AdminIncentiveRuleDTO, 0, len(rules))
	for _, r := range rules {
		dto := AdminIncentiveRuleDTO{
			ID:            r.ID,
			Name:          r.Name,
			Description:   r.Description,
			CityID:        r.CityID,
			IncentiveType: r.IncentiveType,
			TargetValue:   r.TargetValue,
			BonusAmount:   r.BonusAmount,
			Currency:      r.Currency,
			Period:        r.Period,
			PeakStartHour: r.PeakStartHour,
			PeakEndHour:   r.PeakEndHour,
			MinRating:     r.MinRating,
			ZoneID:        r.ZoneID,
			IsActive:      r.IsActive,
			StartsAt:      r.StartsAt,
			EndsAt:        r.EndsAt,
			CreatedAt:     r.CreatedAt,
			UpdatedAt:     r.UpdatedAt,
		}
		if r.CityID != nil {
			if name, ok := cityMap[*r.CityID]; ok {
				dto.CityName = &name
			}
		}
		if s, ok := statMap[r.ID]; ok {
			dto.ParticipantsCount = s.Participants
			dto.CompletedCount = s.Completed
			dto.ClaimedCount = s.Claimed
			dto.TotalBonusPaid = s.TotalPaid
		}
		dtos = append(dtos, dto)
	}

	// Compute overall KPIs
	var kpis AdminIncentiveKPIs
	for _, r := range rules {
		if r.IsActive {
			kpis.ActiveCampaigns++
		}
	}
	_ = h.service.(*logisticsService).db.WithContext(ctx).Raw(`
		SELECT 
			COUNT(DISTINCT driver_id) AS total_riders_participating,
			COUNT(CASE WHEN is_completed THEN 1 END) AS total_quests_completed
		FROM driver_incentive_progress
	`).Row().Scan(&kpis.TotalRidersParticipating, &kpis.TotalQuestsCompleted)

	_ = h.service.(*logisticsService).db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(r.bonus_amount), 0)
		FROM driver_incentive_progress p
		JOIN driver_incentive_rules r ON p.rule_id = r.id
		WHERE p.bonus_paid = true
	`).Row().Scan(&kpis.TotalBonusPaid)

	response.Success(w, http.StatusOK, "Incentive rules retrieved", AdminIncentivesOverviewResponse{
		Rules: dtos,
		KPIs:  kpis,
	})
}

// AdminCreateIncentive creates a new challenge/rule.
func (h *LogisticsHandler) AdminCreateIncentive(w http.ResponseWriter, r *http.Request) {
	var req CreateIncentiveRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "Incentive name is required | ইনসেন্টিভের নাম আবশ্যক")
		return
	}
	if req.TargetValue <= 0 {
		response.Error(w, http.StatusBadRequest, "Target value must be greater than 0 | লক্ষ্যমাত্রা ০ এর বেশি হতে হবে")
		return
	}
	if req.BonusAmount <= 0 {
		response.Error(w, http.StatusBadRequest, "Bonus amount must be greater than 0 | বোনাসের পরিমাণ ০ এর বেশি হতে হবে")
		return
	}

	validTypes := map[string]bool{
		models.IncentiveDeliveryCount:  true,
		models.IncentiveEarningsTarget: true,
		models.IncentiveStreak:         true,
		models.IncentivePeakHour:       true,
		models.IncentiveReferral:       true,
		models.IncentiveRatingBonus:    true,
		models.IncentiveZoneBonus:      true,
	}
	if !validTypes[req.IncentiveType] {
		response.Error(w, http.StatusBadRequest, "Invalid incentive type | সঠিক ইনসেন্টিভের ধরন নির্বাচন করুন")
		return
	}

	validPeriods := map[string]bool{
		models.PeriodDaily:   true,
		models.PeriodWeekly:  true,
		models.PeriodMonthly: true,
	}
	if !validPeriods[req.Period] {
		req.Period = models.PeriodDaily
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	curr := "BDT"
	if req.Currency != "" {
		curr = req.Currency
	}

	rule := models.DriverIncentiveRule{
		ID:            uuid.New(),
		Name:          strings.TrimSpace(req.Name),
		Description:   req.Description,
		CityID:        req.CityID,
		IncentiveType: req.IncentiveType,
		TargetValue:   req.TargetValue,
		BonusAmount:   req.BonusAmount,
		Currency:      curr,
		Period:        req.Period,
		PeakStartHour: req.PeakStartHour,
		PeakEndHour:   req.PeakEndHour,
		MinRating:     req.MinRating,
		ZoneID:        req.ZoneID,
		IsActive:      isActive,
		StartsAt:      req.StartsAt,
		EndsAt:        req.EndsAt,
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
	}

	if err := h.service.(*logisticsService).db.WithContext(r.Context()).Create(&rule).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create incentive rule: "+err.Error())
		return
	}

	response.Success(w, http.StatusCreated, "Incentive rule created successfully | নতুন ইনসেন্টিভ সফলভাবে তৈরি হয়েছে", rule)
}

// AdminUpdateIncentive updates an existing rule.
func (h *LogisticsHandler) AdminUpdateIncentive(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid rule ID")
		return
	}

	var req UpdateIncentiveRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	db := h.service.(*logisticsService).db.WithContext(r.Context())
	var rule models.DriverIncentiveRule
	if err := db.First(&rule, "id = ?", id).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Incentive rule not found")
		return
	}

	updates := map[string]interface{}{
		"updated_at": time.Now().UTC(),
	}
	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		updates["name"] = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		updates["description"] = req.Description
	}
	if req.CityID != nil {
		updates["city_id"] = req.CityID
	}
	if req.IncentiveType != nil {
		updates["incentive_type"] = *req.IncentiveType
	}
	if req.TargetValue != nil && *req.TargetValue > 0 {
		updates["target_value"] = *req.TargetValue
	}
	if req.BonusAmount != nil && *req.BonusAmount > 0 {
		updates["bonus_amount"] = *req.BonusAmount
	}
	if req.Period != nil {
		updates["period"] = *req.Period
	}
	if req.PeakStartHour != nil {
		updates["peak_start_hour"] = req.PeakStartHour
	}
	if req.PeakEndHour != nil {
		updates["peak_end_hour"] = req.PeakEndHour
	}
	if req.MinRating != nil {
		updates["min_rating"] = req.MinRating
	}
	if req.ZoneID != nil {
		updates["zone_id"] = req.ZoneID
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if req.StartsAt != nil {
		updates["starts_at"] = req.StartsAt
	}
	if req.EndsAt != nil {
		updates["ends_at"] = req.EndsAt
	}

	if err := db.Model(&rule).Updates(updates).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update incentive rule: "+err.Error())
		return
	}

	_ = db.First(&rule, "id = ?", id)
	response.Success(w, http.StatusOK, "Incentive rule updated successfully | ইনসেন্টিভ তথ্য সফলভাবে আপডেট হয়েছে", rule)
}

// AdminToggleIncentive switches is_active status between true and false.
func (h *LogisticsHandler) AdminToggleIncentive(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid rule ID")
		return
	}

	db := h.service.(*logisticsService).db.WithContext(r.Context())
	var rule models.DriverIncentiveRule
	if err := db.First(&rule, "id = ?", id).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Incentive rule not found")
		return
	}

	newStatus := !rule.IsActive
	if err := db.Model(&rule).Update("is_active", newStatus).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to toggle status")
		return
	}

	msg := "Incentive activated | ইনসেন্টিভ সক্রিয় করা হয়েছে"
	if !newStatus {
		msg = "Incentive paused | ইনসেন্টিভ স্থগিত করা হয়েছে"
	}
	response.Success(w, http.StatusOK, msg, map[string]interface{}{
		"id":        rule.ID,
		"is_active": newStatus,
	})
}

// AdminDeleteIncentive removes a rule.
func (h *LogisticsHandler) AdminDeleteIncentive(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid rule ID")
		return
	}

	db := h.service.(*logisticsService).db.WithContext(r.Context())
	if err := db.Delete(&models.DriverIncentiveRule{}, "id = ?", id).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete rule: "+err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Incentive rule deleted successfully | ইনসেন্টিভ রুল সফলভাবে মুছে ফেলা হয়েছে", nil)
}

// AdminGetIncentiveParticipants lists riders pursuing or having completed this challenge.
func (h *LogisticsHandler) AdminGetIncentiveParticipants(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid rule ID")
		return
	}

	ctx := r.Context()
	db := h.service.(*logisticsService).db.WithContext(ctx)

	type Row struct {
		ID           uuid.UUID  `gorm:"column:id"`
		DriverID     uuid.UUID  `gorm:"column:driver_id"`
		DriverName   string     `gorm:"column:driver_name"`
		DriverPhone  string     `gorm:"column:driver_phone"`
		VehicleType  string     `gorm:"column:vehicle_type"`
		PeriodDate   time.Time  `gorm:"column:period_date"`
		CurrentValue int        `gorm:"column:current_value"`
		TargetValue  int        `gorm:"column:target_value"`
		IsCompleted  bool       `gorm:"column:is_completed"`
		BonusPaid    bool       `gorm:"column:bonus_paid"`
		CompletedAt  *time.Time `gorm:"column:completed_at"`
		CreatedAt    time.Time  `gorm:"column:created_at"`
	}

	var rows []Row
	err = db.Raw(`
		SELECT 
			p.id,
			p.driver_id,
			COALESCE(u.full_name, 'Rider') AS driver_name,
			COALESCE(u.phone, '') AS driver_phone,
			COALESCE(d.vehicle_type, 'motorcycle') AS vehicle_type,
			p.period_date,
			p.current_value,
			p.target_value,
			p.is_completed,
			p.bonus_paid,
			p.completed_at,
			p.created_at
		FROM driver_incentive_progress p
		JOIN drivers d ON p.driver_id = d.id
		JOIN users u ON d.user_id = u.id
		WHERE p.rule_id = ?
		ORDER BY p.is_completed DESC, p.current_value DESC, p.created_at DESC
		LIMIT 100
	`, id).Scan(&rows).Error

	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load participants: "+err.Error())
		return
	}

	participants := make([]IncentiveParticipantDTO, 0, len(rows))
	for _, row := range rows {
		pct := 0
		if row.TargetValue > 0 {
			pct = (row.CurrentValue * 100) / row.TargetValue
			if pct > 100 {
				pct = 100
			}
		}
		participants = append(participants, IncentiveParticipantDTO{
			ID:           row.ID,
			DriverID:     row.DriverID,
			DriverName:   row.DriverName,
			DriverPhone:  row.DriverPhone,
			VehicleType:  row.VehicleType,
			PeriodDate:   row.PeriodDate.Format("2006-01-02"),
			CurrentValue: row.CurrentValue,
			TargetValue:  row.TargetValue,
			ProgressPct:  pct,
			IsCompleted:  row.IsCompleted,
			BonusPaid:    row.BonusPaid,
			CompletedAt:  row.CompletedAt,
			CreatedAt:    row.CreatedAt,
		})
	}

	response.Success(w, http.StatusOK, "Incentive participants retrieved", participants)
}
