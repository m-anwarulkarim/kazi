package auth

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type AdminTestMerchant struct {
	MerchantID   uuid.UUID `json:"merchant_id"`
	UserID       uuid.UUID `json:"user_id"`
	BusinessName string    `json:"business_name"`
	BusinessType string    `json:"business_type"`
	Phone        string    `json:"phone"`
	Status       string    `json:"status"`
}

type AdminTestRider struct {
	DriverID      uuid.UUID `json:"driver_id"`
	UserID        uuid.UUID `json:"user_id"`
	FullName      string    `json:"full_name"`
	Phone         string    `json:"phone"`
	VehicleType   string    `json:"vehicle_type"`
	VehicleNumber string    `json:"vehicle_number"`
	Status        string    `json:"status"`
}

// AdminListTestPersonas returns active merchants and riders that an admin can join/switch into for QA testing.
func (h *AuthHandler) AdminListTestPersonas(w http.ResponseWriter, r *http.Request) {
	db := h.maDB()
	if db == nil {
		response.Error(w, http.StatusInternalServerError, "Database unavailable")
		return
	}
	ctx := r.Context()

	merchants := []AdminTestMerchant{}
	_ = db.WithContext(ctx).Raw(`
		SELECT m.id AS merchant_id, m.user_id,
		       COALESCE(m.business_name, 'Store') AS business_name,
		       COALESCE(m.business_type, 'restaurant') AS business_type,
		       COALESCE(NULLIF(m.phone, ''), COALESCE(u.phone, '')) AS phone,
		       COALESCE(m.status, 'active') AS status
		FROM merchants m
		JOIN users u ON u.id = m.user_id AND u.deleted_at IS NULL AND u.status = 'active'
		WHERE m.deleted_at IS NULL
		ORDER BY (m.status = 'active') DESC, m.created_at DESC
		LIMIT 100`,
	).Scan(&merchants)

	riders := []AdminTestRider{}
	_ = db.WithContext(ctx).Raw(`
		SELECT d.id AS driver_id, d.user_id,
		       COALESCE(u.full_name, 'Rider') AS full_name,
		       COALESCE(u.phone, '') AS phone,
		       COALESCE(d.vehicle_type, '') AS vehicle_type,
		       COALESCE(d.vehicle_number, '') AS vehicle_number,
		       COALESCE(d.status, 'offline') AS status
		FROM drivers d
		JOIN users u ON u.id = d.user_id AND u.deleted_at IS NULL AND u.status = 'active'
		ORDER BY (d.status = 'online') DESC, d.created_at DESC
		LIMIT 100`,
	).Scan(&riders)

	response.Success(w, http.StatusOK, "Admin test personas", map[string]interface{}{
		"merchants": merchants,
		"riders":    riders,
	})
}

// AdminImpersonateUser allows an admin/super_admin to issue a session as a target merchant or rider for testing.
func (h *AuthHandler) AdminImpersonateUser(w http.ResponseWriter, r *http.Request) {
	adminID, ok := requireAuthUserID(w, r)
	if !ok {
		return
	}
	db := h.maDB()
	if db == nil {
		response.Error(w, http.StatusInternalServerError, "Database unavailable")
		return
	}

	var req struct {
		TargetUserID string `json:"target_user_id"`
		DesiredRole  string `json:"desired_role"` // optional: "merchant" | "driver"
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	targetID, err := uuid.Parse(strings.TrimSpace(req.TargetUserID))
	if err != nil || targetID == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "Valid target_user_id is required")
		return
	}

	var target struct {
		ID     uuid.UUID
		Role   string
		Status string
	}
	if err := db.WithContext(r.Context()).Raw(
		`SELECT id, COALESCE(role, 'customer') AS role, COALESCE(status, 'active') AS status
		 FROM users WHERE id = ? AND deleted_at IS NULL LIMIT 1`, targetID,
	).Scan(&target).Error; err != nil || target.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Target account not found")
		return
	}
	if target.Status != StatusActive {
		response.Error(w, http.StatusForbidden, "Target account is not active")
		return
	}
	// Safety: never allow impersonating another super_admin/admin via test switcher
	if target.Role == "admin" || target.Role == "super_admin" {
		response.Error(w, http.StatusForbidden, "Cannot impersonate an admin account")
		return
	}

	authRes, err := h.service.IssueSessionForUser(r.Context(), targetID, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to issue session")
		return
	}

	// Write audit log for full accountability
	meta, _ := json.Marshal(map[string]interface{}{
		"admin_id":       adminID,
		"target_user_id": targetID,
		"target_role":    target.Role,
		"desired_role":   req.DesiredRole,
	})
	_ = db.WithContext(r.Context()).Exec(
		`INSERT INTO audit_logs (id, user_id, action, resource_type, resource_id, new_value, user_agent, created_at)
		 VALUES (gen_random_uuid(), ?, 'admin.test_impersonate', 'user', ?, ?::jsonb, ?, now())`,
		adminID, targetID, string(meta), r.UserAgent(),
	)

	response.Success(w, http.StatusOK, "Impersonation session issued", authRes)
}

func registerAdminImpersonateRoutes(r chi.Router, authMW func(http.Handler) http.Handler, h *AuthHandler) {
	r.Group(func(adm chi.Router) {
		adm.Use(authMW, middleware.RequireRole("admin", "super_admin"))
		adm.Get("/auth/admin/test-personas", h.AdminListTestPersonas)
		adm.Post("/auth/admin/impersonate", h.AdminImpersonateUser)
	})
}
