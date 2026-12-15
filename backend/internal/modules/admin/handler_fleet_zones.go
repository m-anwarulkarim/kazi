package admin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

const (
	driverMinConcurrentOrders = 1
	driverMaxConcurrentOrders = 15
)

type updateDriverZonesRequest struct {
	ZoneIDs             []string `json:"zone_ids"`
	PrimaryZoneID       string   `json:"primary_zone_id,omitempty"`
	MaxConcurrentOrders *int     `json:"max_concurrent_orders,omitempty"`
}

type updateDriverZonesResponse struct {
	DriverID            uuid.UUID       `json:"driver_id"`
	ZoneID              *uuid.UUID      `json:"zone_id"`
	WorkingZones        []DriverZoneRef `json:"working_zones"`
	MaxConcurrentOrders int             `json:"max_concurrent_orders"`
}

// normalizeDriverZonesInput parses and deduplicates zone UUIDs (preserving order) and
// resolves the primary zone: if primary_zone_id is omitted or not present in zone_ids,
// it falls back to zone_ids[0]; if zone_ids is empty, primary is nil.
func normalizeDriverZonesInput(rawZoneIDs []string, rawPrimary string) ([]uuid.UUID, *uuid.UUID, error) {
	seen := make(map[uuid.UUID]struct{}, len(rawZoneIDs))
	zoneIDs := make([]uuid.UUID, 0, len(rawZoneIDs))
	for _, raw := range rawZoneIDs {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		id, err := uuid.Parse(trimmed)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid zone_id %q", trimmed)
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		zoneIDs = append(zoneIDs, id)
	}

	if len(zoneIDs) == 0 {
		return zoneIDs, nil, nil
	}

	primary := zoneIDs[0]
	if pTrim := strings.TrimSpace(rawPrimary); pTrim != "" {
		pID, err := uuid.Parse(pTrim)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid primary_zone_id %q", pTrim)
		}
		if _, ok := seen[pID]; ok {
			primary = pID
		}
	}
	return zoneIDs, &primary, nil
}

// clampDriverMaxConcurrentOrders bounds a driver's concurrent order capacity to 1..15.
func clampDriverMaxConcurrentOrders(v int) int {
	if v < driverMinConcurrentOrders {
		return driverMinConcurrentOrders
	}
	if v > driverMaxConcurrentOrders {
		return driverMaxConcurrentOrders
	}
	return v
}

// UpdateDriverZones implements PUT /admin/fleet/drivers/{id}/zones.
// Replaces a rider's working zones in driver_zones, syncs drivers.zone_id to the primary
// zone, and optionally updates drivers.max_concurrent_orders (bounded to 1..15).
func (h *AdminHandler) UpdateDriverZones(w http.ResponseWriter, r *http.Request) {
	driverID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid driver ID")
		return
	}

	var req updateDriverZonesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	zoneIDs, primaryZoneID, err := normalizeDriverZonesInput(req.ZoneIDs, req.PrimaryZoneID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	var boundedCap *int
	if req.MaxConcurrentOrders != nil {
		c := clampDriverMaxConcurrentOrders(*req.MaxConcurrentOrders)
		boundedCap = &c
	}

	ctx := r.Context()
	db := h.db().WithContext(ctx)

	var existingDriver struct {
		ID                  uuid.UUID `gorm:"column:id"`
		MaxConcurrentOrders int       `gorm:"column:max_concurrent_orders"`
	}
	if err := db.Raw(`SELECT id, COALESCE(max_concurrent_orders, 3) AS max_concurrent_orders FROM drivers WHERE id = ? AND deleted_at IS NULL`, driverID).Scan(&existingDriver).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to look up driver")
		return
	}
	if existingDriver.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Rider not found")
		return
	}

	if len(zoneIDs) > 0 {
		var existingZoneCount int64
		if err := db.Raw(`SELECT COUNT(*) FROM zones WHERE id IN ?`, zoneIDs).Scan(&existingZoneCount).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to validate zones")
			return
		}
		if int(existingZoneCount) != len(zoneIDs) {
			response.Error(w, http.StatusBadRequest, "One or more zone_ids do not exist")
			return
		}
	}

	txErr := db.Transaction(func(tx *gorm.DB) error {
		if len(zoneIDs) == 0 {
			if err := tx.Exec(`DELETE FROM driver_zones WHERE driver_id = ?`, driverID).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Exec(`DELETE FROM driver_zones WHERE driver_id = ? AND zone_id NOT IN ?`, driverID, zoneIDs).Error; err != nil {
				return err
			}
			for _, zID := range zoneIDs {
				isPrimary := primaryZoneID != nil && zID == *primaryZoneID
				if err := tx.Exec(`
					INSERT INTO driver_zones (driver_id, zone_id, is_primary)
					VALUES (?, ?, ?)
					ON CONFLICT (driver_id, zone_id) DO UPDATE
					SET is_primary = EXCLUDED.is_primary
				`, driverID, zID, isPrimary).Error; err != nil {
					return err
				}
			}
		}

		if boundedCap != nil {
			return tx.Exec(`
				UPDATE drivers
				SET zone_id = ?, max_concurrent_orders = ?, updated_at = now()
				WHERE id = ?
			`, primaryZoneID, *boundedCap, driverID).Error
		}
		return tx.Exec(`
			UPDATE drivers
			SET zone_id = ?, updated_at = now()
			WHERE id = ?
		`, primaryZoneID, driverID).Error
	})
	if txErr != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update driver zones", txErr.Error())
		return
	}

	workingZones := make([]DriverZoneRef, 0, len(zoneIDs))
	if len(zoneIDs) > 0 {
		var rows []struct {
			ID        uuid.UUID `gorm:"column:id"`
			Name      string    `gorm:"column:name"`
			City      string    `gorm:"column:city"`
			IsPrimary bool      `gorm:"column:is_primary"`
		}
		if err := db.Raw(`
			SELECT z.id, z.name, COALESCE(c.name, '') AS city, COALESCE(dz.is_primary, false) AS is_primary
			FROM driver_zones dz
			JOIN zones z ON z.id = dz.zone_id
			LEFT JOIN cities c ON c.id = z.city_id
			WHERE dz.driver_id = ?
			ORDER BY dz.is_primary DESC, z.name ASC
		`, driverID).Scan(&rows).Error; err == nil {
			for _, row := range rows {
				workingZones = append(workingZones, DriverZoneRef{
					ID:        row.ID,
					Name:      row.Name,
					City:      row.City,
					IsPrimary: row.IsPrimary,
				})
			}
		}
	}

	finalCap := existingDriver.MaxConcurrentOrders
	if boundedCap != nil {
		finalCap = *boundedCap
	}
	if finalCap <= 0 {
		finalCap = 3
	}

	response.Success(w, http.StatusOK, "Driver zones updated", updateDriverZonesResponse{
		DriverID:            driverID,
		ZoneID:              primaryZoneID,
		WorkingZones:        workingZones,
		MaxConcurrentOrders: finalCap,
	})
}
