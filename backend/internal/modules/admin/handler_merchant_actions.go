package admin

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"golang.org/x/crypto/bcrypt"
)

type adminResetPasswordRequest struct {
	NewPassword string `json:"new_password"`
}

type adminUpdateMerchantLocationRequest struct {
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Address     string  `json:"address"`
	CountryCode string  `json:"country_code"`
	Country     string  `json:"country"`
}

func (h *AdminHandler) resolveMerchantByIDOrAppID(ctx context.Context, targetID uuid.UUID) (uuid.UUID, uuid.UUID, error) {
	var row struct {
		ID     uuid.UUID `gorm:"column:id"`
		UserID uuid.UUID `gorm:"column:user_id"`
	}
	if err := h.db().WithContext(ctx).Raw(
		`SELECT id, user_id FROM merchants WHERE id = ? AND deleted_at IS NULL LIMIT 1`,
		targetID,
	).Scan(&row).Error; err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	if row.ID != uuid.Nil {
		return row.ID, row.UserID, nil
	}
	if err := h.db().WithContext(ctx).Raw(
		`SELECT m.id, m.user_id
		 FROM merchant_onboarding_applications a
		 JOIN merchants m ON m.user_id = a.user_id AND m.deleted_at IS NULL
		 WHERE a.id = ?
		 LIMIT 1`,
		targetID,
	).Scan(&row).Error; err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	return row.ID, row.UserID, nil
}

// ResetMerchantPassword resets the password for the user account owning the given merchant.
func (h *AdminHandler) ResetMerchantPassword(w http.ResponseWriter, r *http.Request) {
	merchantID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid merchant ID")
		return
	}

	var req adminResetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if len(req.NewPassword) < 6 {
		response.Error(w, http.StatusBadRequest, "new_password must be at least 6 characters")
		return
	}

	resolvedMerchantID, resolvedUserID, err := h.resolveMerchantByIDOrAppID(r.Context(), merchantID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to look up merchant")
		return
	}
	if resolvedMerchantID == uuid.Nil || resolvedUserID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Merchant not found")
		return
	}
	merchantID = resolvedMerchantID
	var row = struct {
		UserID uuid.UUID
	}{UserID: resolvedUserID}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	res := h.db().WithContext(r.Context()).Exec(
		`UPDATE users SET password_hash = ?, updated_at = now() WHERE id = ? AND deleted_at IS NULL`,
		string(hashed), row.UserID,
	)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update password")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Merchant user not found")
		return
	}

	actorID := middleware.GetUserID(r)
	if actorID != uuid.Nil {
		_ = writeAudit(h.db(), actorID, "admin.merchant.reset_password", "merchant", &merchantID, map[string]any{
			"user_id": row.UserID.String(),
		})
	}

	response.Success(w, http.StatusOK, "Merchant password reset successfully", map[string]any{
		"merchant_id": merchantID,
		"user_id":     row.UserID,
	})
}

// ResetUserPassword resets the password for any user account by user ID.
func (h *AdminHandler) ResetUserPassword(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var req adminResetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if len(req.NewPassword) < 6 {
		response.Error(w, http.StatusBadRequest, "new_password must be at least 6 characters")
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	res := h.db().WithContext(r.Context()).Exec(
		`UPDATE users SET password_hash = ?, updated_at = now() WHERE id = ? AND deleted_at IS NULL`,
		string(hashed), userID,
	)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update password")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "User not found")
		return
	}

	actorID := middleware.GetUserID(r)
	if actorID != uuid.Nil {
		_ = writeAudit(h.db(), actorID, "admin.user.reset_password", "user", &userID, nil)
	}

	response.Success(w, http.StatusOK, "User password reset successfully", map[string]any{
		"user_id": userID,
	})
}

