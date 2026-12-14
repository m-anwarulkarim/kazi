package logistics

import (
	"sync"
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
	"gorm.io/gorm"
)

const (
	workingZoneMinRadiusM = 500
	workingZoneMaxRadiusM = 50000
	workingZoneDefaultM   = 2000
	earthLatMin           = -90.0
	earthLatMax           = 90.0
	earthLngMin           = -180.0
	earthLngMax           = 180.0
)

// ── DTOs ──────────────────────────────────────────────────────────────────────

type SetWorkingZoneRequest struct {
	Lat           float64 `json:"lat"      validate:"required"`
	Lng           float64 `json:"lng"      validate:"required"`
	RadiusM       int     `json:"radius_m"`
	ZoneName      string  `json:"zone_name" validate:"max=120"`
	IsPharmacy247 *bool   `json:"is_pharmacy_24_7,omitempty"`
}

type WorkingZoneResponse struct {
	HasZone       bool       `json:"has_zone"`
	Lat           *float64   `json:"lat,omitempty"`
	Lng           *float64   `json:"lng,omitempty"`
	RadiusM       *int       `json:"radius_m,omitempty"`
	ZoneName      *string    `json:"zone_name,omitempty"`
	SetAt         *time.Time `json:"set_at,omitempty"`
	LocationMode  string     `json:"location_mode"`
	IsPharmacy247 bool       `json:"is_pharmacy_24_7"`
}

// SetLocationModeRequest selects whether matching uses live GPS or the saved working zone.
type SetLocationModeRequest struct {
	Mode string `json:"mode" validate:"required"`
}

// SetPharmacy247Request toggles 24/7 Pharmacy Delivery Zone mode for a rider.
type SetPharmacy247Request struct {
	IsPharmacy247 bool `json:"is_pharmacy_24_7"`
}

// ── Service interface ─────────────────────────────────────────────────────────

type WorkingZoneService interface {
	GetWorkingZone(ctx context.Context, driverID uuid.UUID) (*WorkingZoneResponse, error)
	SetWorkingZone(ctx context.Context, driverID uuid.UUID, req SetWorkingZoneRequest) (*WorkingZoneResponse, error)
	ClearWorkingZone(ctx context.Context, driverID uuid.UUID) error
	SetLocationMode(ctx context.Context, driverID uuid.UUID, req SetLocationModeRequest) (*WorkingZoneResponse, error)
	SetPharmacy247(ctx context.Context, driverID uuid.UUID, req SetPharmacy247Request) (*WorkingZoneResponse, error)
}

// ── Service implementation ────────────────────────────────────────────────────

type workingZoneService struct {
	db *gorm.DB
}

func NewWorkingZoneService(db *gorm.DB) WorkingZoneService {
	EnsureWorkingZoneSchema(db)
	return &workingZoneService{db: db}
}

// EnsureWorkingZoneSchema guarantees working-zone columns exist on drivers even if
// the API boots before an external migration runner applies them.

var workingZoneSchemaOnce sync.Once

func EnsureWorkingZoneSchema(db *gorm.DB) {
	if db == nil {
		return
	}
		workingZoneSchemaOnce.Do(func() {
_ = db.Exec(`ALTER TABLE drivers ADD COLUMN IF NOT EXISTS is_pharmacy_24_7 BOOLEAN NOT NULL DEFAULT false`).Error

	})
}


type workingZoneRow struct {
	BaseLat       *float64   `gorm:"column:base_lat"`
	BaseLng       *float64   `gorm:"column:base_lng"`
	BaseRadiusM   *int       `gorm:"column:base_radius_m"`
	BaseZoneName  *string    `gorm:"column:base_zone_name"`
	BaseZoneSetAt *time.Time `gorm:"column:base_zone_set_at"`
	LocationMode  string     `gorm:"column:location_mode"`
	IsPharmacy247 bool       `gorm:"column:is_pharmacy_24_7"`
}

// normalizedLocationMode treats empty/unset (pre-migration rows) as live_gps, the existing default behavior.
func normalizedLocationMode(mode string) string {
	if mode == "" {
		return "live_gps"
	}
	return mode
}

