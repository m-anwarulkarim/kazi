package logistics

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

var schoolMgmtSchemaOnce sync.Once

// EnsureSchoolManagementSchema guarantees school management tables exist and seeds initial verified schools.
func EnsureSchoolManagementSchema(db *gorm.DB) {
	if db == nil {
		return
	}
	schoolMgmtSchemaOnce.Do(func() {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS school_institutions (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			name VARCHAR(180) NOT NULL,
			branch VARCHAR(120) NOT NULL DEFAULT '',
			city VARCHAR(80) NOT NULL DEFAULT 'Dhaka',
			address TEXT NOT NULL DEFAULT '',
			lat DOUBLE PRECISION NOT NULL DEFAULT 23.7808,
			lng DOUBLE PRECISION NOT NULL DEFAULT 90.4000,
			gate_contact_name VARCHAR(120) NOT NULL DEFAULT '',
			gate_contact_phone VARCHAR(40) NOT NULL DEFAULT '',
			school_code VARCHAR(32) NOT NULL UNIQUE,
			is_verified BOOLEAN NOT NULL DEFAULT true,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS school_attendance_logs (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			child_id UUID NOT NULL REFERENCES child_profiles(id) ON DELETE CASCADE,
			parent_id UUID NOT NULL,
			school_id UUID REFERENCES school_institutions(id) ON DELETE SET NULL,
			log_date DATE NOT NULL DEFAULT CURRENT_DATE,
			status VARCHAR(32) NOT NULL DEFAULT 'scheduled',
			handover_pin VARCHAR(10) NOT NULL DEFAULT '',
			handover_by VARCHAR(120) NOT NULL DEFAULT '',
			notes TEXT NOT NULL DEFAULT '',
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE (child_id, log_date)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_school_attendance_child ON school_attendance_logs(child_id, log_date DESC)`,
		`CREATE TABLE IF NOT EXISTS school_transport_passes (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			child_id UUID NOT NULL REFERENCES child_profiles(id) ON DELETE CASCADE,
			parent_id UUID NOT NULL,
			school_id UUID REFERENCES school_institutions(id) ON DELETE SET NULL,
			plan_type VARCHAR(24) NOT NULL DEFAULT 'monthly',
			monthly_fee BIGINT NOT NULL DEFAULT 450000,
			currency VARCHAR(10) NOT NULL DEFAULT 'BDT',
			status VARCHAR(24) NOT NULL DEFAULT 'active',
			valid_until TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '30 days'),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE (child_id)
		)`,
		`INSERT INTO school_institutions (name, branch, city, address, lat, lng, gate_contact_name, gate_contact_phone, school_code, is_verified)
		VALUES
			('Scholastica School', 'Uttara Senior Campus', 'Dhaka', 'Sector 1, Uttara, Dhaka', 23.8759, 90.3795, 'Md. Karim (Gate Lead)', '+8801711000101', 'SCH-UTT-01', true),
			('Mastermind English Medium School', 'Dhanmondi Campus', 'Dhaka', 'Road 14/A, Dhanmondi, Dhaka', 23.7461, 90.3742, 'Rahima Khatun (Admin)', '+8801711000102', 'MMS-DHN-02', true),
			('Viqarunnisa Noon School & College', 'Bailey Road Main', 'Dhaka', '1/A New Bailey Road, Dhaka', 23.7419, 90.4106, 'Gate Security Desk', '+8801711000103', 'VNS-BLY-03', true),
			('Domar Model Madrasa & Academy', 'Main Campus', 'Nilphamari', 'Domar Bazar Road, Nilphamari', 26.0981, 88.8384, 'Hafez Tariqul Islam', '+8801711000104', 'DMM-DMR-04', true),
			('Canary Wharf College', 'East Ferry Campus', 'London', '197 East Ferry Rd, London E14 3BA', 51.4956, -0.0142, 'Sarah Jenkins (Safeguarding)', '+442079871234', 'CWC-LDN-05', true)
		ON CONFLICT (school_code) DO NOTHING`,
	}
	for _, s := range stmts {
		_ = db.Exec(s).Error
	}
	})
}

type SchoolInstitutionDTO struct {
	ID               uuid.UUID `json:"id"`
	Name             string    `json:"name"`
	Branch           string    `json:"branch"`
	City             string    `json:"city"`
	Address          string    `json:"address"`
	Lat              float64   `json:"lat"`
	Lng              float64   `json:"lng"`
	GateContactName  string    `json:"gate_contact_name"`
	GateContactPhone string    `json:"gate_contact_phone"`
	SchoolCode       string    `json:"school_code"`
	IsVerified       bool      `json:"is_verified"`
}

type SchoolAttendanceDTO struct {
	ID          uuid.UUID  `json:"id"`
	ChildID     uuid.UUID  `json:"child_id"`
	SchoolID    *uuid.UUID `json:"school_id,omitempty"`
	LogDate     string     `json:"log_date"`
	Status      string     `json:"status"`
	HandoverPIN string     `json:"handover_pin"`
	HandoverBy  string     `json:"handover_by"`
	Notes       string     `json:"notes"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type SchoolTransportPassDTO struct {
	ID         uuid.UUID  `json:"id"`
	ChildID    uuid.UUID  `json:"child_id"`
	SchoolID   *uuid.UUID `json:"school_id,omitempty"`
	PlanType   string     `json:"plan_type"`
	MonthlyFee int64      `json:"monthly_fee"`
	Currency   string     `json:"currency"`
	Status     string     `json:"status"`
	ValidUntil time.Time  `json:"valid_until"`
}

func generate4DigitPIN() string {
	n, err := rand.Int(rand.Reader, big.NewInt(9000))
	if err != nil {
		return "4829"
	}
	return fmt.Sprintf("%04d", 1000+n.Int64())
}

func (h *LogisticsHandler) ListSchoolInstitutions(w http.ResponseWriter, r *http.Request) {
	svc, ok := h.service.(*logisticsService)
	if !ok || svc.db == nil {
		response.Error(w, http.StatusInternalServerError, "Database unavailable")
		return
	}
	EnsureSchoolManagementSchema(svc.db)
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	schools := make([]SchoolInstitutionDTO, 0)
	if q != "" {
		like := "%" + q + "%"
		_ = svc.db.WithContext(r.Context()).Raw(`
			SELECT id, name, branch, city, address, lat, lng, gate_contact_name, gate_contact_phone, school_code, is_verified
			FROM school_institutions
			WHERE name ILIKE ? OR branch ILIKE ? OR city ILIKE ? OR school_code ILIKE ?
			ORDER BY is_verified DESC, name ASC LIMIT 50
		`, like, like, like, like).Scan(&schools).Error
	} else {
		_ = svc.db.WithContext(r.Context()).Raw(`
			SELECT id, name, branch, city, address, lat, lng, gate_contact_name, gate_contact_phone, school_code, is_verified
			FROM school_institutions
			ORDER BY is_verified DESC, city ASC, name ASC LIMIT 50
		`).Scan(&schools).Error
	}
	response.Success(w, http.StatusOK, "Verified schools list", schools)
}

func (h *LogisticsHandler) CreateSchoolInstitution(w http.ResponseWriter, r *http.Request) {
	if middleware.GetUserID(r) == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	svc, ok := h.service.(*logisticsService)
	if !ok || svc.db == nil {
		response.Error(w, http.StatusInternalServerError, "Database unavailable")
		return
	}
	EnsureSchoolManagementSchema(svc.db)

	var req struct {
		Name             string  `json:"name"`
		Branch           string  `json:"branch"`
		City             string  `json:"city"`
		Address          string  `json:"address"`
		Lat              float64 `json:"lat"`
		Lng              float64 `json:"lng"`
		GateContactName  string  `json:"gate_contact_name"`
		GateContactPhone string  `json:"gate_contact_phone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "School name is required")
		return
	}
	code := "SCH-" + strings.ToUpper(uuid.New().String()[:6])
	city := strings.TrimSpace(req.City)
	if city == "" {
		city = "Dhaka"
	}
	var created SchoolInstitutionDTO
	if err := svc.db.WithContext(r.Context()).Raw(`
		INSERT INTO school_institutions (name, branch, city, address, lat, lng, gate_contact_name, gate_contact_phone, school_code, is_verified)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, false)
		RETURNING id, name, branch, city, address, lat, lng, gate_contact_name, gate_contact_phone, school_code, is_verified
	`, strings.TrimSpace(req.Name), strings.TrimSpace(req.Branch), city, strings.TrimSpace(req.Address),
		req.Lat, req.Lng, strings.TrimSpace(req.GateContactName), strings.TrimSpace(req.GateContactPhone), code).Scan(&created).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "School registered", created)
}

func (h *LogisticsHandler) GetKidsSchoolOverview(w http.ResponseWriter, r *http.Request) {
	parentID := middleware.GetUserID(r)
	if parentID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	svc, ok := h.service.(*logisticsService)
	if !ok || svc.db == nil {
		response.Error(w, http.StatusInternalServerError, "Database unavailable")
		return
	}
	EnsureSchoolManagementSchema(svc.db)
	ctx := r.Context()

	childID, err := uuid.Parse(strings.TrimSpace(r.URL.Query().Get("child_id")))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Valid child_id is required")
		return
	}

	// Verify parent owns this child
	var childCheck struct {
		ID         uuid.UUID `gorm:"column:id"`
		SchoolName string    `gorm:"column:school_or_institution_name"`
	}
	if err := svc.db.WithContext(ctx).Raw(`
		SELECT id, school_or_institution_name FROM child_profiles WHERE id = ? AND parent_id = ? LIMIT 1
	`, childID, parentID).Scan(&childCheck).Error; err != nil || childCheck.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Child profile not found")
		return
	}

	// Ensure today's attendance row exists with a fresh 4-digit handover PIN
	today := time.Now().Format("2006-01-02")
	_ = svc.db.WithContext(ctx).Exec(`
		INSERT INTO school_attendance_logs (child_id, parent_id, log_date, status, handover_pin)
		VALUES (?, ?, ?::date, 'scheduled', ?)
		ON CONFLICT (child_id, log_date) DO NOTHING
	`, childID, parentID, today, generate4DigitPIN()).Error

	var todayLog SchoolAttendanceDTO
	_ = svc.db.WithContext(ctx).Raw(`
		SELECT id, child_id, school_id, to_char(log_date, 'YYYY-MM-DD') AS log_date, status, handover_pin, handover_by, notes, updated_at
		FROM school_attendance_logs WHERE child_id = ? AND log_date = ?::date LIMIT 1
	`, childID, today).Scan(&todayLog).Error

	history := make([]SchoolAttendanceDTO, 0)
	_ = svc.db.WithContext(ctx).Raw(`
		SELECT id, child_id, school_id, to_char(log_date, 'YYYY-MM-DD') AS log_date, status, handover_pin, handover_by, notes, updated_at
		FROM school_attendance_logs WHERE child_id = ?
		ORDER BY log_date DESC LIMIT 14
	`, childID).Scan(&history).Error

	var pass SchoolTransportPassDTO
	var passPtr *SchoolTransportPassDTO
	if res := svc.db.WithContext(ctx).Raw(`
		SELECT id, child_id, school_id, plan_type, monthly_fee, currency, status, valid_until
		FROM school_transport_passes WHERE child_id = ? LIMIT 1
	`, childID).Scan(&pass); res.Error == nil && res.RowsAffected > 0 && pass.ID != uuid.Nil {
		passPtr = &pass
	}

	var matchedSchool SchoolInstitutionDTO
	var schoolPtr *SchoolInstitutionDTO
	if childCheck.SchoolName != "" {
		if res := svc.db.WithContext(ctx).Raw(`
			SELECT id, name, branch, city, address, lat, lng, gate_contact_name, gate_contact_phone, school_code, is_verified
			FROM school_institutions WHERE name ILIKE ? LIMIT 1
		`, "%"+childCheck.SchoolName+"%").Scan(&matchedSchool); res.Error == nil && res.RowsAffected > 0 && matchedSchool.ID != uuid.Nil {
			schoolPtr = &matchedSchool
		}
	}

	response.Success(w, http.StatusOK, "School overview", map[string]any{
		"today_attendance": todayLog,
		"history":          history,
		"transport_pass":   passPtr,
		"matched_school":   schoolPtr,
	})
}

func (h *LogisticsHandler) ToggleChildAbsentToday(w http.ResponseWriter, r *http.Request) {
	parentID := middleware.GetUserID(r)
	if parentID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	svc, ok := h.service.(*logisticsService)
	if !ok || svc.db == nil {
		response.Error(w, http.StatusInternalServerError, "Database unavailable")
		return
	}
	EnsureSchoolManagementSchema(svc.db)

	var req struct {
		ChildID string `json:"child_id"`
		Absent  bool   `json:"absent"`
		Notes   string `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}
	childID, err := uuid.Parse(req.ChildID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid child_id")
		return
	}
	status := "scheduled"
	if req.Absent {
		status = "absent"
	}
	today := time.Now().Format("2006-01-02")
	var updated SchoolAttendanceDTO
	if err := svc.db.WithContext(r.Context()).Raw(`
		INSERT INTO school_attendance_logs (child_id, parent_id, log_date, status, handover_pin, notes)
		VALUES (?, ?, ?::date, ?, ?, ?)
		ON CONFLICT (child_id, log_date) DO UPDATE SET
			status = EXCLUDED.status,
			notes = EXCLUDED.notes,
			updated_at = NOW()
		RETURNING id, child_id, school_id, to_char(log_date, 'YYYY-MM-DD') AS log_date, status, handover_pin, handover_by, notes, updated_at
	`, childID, parentID, today, status, generate4DigitPIN(), strings.TrimSpace(req.Notes)).Scan(&updated).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Attendance updated", updated)
}

func (h *LogisticsHandler) RecordSchoolCheckin(w http.ResponseWriter, r *http.Request) {
	parentID := middleware.GetUserID(r)
	if parentID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	svc, ok := h.service.(*logisticsService)
	if !ok || svc.db == nil {
		response.Error(w, http.StatusInternalServerError, "Database unavailable")
		return
	}
	EnsureSchoolManagementSchema(svc.db)

	var req struct {
		ChildID    string `json:"child_id"`
		Status     string `json:"status"` // picked_up | arrived_school | departed_school | dropped_home
		HandoverBy string `json:"handover_by"`
		Notes      string `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}
	childID, err := uuid.Parse(req.ChildID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid child_id")
		return
	}
	validStatuses := map[string]bool{
		"scheduled": true, "picked_up": true, "arrived_school": true,
		"departed_school": true, "dropped_home": true, "absent": true,
	}
	if !validStatuses[req.Status] {
		response.Error(w, http.StatusBadRequest, "Invalid status")
		return
	}
	today := time.Now().Format("2006-01-02")
	var updated SchoolAttendanceDTO
	if err := svc.db.WithContext(r.Context()).Raw(`
		INSERT INTO school_attendance_logs (child_id, parent_id, log_date, status, handover_pin, handover_by, notes)
		VALUES (?, ?, ?::date, ?, ?, ?, ?)
		ON CONFLICT (child_id, log_date) DO UPDATE SET
			status = EXCLUDED.status,
			handover_by = COALESCE(NULLIF(EXCLUDED.handover_by, ''), school_attendance_logs.handover_by),
			notes = COALESCE(NULLIF(EXCLUDED.notes, ''), school_attendance_logs.notes),
			updated_at = NOW()
		RETURNING id, child_id, school_id, to_char(log_date, 'YYYY-MM-DD') AS log_date, status, handover_pin, handover_by, notes, updated_at
	`, childID, parentID, today, req.Status, generate4DigitPIN(), strings.TrimSpace(req.HandoverBy), strings.TrimSpace(req.Notes)).Scan(&updated).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "School check-in recorded", updated)
}

func (h *LogisticsHandler) UpsertSchoolTransportPass(w http.ResponseWriter, r *http.Request) {
	parentID := middleware.GetUserID(r)
	if parentID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	svc, ok := h.service.(*logisticsService)
	if !ok || svc.db == nil {
		response.Error(w, http.StatusInternalServerError, "Database unavailable")
		return
	}
	EnsureSchoolManagementSchema(svc.db)

	var req struct {
		ChildID  string `json:"child_id"`
		SchoolID string `json:"school_id"`
		PlanType string `json:"plan_type"` // weekly | monthly | term
		Currency string `json:"currency"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}
	childID, err := uuid.Parse(req.ChildID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid child_id")
		return
	}
	var schoolID *uuid.UUID
	if sid, err := uuid.Parse(strings.TrimSpace(req.SchoolID)); err == nil {
		schoolID = &sid
	}

	plan := strings.ToLower(strings.TrimSpace(req.PlanType))
	var fee int64
	var days int
	switch plan {
	case "weekly":
		fee = 125000 // BDT 1,250
		days = 7
	case "term":
		fee = 1200000 // BDT 12,000
		days = 90
	default:
		plan = "monthly"
		fee = 450000 // BDT 4,500
		days = 30
	}
	cur := strings.ToUpper(strings.TrimSpace(req.Currency))
	if cur == "" {
		cur = "BDT"
	}
	validUntil := time.Now().AddDate(0, 0, days)

	var pass SchoolTransportPassDTO
	if err := svc.db.WithContext(r.Context()).Raw(`
		INSERT INTO school_transport_passes (child_id, parent_id, school_id, plan_type, monthly_fee, currency, status, valid_until)
		VALUES (?, ?, ?, ?, ?, ?, 'active', ?)
		ON CONFLICT (child_id) DO UPDATE SET
			school_id = COALESCE(EXCLUDED.school_id, school_transport_passes.school_id),
			plan_type = EXCLUDED.plan_type,
			monthly_fee = EXCLUDED.monthly_fee,
			currency = EXCLUDED.currency,
			status = 'active',
			valid_until = EXCLUDED.valid_until,
			updated_at = NOW()
		RETURNING id, child_id, school_id, plan_type, monthly_fee, currency, status, valid_until
	`, childID, parentID, schoolID, plan, fee, cur, validUntil).Scan(&pass).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "School transport pass activated", pass)
}