// UpdateMerchantLocation updates a merchant's coordinates, address, and optional country/currency.
func (h *AdminHandler) UpdateMerchantLocation(w http.ResponseWriter, r *http.Request) {
	merchantID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid merchant ID")
		return
	}

	var req adminUpdateMerchantLocationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if math.IsNaN(req.Latitude) || math.IsNaN(req.Longitude) ||
		req.Latitude < -90 || req.Latitude > 90 ||
		req.Longitude < -180 || req.Longitude > 180 {
		response.Error(w, http.StatusBadRequest, "Valid latitude (-90..90) and longitude (-180..180) are required")
		return
	}

	resolvedMerchantID, _, err := h.resolveMerchantByIDOrAppID(r.Context(), merchantID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to look up merchant")
		return
	}
	if resolvedMerchantID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Merchant not found")
		return
	}
	merchantID = resolvedMerchantID

	setClauses := []string{
		`location = ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography`,
		`config = COALESCE(config, '{}'::jsonb) || '{"needs_location": false}'::jsonb`,
		`updated_at = now()`,
	}
	args := []any{req.Longitude, req.Latitude}

	trimmedAddress := strings.TrimSpace(req.Address)
	if trimmedAddress != "" {
		setClauses = append(setClauses, `full_address = ?`)
		args = append(args, trimmedAddress)
	}

	rawCC := req.CountryCode
	if strings.TrimSpace(rawCC) == "" {
		rawCC = req.Country
	}
	cc := strings.ToUpper(strings.TrimSpace(rawCC))
	var resolvedCurrency string
	var resolvedCountryID *uuid.UUID
	if cc != "" {
		switch cc {
		case "GB":
			resolvedCurrency = "GBP"
		case "US":
			resolvedCurrency = "USD"
		case "BD":
			resolvedCurrency = "BDT"
		}

		var countryRow struct {
			ID       uuid.UUID `gorm:"column:id"`
			Currency string    `gorm:"column:currency"`
		}
		if err := h.db().WithContext(r.Context()).Raw(
			`SELECT id, currency FROM countries WHERE UPPER(code) = ? LIMIT 1`,
			cc,
		).Scan(&countryRow).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to look up country")
			return
		}
		if countryRow.ID == uuid.Nil {
			response.Error(w, http.StatusBadRequest, "Unsupported country_code")
			return
		}
		resolvedCountryID = &countryRow.ID
		if resolvedCurrency == "" {
			resolvedCurrency = countryRow.Currency
		}
		setClauses = append(setClauses, `country_id = ?`)
		args = append(args, countryRow.ID)
	}

	args = append(args, merchantID)
	query := `UPDATE merchants SET ` + strings.Join(setClauses, ", ") + ` WHERE id = ? AND deleted_at IS NULL`
	if err := h.db().WithContext(r.Context()).Exec(query, args...).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update merchant location")
		return
	}

	actorID := middleware.GetUserID(r)
	if actorID != uuid.Nil {
		auditMeta := map[string]any{
			"latitude":  req.Latitude,
			"longitude": req.Longitude,
		}
		if trimmedAddress != "" {
			auditMeta["address"] = trimmedAddress
		}
		if cc != "" {
			auditMeta["country_code"] = cc
			auditMeta["currency"] = resolvedCurrency
		}
		_ = writeAudit(h.db(), actorID, "admin.merchant.update_location", "merchant", &merchantID, auditMeta)
	}

	resp := map[string]any{
		"merchant_id": merchantID,
		"latitude":    req.Latitude,
		"longitude":   req.Longitude,
	}
	if trimmedAddress != "" {
		resp["address"] = trimmedAddress
	}
	if cc != "" {
		resp["country_code"] = cc
		resp["currency"] = resolvedCurrency
		if resolvedCountryID != nil {
			resp["country_id"] = *resolvedCountryID
		}
	}

	response.Success(w, http.StatusOK, "Merchant location updated successfully", resp)
}

const docReqSettingKey = "onboarding.document_requirements"

// GetDocumentRequirements returns per-vertical / per-country dynamic document requirement rules.
func (h *AdminHandler) GetDocumentRequirements(w http.ResponseWriter, r *http.Request) {
	var raw string
	err := h.db().WithContext(r.Context()).
		Raw(`SELECT value FROM system_settings WHERE key = ? LIMIT 1`, docReqSettingKey).
		Scan(&raw).Error
	if err != nil || strings.TrimSpace(raw) == "" {
		response.Success(w, http.StatusOK, "Document requirements", map[string]any{"rules": []any{}})
		return
	}
	var parsed any
	if jsonErr := json.Unmarshal([]byte(raw), &parsed); jsonErr != nil {
		response.Success(w, http.StatusOK, "Document requirements", map[string]any{"rules": []any{}})
		return
	}
	response.Success(w, http.StatusOK, "Document requirements", parsed)
}

var rxLogsSchemaOnce sync.Once