func (s *workingZoneService) GetWorkingZone(ctx context.Context, driverID uuid.UUID) (*WorkingZoneResponse, error) {
	var row workingZoneRow
	if err := s.db.WithContext(ctx).Raw(
		`SELECT base_lat, base_lng, base_radius_m, base_zone_name, base_zone_set_at, location_mode, is_pharmacy_24_7
		 FROM drivers WHERE id = ? AND deleted_at IS NULL LIMIT 1`, driverID,
	).Scan(&row).Error; err != nil {
		return nil, err
	}
	mode := normalizedLocationMode(row.LocationMode)
	if row.BaseLat == nil {
		return &WorkingZoneResponse{HasZone: false, LocationMode: mode, IsPharmacy247: row.IsPharmacy247}, nil
	}
	return &WorkingZoneResponse{
		HasZone:       true,
		Lat:           row.BaseLat,
		Lng:           row.BaseLng,
		RadiusM:       row.BaseRadiusM,
		ZoneName:      row.BaseZoneName,
		SetAt:         row.BaseZoneSetAt,
		LocationMode:  mode,
		IsPharmacy247: row.IsPharmacy247,
	}, nil
}

func (s *workingZoneService) SetWorkingZone(ctx context.Context, driverID uuid.UUID, req SetWorkingZoneRequest) (*WorkingZoneResponse, error) {
	if req.Lat < earthLatMin || req.Lat > earthLatMax ||
		req.Lng < earthLngMin || req.Lng > earthLngMax {
		return nil, newRideError(http.StatusUnprocessableEntity,
			"",
			"Location is invalid — please choose a valid location")
	}
	// A rider with an admin-assigned zone can only drop their working-zone pin inside that
	// zone's own boundary -- never in some other city or country. A rider with no zone assigned
	// is unrestricted here too (the same opt-in convention used for dispatch zone matching
	// elsewhere), since there's no boundary to check against.
	var zoneCheck struct {
		Inside bool `gorm:"column:inside"`
	}
	err := s.db.WithContext(ctx).Raw(`
		SELECT ST_Contains(z.boundary::geometry, ST_SetSRID(ST_MakePoint(?, ?), 4326)) AS inside
		FROM drivers d
		JOIN zones z ON z.id = d.zone_id
		WHERE d.id = ? AND d.deleted_at IS NULL`,
		req.Lng, req.Lat, driverID,
	).Scan(&zoneCheck).Error
	if err == nil && !zoneCheck.Inside {
		// zoneCheck.Inside defaults to false both when the driver has no assigned zone (no row
		// matched the JOIN -- Scan leaves the zero value) and when the pin is genuinely outside
		// the boundary, so only reject when we know a zone row actually matched.
		var hasZone struct {
			HasZone bool `gorm:"column:has_zone"`
		}
		_ = s.db.WithContext(ctx).Raw(`SELECT zone_id IS NOT NULL AS has_zone FROM drivers WHERE id = ?`, driverID).Scan(&hasZone).Error
		if hasZone.HasZone {
			return nil, newRideError(http.StatusUnprocessableEntity,
				"",
				"That location is outside your assigned zone — pick a point inside your zone boundary")
		}
	}
	// radius disabled per business decision — zone-only dispatch active.
	// The API still accepts radius_m for backward compatibility but stores 0.
	// Re-enable by restoring the radius validation logic below when more drivers are onboarded.
	// Original code:
	//   r := req.RadiusM
	//   if r < workingZoneMinRadiusM || r > workingZoneMaxRadiusM { r = workingZoneDefaultM }
	r := 0
	now := time.Now().UTC()
	var updated struct {
		LocationMode  string `gorm:"column:location_mode"`
		IsPharmacy247 bool   `gorm:"column:is_pharmacy_24_7"`
	}
	if req.IsPharmacy247 != nil {
		if err := s.db.WithContext(ctx).Raw(
			`UPDATE drivers SET base_lat = ?, base_lng = ?, base_radius_m = ?, base_zone_name = ?, base_zone_set_at = ?, is_pharmacy_24_7 = ?
			 WHERE id = ? AND deleted_at IS NULL RETURNING location_mode, is_pharmacy_24_7`,
			req.Lat, req.Lng, r, nullableString(req.ZoneName), now, *req.IsPharmacy247, driverID,
		).Scan(&updated).Error; err != nil {
			return nil, err
		}
	} else {
		if err := s.db.WithContext(ctx).Raw(
			`UPDATE drivers SET base_lat = ?, base_lng = ?, base_radius_m = ?, base_zone_name = ?, base_zone_set_at = ?
			 WHERE id = ? AND deleted_at IS NULL RETURNING location_mode, is_pharmacy_24_7`,
			req.Lat, req.Lng, r, nullableString(req.ZoneName), now, driverID,
		).Scan(&updated).Error; err != nil {
			return nil, err
		}
	}
	return &WorkingZoneResponse{
		HasZone:       true,
		Lat:           &req.Lat,
		Lng:           &req.Lng,
		RadiusM:       &r,
		ZoneName:      nullableString(req.ZoneName),
		SetAt:         &now,
		LocationMode:  normalizedLocationMode(updated.LocationMode),
		IsPharmacy247: updated.IsPharmacy247,
	}, nil
}

