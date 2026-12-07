package platform

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type dispatchStaffRow struct {
	UserID   uuid.UUID `gorm:"column:user_id" json:"user_id"`
	FullName string    `gorm:"column:full_name" json:"full_name"`
	Phone    string    `gorm:"column:phone" json:"phone"`
	Email    string    `gorm:"column:email" json:"email"`
	Access   string    `gorm:"column:access" json:"access"`
	Active   bool      `gorm:"column:active" json:"active"`
	ZoneList string    `gorm:"column:zone_list" json:"-"`
	ZoneIDs  []string  `gorm:"-" json:"zone_ids"`
}

// ListDispatchStaff returns every dispatcher with their zones (admins only).
func (h *Handler) ListDispatchStaff(w http.ResponseWriter, r *http.Request) {
	rows := []dispatchStaffRow{}
	err := h.db.WithContext(r.Context()).Raw(`
		SELECT s.user_id, COALESCE(u.full_name, '') AS full_name, COALESCE(u.phone, '') AS phone,
		       COALESCE(u.email, '') AS email, s.access, s.active,
		       COALESCE(STRING_AGG(sz.zone_id::text, ','), '') AS zone_list
		FROM dispatch_staff s
		JOIN users u ON u.id = s.user_id
		LEFT JOIN dispatch_staff_zones sz ON sz.user_id = s.user_id
		GROUP BY s.user_id, u.full_name, u.phone, u.email, s.access, s.active
		ORDER BY s.active DESC, u.full_name
		LIMIT 500`).Scan(&rows).Error
	if err != nil {
		dispatchCoreFail(w, "staff list", err)
		return
	}
	for i := range rows {
		rows[i].ZoneIDs = []string{}
		if rows[i].ZoneList != "" {
			rows[i].ZoneIDs = strings.Split(rows[i].ZoneList, ",")
		}
	}
	response.Success(w, http.StatusOK, "Dispatchers", rows)
}

type dispatchStaffInput struct {
	Contact string   `json:"contact"` // phone or email of an existing account
	Access  string   `json:"access"`
	Active  bool     `json:"active"`
	ZoneIDs []string `json:"zone_ids"`
}

// validate cleans the input and returns the zone ids, or a message for the admin.
func (in *dispatchStaffInput) validate() ([]uuid.UUID, string) {
	in.Contact = strings.TrimSpace(in.Contact)
	if in.Contact == "" {
		return nil, "Enter the person's phone number or email"
	}
	if in.Access != "read" && in.Access != "write" {
		return nil, "Access must be read or write"
	}
	if len(in.ZoneIDs) > 200 {
		return nil, "Too many zones"
	}
	seen := map[uuid.UUID]bool{}
	zones := []uuid.UUID{}
	for _, raw := range in.ZoneIDs {
		id, err := uuid.Parse(raw)
		if err != nil {
			return nil, "Invalid zone"
		}
		if !seen[id] {
			seen[id] = true
			zones = append(zones, id)
		}
	}
	if in.Active && len(zones) == 0 {
		return nil, "Choose at least one zone"
	}
	return zones, ""
}

// SaveDispatchStaff adds or updates a dispatcher; active=false removes their access.
func (h *Handler) SaveDispatchStaff(w http.ResponseWriter, r *http.Request) {
	var in dispatchStaffInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}
	zones, problem := in.validate()
	if problem != "" {
		response.Error(w, http.StatusBadRequest, problem)
		return
	}
	db := h.db.WithContext(r.Context())
	var ids []uuid.UUID
	if err := db.Raw(`SELECT id FROM users WHERE (phone = ? OR LOWER(email) = LOWER(?)) AND deleted_at IS NULL LIMIT 2`,
		in.Contact, in.Contact).Scan(&ids).Error; err != nil {
		dispatchCoreFail(w, "staff lookup", err)
		return
	}
	if len(ids) != 1 {
		response.Error(w, http.StatusNotFound, "No single account matches that phone number or email")
		return
	}
	userID := ids[0]
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`
			INSERT INTO dispatch_staff (user_id, access, active, created_by) VALUES (?, ?, ?, ?)
			ON CONFLICT (user_id) DO UPDATE SET access = EXCLUDED.access, active = EXCLUDED.active, updated_at = now()`,
			userID, in.Access, in.Active, middleware.GetUserID(r)).Error; err != nil {
			return err
		}
		if err := tx.Exec(`DELETE FROM dispatch_staff_zones WHERE user_id = ?`, userID).Error; err != nil {
			return err
		}
		for _, zone := range zones {
			if err := tx.Exec(`INSERT INTO dispatch_staff_zones (user_id, zone_id) VALUES (?, ?)`, userID, zone).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		dispatchCoreFail(w, "staff save", err)
		return
	}
	h.writeAudit(r, "dispatch.staff.save", "dispatch_staff", userID.String(),
		map[string]interface{}{"access": in.Access, "active": in.Active, "zone_ids": zones})
	response.Success(w, http.StatusOK, "Dispatcher saved", map[string]interface{}{"user_id": userID})
}