// SaveDocumentRequirements persists per-vertical / per-country dynamic document requirement rules.
func (h *AdminHandler) SaveDocumentRequirements(w http.ResponseWriter, r *http.Request) {
	var parsed struct {
		Rules []map[string]any `json:"rules"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&parsed); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if parsed.Rules == nil {
		parsed.Rules = []map[string]any{}
	}
	body, _ := json.Marshal(parsed)
	if err := h.db().WithContext(r.Context()).Exec(`
		INSERT INTO system_settings (key, value, description, created_at, updated_at)
		VALUES (?, ?, 'Dynamic vertical/country document requirements builder config', now(), now())
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()
	`, docReqSettingKey, string(body)).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save document requirements")
		return
	}
	response.Success(w, http.StatusOK, "Document requirements saved", json.RawMessage(body))
}

const verticalVisKey = "platform.vertical_visibility"

func (h *AdminHandler) GetVerticalVisibility(w http.ResponseWriter, r *http.Request) {
	var raw string
	err := h.db().WithContext(r.Context()).
		Raw(`SELECT value FROM system_settings WHERE key = ? LIMIT 1`, verticalVisKey).
		Scan(&raw).Error
	if err != nil || strings.TrimSpace(raw) == "" {
		response.Success(w, http.StatusOK, "Vertical visibility", map[string]any{"rules": []any{}})
		return
	}
	var parsed any
	if json.Unmarshal([]byte(raw), &parsed) != nil {
		response.Success(w, http.StatusOK, "Vertical visibility", map[string]any{"rules": []any{}})
		return
	}
	response.Success(w, http.StatusOK, "Vertical visibility", parsed)
}

func (h *AdminHandler) SaveVerticalVisibility(w http.ResponseWriter, r *http.Request) {
	var parsed struct {
		Rules []map[string]any `json:"rules"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&parsed); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if parsed.Rules == nil {
		parsed.Rules = []map[string]any{}
	}
	body, _ := json.Marshal(parsed)
	if err := h.db().WithContext(r.Context()).Exec(`
		INSERT INTO system_settings (key, value, description, created_at, updated_at)
		VALUES (?, ?, 'Per-country & per-vertical visibility rules managed by Admin', now(), now())
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()
	`, verticalVisKey, string(body)).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save vertical visibility")
		return
	}
	response.Success(w, http.StatusOK, "Vertical visibility saved", json.RawMessage(body))
}

func (h *AdminHandler) ListAllPrescriptionLogs(w http.ResponseWriter, r *http.Request) {
	rxLogsSchemaOnce.Do(func() {
		_ = h.db().Exec(`
			CREATE TABLE IF NOT EXISTS prescription_edit_logs (
				id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
				order_id UUID NOT NULL,
				merchant_id UUID NOT NULL,
				edited_by_user_id UUID NOT NULL,
				edited_by_name TEXT,
				action_type TEXT NOT NULL DEFAULT 'edit_digital',
				old_text TEXT,
				new_text TEXT,
				reason TEXT,
				created_at TIMESTAMPTZ NOT NULL DEFAULT now()
			)
		`).Error
		_ = h.db().Exec(`CREATE INDEX IF NOT EXISTS idx_prescription_edit_logs_created ON prescription_edit_logs (created_at DESC)`).Error
	})
	type row struct {
		ID           uuid.UUID `json:"id"`
		OrderID      uuid.UUID `json:"order_id"`
		MerchantID   uuid.UUID `json:"merchant_id"`
		EditedByName string    `json:"edited_by_name"`
		ActionType   string    `json:"action_type"`
		OldText      string    `json:"old_text"`
		NewText      string    `json:"new_text"`
		Reason       string    `json:"reason"`
		CreatedAt    time.Time `json:"created_at"`
	}
	rows := make([]row, 0)
	_ = h.db().WithContext(r.Context()).Raw(`
		SELECT id, order_id, merchant_id, COALESCE(edited_by_name, '') AS edited_by_name, action_type,
		       COALESCE(old_text, '') AS old_text, COALESCE(new_text, '') AS new_text,
		       COALESCE(reason, '') AS reason, created_at
		FROM prescription_edit_logs
		ORDER BY created_at DESC LIMIT 100
	`).Scan(&rows).Error
	response.Success(w, http.StatusOK, "Prescription audit logs", rows)
}