func (s *workingZoneService) ClearWorkingZone(ctx context.Context, driverID uuid.UUID) error {
	// Clearing the zone while the rider is set to prefer it would strand them with no coordinate
	// for that mode, so fall back to live GPS matching (the pre-existing default behavior).
	return s.db.WithContext(ctx).Exec(
		`UPDATE drivers SET base_lat = NULL, base_lng = NULL, base_radius_m = NULL, base_zone_name = NULL, base_zone_set_at = NULL,
		 location_mode = 'live_gps'
		 WHERE id = ? AND deleted_at IS NULL`, driverID,
	).Error
}

// SetLocationMode lets the rider explicitly choose whether matching uses live GPS or their saved
// working zone. Choosing working_zone requires a zone to already be saved.
func (s *workingZoneService) SetLocationMode(ctx context.Context, driverID uuid.UUID, req SetLocationModeRequest) (*WorkingZoneResponse, error) {
	mode := req.Mode
	if mode != models.DriverLocationModeLiveGPS && mode != models.DriverLocationModeWorkingZone {
		return nil, newRideError(http.StatusUnprocessableEntity,
			"",
			"Invalid location mode — choose 'live_gps' or 'working_zone'")
	}

	var row workingZoneRow
	if err := s.db.WithContext(ctx).Raw(
		`SELECT base_lat, base_lng, base_radius_m, base_zone_name, base_zone_set_at, location_mode, is_pharmacy_24_7
		 FROM drivers WHERE id = ? AND deleted_at IS NULL LIMIT 1`, driverID,
	).Scan(&row).Error; err != nil {
		return nil, err
	}
	if mode == models.DriverLocationModeWorkingZone && row.BaseLat == nil {
		return nil, newRideError(http.StatusUnprocessableEntity,
			"",
			"Save a working zone first before switching to this mode")
	}

	if err := s.db.WithContext(ctx).Exec(
		`UPDATE drivers SET location_mode = ? WHERE id = ? AND deleted_at IS NULL`, mode, driverID,
	).Error; err != nil {
		return nil, err
	}

	resp := &WorkingZoneResponse{HasZone: row.BaseLat != nil, LocationMode: mode, IsPharmacy247: row.IsPharmacy247}
	if row.BaseLat != nil {
		resp.Lat, resp.Lng, resp.RadiusM, resp.ZoneName, resp.SetAt = row.BaseLat, row.BaseLng, row.BaseRadiusM, row.BaseZoneName, row.BaseZoneSetAt
	}
	return resp, nil
}

// SetPharmacy247 toggles 24/7 Pharmacy Delivery Zone mode for a rider.
func (s *workingZoneService) SetPharmacy247(ctx context.Context, driverID uuid.UUID, req SetPharmacy247Request) (*WorkingZoneResponse, error) {
	if err := s.db.WithContext(ctx).Exec(
		`UPDATE drivers SET is_pharmacy_24_7 = ? WHERE id = ? AND deleted_at IS NULL`,
		req.IsPharmacy247, driverID,
	).Error; err != nil {
		return nil, err
	}
	return s.GetWorkingZone(ctx, driverID)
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

// SetLocationMode lets the rider choose live_gps vs working_zone for order/ride matching.
func (h *LogisticsHandler) SetLocationMode(w http.ResponseWriter, r *http.Request) {
	wz, ok := h.workingZoneService(w)
	if !ok {
		return
	}
	driverID, ok := h.riderForRequest(w, r)
	if !ok {
		return
	}
	var req SetLocationModeRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	zone, err := wz.SetLocationMode(r.Context(), driverID, req)
	if err != nil {
		response.Error(w, statusFromError(err, http.StatusInternalServerError), err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Location mode updated", zone)
}

// SetPharmacy247 toggles 24/7 Pharmacy Delivery Zone mode for the rider.
func (h *LogisticsHandler) SetPharmacy247(w http.ResponseWriter, r *http.Request) {
	wz, ok := h.workingZoneService(w)
	if !ok {
		return
	}
	driverID, ok := h.riderForRequest(w, r)
	if !ok {
		return
	}
	var req SetPharmacy247Request
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	zone, err := wz.SetPharmacy247(r.Context(), driverID, req)
	if err != nil {
		response.Error(w, statusFromError(err, http.StatusInternalServerError), err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Pharmacy 24/7 mode updated", zone)
}
