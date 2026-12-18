package calling

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/phone"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type bridgeRingRequest struct {
	PhoneNumber string `json:"phone_number"`
	RoomName    string `json:"room_name"`
	CallerName  string `json:"caller_name"`
	StoreName   string `json:"store_name"`
	Topic       string `json:"topic"`
	CallType    string `json:"call_type"`
}

type bridgeMatchedUser struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Role  string    `json:"role"`
	Phone string    `json:"phone"`
}

func verifyBridgeSecret(provided, expected string) bool {
	p := strings.TrimSpace(provided)
	e := strings.TrimSpace(expected)
	if e == "" || len(p) != len(e) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(p), []byte(e)) == 1
}

func extractTrailingTenDigits(raw string) string {
	digits := nonDigitsRe.ReplaceAllString(strings.TrimSpace(raw), "")
	if len(digits) > 10 {
		return digits[len(digits)-10:]
	}
	return digits
}

// BridgeRingByPhone allows call.kaziai.tech to ring any registered KAZI Customer, Merchant,
// or Rider inside the KAZI app by phone number and join them directly into an existing LiveKit room.
func (h *Handler) BridgeRingByPhone(w http.ResponseWriter, r *http.Request) {
	expected := strings.TrimSpace(os.Getenv("CALL_CENTER_BRIDGE_SECRET"))
	if !verifyBridgeSecret(r.Header.Get("X-Bridge-Secret"), expected) {
		response.Error(w, http.StatusUnauthorized, "Unauthorized bridge request")
		return
	}

	var req bridgeRingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	rawPhone := strings.TrimSpace(req.PhoneNumber)
	roomName := strings.TrimSpace(req.RoomName)
	if rawPhone == "" || roomName == "" {
		response.Error(w, http.StatusBadRequest, "phone_number and room_name are required")
		return
	}
	callerName := strings.TrimSpace(req.CallerName)
	if callerName == "" {
		callerName = "Kazi Call Center"
	}
	callType := "audio"
	if strings.EqualFold(strings.TrimSpace(req.CallType), "video") {
		callType = "video"
	}
	topic := strings.TrimSpace(req.Topic)
	if topic == "" {
		prefix := "Call"
		if callType == "video" {
			prefix = "Video Call"
		}
		if strings.TrimSpace(req.StoreName) != "" {
			topic = prefix + " from " + strings.TrimSpace(req.StoreName)
		} else {
			topic = "Kazi Support " + prefix
		}
	}

	ctx := r.Context()
	variants := phone.LookupVariants(rawPhone)
	digits := extractTrailingTenDigits(rawPhone)
	if len(variants) == 0 && digits == "" {
		response.Success(w, http.StatusOK, "No account found", map[string]any{
			"ok":      true,
			"found":   false,
			"message": "No KAZI app account found for this phone number",
		})
		return
	}

	var matched bridgeMatchedUser
	var merchantID *uuid.UUID
	var driverID *uuid.UUID
	targetType := "customer"

	// 1. Direct lookup on users table
	_ = h.db.WithContext(ctx).Raw(`
		SELECT id, COALESCE(full_name, '') AS name, COALESCE(role, 'customer') AS role, COALESCE(phone, '') AS phone
		FROM users
		WHERE deleted_at IS NULL
		  AND (phone IN ? OR (? <> '' AND RIGHT(REGEXP_REPLACE(COALESCE(phone, ''), '[^0-9]', '', 'g'), 10) = ?))
		ORDER BY (phone IN ?) DESC, created_at ASC
		LIMIT 1`, variants, digits, digits, variants,
	).Scan(&matched)

	// 2. Fallback lookup on merchants table (store phone -> merchant owner user_id)
	if matched.ID == uuid.Nil {
		var mRow struct {
			ID           uuid.UUID
			UserID       uuid.UUID
			BusinessName string
			Phone        string
		}
		_ = h.db.WithContext(ctx).Raw(`
			SELECT id, user_id, COALESCE(business_name, '') AS business_name, COALESCE(phone, '') AS phone
			FROM merchants
			WHERE deleted_at IS NULL
			  AND (phone IN ? OR (? <> '' AND RIGHT(REGEXP_REPLACE(COALESCE(phone, ''), '[^0-9]', '', 'g'), 10) = ?))
			ORDER BY (phone IN ?) DESC, created_at ASC
			LIMIT 1`, variants, digits, digits, variants,
		).Scan(&mRow)
		if mRow.UserID != uuid.Nil {
			matched = bridgeMatchedUser{
				ID:    mRow.UserID,
				Name:  mRow.BusinessName,
				Role:  "merchant",
				Phone: mRow.Phone,
			}
			mid := mRow.ID
			merchantID = &mid
			targetType = "merchant"
		}
	}

	if matched.ID == uuid.Nil {
		response.Success(w, http.StatusOK, "No account found", map[string]any{
			"ok":      true,
			"found":   false,
			"message": "No KAZI app account found for this phone number",
		})
		return
	}

	if matched.Role == "driver" || matched.Role == "rider" {
		targetType = "driver"
		var did uuid.UUID
		_ = h.db.WithContext(ctx).Raw(`SELECT id FROM drivers WHERE user_id = ? LIMIT 1`, matched.ID).Scan(&did)
		if did != uuid.Nil {
			driverID = &did
		}
	} else if matched.Role == "merchant" && merchantID == nil {
		targetType = "merchant"
		var mid uuid.UUID
		_ = h.db.WithContext(ctx).Raw(`SELECT id FROM merchants WHERE user_id = ? AND deleted_at IS NULL LIMIT 1`, matched.ID).Scan(&mid)
		if mid != uuid.Nil {
			merchantID = &mid
		}
	}

	if matched.Name == "" {
		matched.Name = matched.Phone
	}

	// Check if a call_sessions row already exists for this room_name (multi-party invite)
	var existing CallSessionDTO
	_ = h.db.WithContext(ctx).Raw(`
		SELECT `+callSelectCols+` FROM call_sessions WHERE room_name = ? LIMIT 1`, roomName,
	).Scan(&existing)

	var call CallSessionDTO
	if existing.ID != uuid.Nil {
		// Re-activate if ended, or add as a ringing participant in the same LiveKit room
		_ = h.db.WithContext(ctx).Exec(`
			INSERT INTO call_participants (call_id, user_id, merchant_id, driver_id, target_type, display_name, status)
			VALUES (?, ?, ?, ?, ?, ?, 'ringing')`,
			existing.ID, matched.ID, merchantID, driverID, targetType, matched.Name,
		)
		if existing.Status != "active" && existing.Status != "ringing" {
			_ = h.db.WithContext(ctx).Exec(`UPDATE call_sessions SET status = 'ringing', ended_at = NULL WHERE id = ?`, existing.ID)
			existing.Status = "ringing"
		}
		call = existing
	} else {
		err := h.db.WithContext(ctx).Raw(`
			INSERT INTO call_sessions (
				room_name, caller_name, caller_phone, caller_role,
				target_type, target_user_id, target_merchant_id, target_driver_id, target_name,
				topic, status
			) VALUES (?, ?, '', 'admin', ?, ?, ?, ?, ?, ?, 'ringing')
			RETURNING `+callSelectCols,
			roomName, callerName, targetType, matched.ID, merchantID, driverID, matched.Name, topic,
		).Scan(&call).Error
		if err != nil || call.ID == uuid.Nil {
			response.Error(w, http.StatusInternalServerError, "Failed to create in-app call session")
			return
		}
	}

	go h.sendIncomingCallPush(call)

	response.Success(w, http.StatusOK, "Ringing user in KAZI app", map[string]any{
		"ok":           true,
		"found":        true,
		"call_id":      call.ID,
		"room_name":    call.RoomName,
		"call_type":    callType,
		"matched_user": matched,
	})
}
