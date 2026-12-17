package logistics

import (
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type ManageableRiderItem struct {
	ID          uuid.UUID `json:"id" gorm:"column:id"`
	UserID      uuid.UUID `json:"user_id" gorm:"column:user_id"`
	FullName    string    `json:"full_name" gorm:"column:full_name"`
	Phone       string    `json:"phone" gorm:"column:phone"`
	VehicleType string    `json:"vehicle_type" gorm:"column:vehicle_type"`
	Status      string    `json:"status" gorm:"column:status"`
	CountryCode string    `json:"country_code" gorm:"column:country_code"`
}

// ListManageableRiders returns active riders within the calling admin's country scope
// so the Rider Panel sticky switcher bar can jump between any rider in 1 click.
func (h *LogisticsHandler) ListManageableRiders(w http.ResponseWriter, r *http.Request) {
	role := strings.ToLower(strings.TrimSpace(middleware.GetUserRole(r)))
	userID := middleware.GetUserID(r)
	if role != "super_admin" && role != "admin" {
		response.Error(w, http.StatusForbidden, "Admin access required")
		return
	}
	svc, ok := h.service.(*logisticsService)
	if !ok || svc.db == nil {
		response.Success(w, http.StatusOK, "", []ManageableRiderItem{})
		return
	}

	adminAcc, err := middleware.ResolveAdminAccess(r.Context(), svc.db, svc.rdb, userID, role)
	if err != nil || !middleware.CanAdminManageRiderPanel(adminAcc) {
		response.Error(w, http.StatusForbidden, "Forbidden: missing permission to manage rider panels")
		return
	}

	var rows []ManageableRiderItem
	q := `
		SELECT d.id, d.user_id,
		       COALESCE(NULLIF(TRIM(u.full_name), ''), NULLIF(TRIM(u.email), ''), 'KAZI Rider') AS full_name,
		       COALESCE(u.phone, '') AS phone,
		       COALESCE(d.vehicle_type, '') AS vehicle_type,
		       COALESCE(d.status, 'offline') AS status,
		       COALESCE(c.code, '') AS country_code
		FROM drivers d
		LEFT JOIN users u ON u.id = d.user_id
		LEFT JOIN countries c ON c.id = d.country_id
		WHERE d.deleted_at IS NULL
	`
	args := []any{}
	if !adminAcc.IsGlobalScope {
		if len(adminAcc.ScopedCountryIDs) == 0 {
			response.Success(w, http.StatusOK, "", []ManageableRiderItem{})
			return
		}
		q += ` AND d.country_id IN ?`
		args = append(args, adminAcc.ScopedCountryIDs)
	}
	q += ` ORDER BY (CASE WHEN d.status IN ('online','busy') THEN 0 ELSE 1 END), full_name ASC LIMIT 300`

	if err := svc.db.WithContext(r.Context()).Raw(q, args...).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load manageable riders")
		return
	}
	if rows == nil {
		rows = []ManageableRiderItem{}
	}
	response.Success(w, http.StatusOK, "", rows)
}
