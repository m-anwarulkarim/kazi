package logistics

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
	"gorm.io/gorm"
)

const (
	workingZoneMinRadiusM  = 500
	workingZoneMaxRadiusM  = 10000
	workingZoneDefaultM    = 2000
	bangladeshLatMin       = 20.5
	bangladeshLatMax       = 26.7
	bangladeshLngMin       = 88.0
	bangladeshLngMax       = 92.7
)

// ── DTOs ──────────────────────────────────────────────────────────────────────

type SetWorkingZoneRequest struct {
	Lat      float64 `json:"lat"      validate:"required"`
	Lng      float64 `json:"lng"      validate:"required"`
	RadiusM  int     `json:"radius_m"`
	ZoneName string  `json:"zone_name" validate:"max=120"`
}

type WorkingZoneResponse struct {
	HasZone  bool       `json:"has_zone"`
	Lat      *float64   `json:"lat,omitempty"`
	Lng      *float64   `json:"lng,omitempty"`
	RadiusM  *int       `json:"radius_m,omitempty"`
	ZoneName *string    `json:"zone_name,omitempty"`
	SetAt    *time.Time `json:"set_at,omitempty"`
}

// ── Service interface ─────────────────────────────────────────────────────────

type WorkingZoneService interface {
	GetWorkingZone(ctx context.Context, driverID uuid.UUID) (*WorkingZoneResponse, error)
	SetWorkingZone(ctx context.Context, driverID uuid.UUID, req SetWorkingZoneRequest) (*WorkingZoneResponse, error)
	ClearWorkingZone(ctx context.Context, driverID uuid.UUID) error
}

// ── Service implementation ────────────────────────────────────────────────────

type workingZoneService struct {
	db *gorm.DB
}

func NewWorkingZoneService(db *gorm.DB) WorkingZoneService {
	return &workingZoneService{db: db}
}

type workingZoneRow struct {
	BaseLat       *float64   `gorm:"column:base_lat"`
	BaseLng       *float64   `gorm:"column:base_lng"`
	BaseRadiusM   *int       `gorm:"column:base_radius_m"`
	BaseZoneName  *string    `gorm:"column:base_zone_name"`
	BaseZoneSetAt *time.Time `gorm:"column:base_zone_set_at"`
}

func (s *workingZoneService) GetWorkingZone(ctx context.Context, driverID uuid.UUID) (*WorkingZoneResponse, error) {
	var row workingZoneRow
	if err := s.db.WithContext(ctx).Raw(
		`SELECT base_lat, base_lng, base_radius_m, base_zone_name, base_zone_set_at
		 FROM drivers WHERE id = ? AND deleted_at IS NULL LIMIT 1`, driverID,
	).Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.BaseLat == nil {
		return &WorkingZoneResponse{HasZone: false}, nil
	}
	return &WorkingZoneResponse{
		HasZone:  true,
		Lat:      row.BaseLat,
		Lng:      row.BaseLng,
		RadiusM:  row.BaseRadiusM,
		ZoneName: row.BaseZoneName,
		SetAt:    row.BaseZoneSetAt,
	}, nil
}

func (s *workingZoneService) SetWorkingZone(ctx context.Context, driverID uuid.UUID, req SetWorkingZoneRequest) (*WorkingZoneResponse, error) {
	if req.Lat < bangladeshLatMin || req.Lat > bangladeshLatMax ||
		req.Lng < bangladeshLngMin || req.Lng > bangladeshLngMax {
		return nil, newRideError(http.StatusUnprocessableEntity,
			"লোকেশন বাংলাদেশের বাইরে — অনুগ্রহ করে বাংলাদেশের মধ্যের একটি স্থান বেছে নিন",
			"Location is outside Bangladesh — please choose a location within Bangladesh")
	}
	r := req.RadiusM
	if r < workingZoneMinRadiusM || r > workingZoneMaxRadiusM {
		r = workingZoneDefaultM
	}
	now := time.Now().UTC()
	if err := s.db.WithContext(ctx).Exec(
		`UPDATE drivers SET base_lat = ?, base_lng = ?, base_radius_m = ?, base_zone_name = ?, base_zone_set_at = ?
		 WHERE id = ? AND deleted_at IS NULL`,
		req.Lat, req.Lng, r, nullableString(req.ZoneName), now, driverID,
	).Error; err != nil {
		return nil, err
	}
	return &WorkingZoneResponse{
		HasZone:  true,
		Lat:      &req.Lat,
		Lng:      &req.Lng,
		RadiusM:  &r,
		ZoneName: nullableString(req.ZoneName),
		SetAt:    &now,
	}, nil
}

func (s *workingZoneService) ClearWorkingZone(ctx context.Context, driverID uuid.UUID) error {
	return s.db.WithContext(ctx).Exec(
		`UPDATE drivers SET base_lat = NULL, base_lng = NULL, base_radius_m = NULL, base_zone_name = NULL, base_zone_set_at = NULL
		 WHERE id = ? AND deleted_at IS NULL`, driverID,
	).Error
}

func nullableString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// ── Handlers ──────────────────────────────────────────────────────────────────

func (h *LogisticsHandler) workingZoneService(w http.ResponseWriter) (WorkingZoneService, bool) {
	wz, ok := h.service.(WorkingZoneService)
	if !ok {
		response.Error(w, http.StatusNotImplemented, "Working zone service unavailable")
	}
	return wz, ok
}

// GetWorkingZone returns the rider's saved working zone.
func (h *LogisticsHandler) GetWorkingZone(w http.ResponseWriter, r *http.Request) {
	wz, ok := h.workingZoneService(w)
	if !ok {
		return
	}
	driverID, ok := h.riderForRequest(w, r)
	if !ok {
		return
	}
	zone, err := wz.GetWorkingZone(r.Context(), driverID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Working zone", zone)
}

// SetWorkingZone saves or updates the rider's working zone.
func (h *LogisticsHandler) SetWorkingZone(w http.ResponseWriter, r *http.Request) {
	wz, ok := h.workingZoneService(w)
	if !ok {
		return
	}
	driverID, ok := h.riderForRequest(w, r)
	if !ok {
		return
	}
	var req SetWorkingZoneRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	zone, err := wz.SetWorkingZone(r.Context(), driverID, req)
	if err != nil {
		response.Error(w, statusFromError(err, http.StatusInternalServerError), err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Working zone saved", zone)
}

// ClearWorkingZone removes the rider's saved working zone.
func (h *LogisticsHandler) ClearWorkingZone(w http.ResponseWriter, r *http.Request) {
	wz, ok := h.workingZoneService(w)
	if !ok {
		return
	}
	driverID, ok := h.riderForRequest(w, r)
	if !ok {
		return
	}
	if err := wz.ClearWorkingZone(r.Context(), driverID); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Working zone cleared", nil)
}
