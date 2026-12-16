package platform

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

const (
	feedModeApprovedAndAds = "approved_and_ads_only"
	feedModeRandomAdsFirst = "random_mix_ads_first"
	feedModeAllActive      = "all_active"
	feedModePinnedOnly     = "pinned_only"
)

type ReelsPolicySettings struct {
	PublicFeedMode       string `json:"public_feed_mode"`
	RequireAdminApproval bool   `json:"require_admin_approval"`
	StoreFeeMinor        int64  `json:"store_fee_minor"`
	FreeStoreQuota       int    `json:"free_store_quota"`
}

func normalizeFeedMode(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case feedModeRandomAdsFirst:
		return feedModeRandomAdsFirst
	case feedModeAllActive:
		return feedModeAllActive
	case feedModePinnedOnly:
		return feedModePinnedOnly
	default:
		return feedModeApprovedAndAds
	}
}

func normalizeVisibility(raw, fallback string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "public_and_store":
		return "public_and_store"
	case "store_only":
		return "store_only"
	case "hidden":
		return "hidden"
	default:
		return fallback
	}
}

func (h *Handler) loadReelsPolicySettings(ctx context.Context) ReelsPolicySettings {
	cfg := ReelsPolicySettings{
		PublicFeedMode:       feedModeApprovedAndAds,
		RequireAdminApproval: true,
		StoreFeeMinor:        0,
		FreeStoreQuota:       0,
	}
	if h.db == nil {
		return cfg
	}
	var rows []struct {
		Key   string `gorm:"column:key"`
		Value string `gorm:"column:value"`
	}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT key, value FROM system_settings
		WHERE key IN ('reels.public_feed_mode','reels.require_admin_approval','reels.store_fee_minor','reels.free_store_quota')
	`).Scan(&rows).Error
	for _, r := range rows {
		switch r.Key {
		case "reels.public_feed_mode":
			cfg.PublicFeedMode = normalizeFeedMode(r.Value)
		case "reels.require_admin_approval":
			cfg.RequireAdminApproval = strings.EqualFold(strings.TrimSpace(r.Value), "true")
		case "reels.store_fee_minor":
			if v, err := strconv.ParseInt(strings.TrimSpace(r.Value), 10, 64); err == nil && v >= 0 {
				cfg.StoreFeeMinor = v
			}
		case "reels.free_store_quota":
			if v, err := strconv.Atoi(strings.TrimSpace(r.Value)); err == nil && v >= 0 {
				cfg.FreeStoreQuota = v
			}
		}
	}
	return cfg
}

// buildPublicFeedFilterSQL returns the WHERE fragment and ORDER BY clause for a given feed mode.
func buildPublicFeedFilterSQL(mode string) (whereExtra string, orderBy string) {
	switch normalizeFeedMode(mode) {
	case feedModeRandomAdsFirst:
		return ` AND r.visibility = 'public_and_store'`, ` ORDER BY r.is_promoted DESC, r.pin_order DESC, RANDOM()`
	case feedModeAllActive:
		return ` AND r.visibility = 'public_and_store'`, ` ORDER BY r.pin_order DESC, r.is_promoted DESC, r.created_at DESC`
	case feedModePinnedOnly:
		return ` AND r.visibility = 'public_and_store' AND r.pin_order > 0`, ` ORDER BY r.pin_order DESC, r.is_promoted DESC, r.created_at DESC`
	default: // approved_and_ads_only
		return ` AND r.visibility = 'public_and_store' AND (r.main_feed_approved = true OR r.is_promoted = true)`,
			` ORDER BY r.pin_order DESC, r.is_promoted DESC, r.created_at DESC`
	}
}

func (h *Handler) IncrementReelClick(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid reel id")
		return
	}
	_ = h.db.Exec(`UPDATE shoppable_reels SET click_count = click_count + 1 WHERE id = ?`, id).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"counted": true})
}

func (h *Handler) AdminGetReelsSettings(w http.ResponseWriter, r *http.Request) {
	response.Success(w, http.StatusOK, "", h.loadReelsPolicySettings(r.Context()))
}

func (h *Handler) AdminUpdateReelsSettings(w http.ResponseWriter, r *http.Request) {
	var req ReelsPolicySettings
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	mode := normalizeFeedMode(req.PublicFeedMode)
	reqApp := "false"
	if req.RequireAdminApproval {
		reqApp = "true"
	}
	if req.StoreFeeMinor < 0 {
		req.StoreFeeMinor = 0
	}
	if req.FreeStoreQuota < 0 {
		req.FreeStoreQuota = 0
	}
	pairs := [][2]string{
		{"reels.public_feed_mode", mode},
		{"reels.require_admin_approval", reqApp},
		{"reels.store_fee_minor", strconv.FormatInt(req.StoreFeeMinor, 10)},
		{"reels.free_store_quota", strconv.Itoa(req.FreeStoreQuota)},
	}
	for _, kv := range pairs {
		_ = h.db.WithContext(r.Context()).Exec(`
			INSERT INTO system_settings (key, value, setting_group, updated_at)
			VALUES (?, ?, 'reels', now())
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()`,
			kv[0], kv[1],
		).Error
	}
	response.Success(w, http.StatusOK, "Reels settings saved", h.loadReelsPolicySettings(r.Context()))
}

func hydrateAdminReelArrays(rows []adminReelDTO) []adminReelDTO {
	for i := range rows {
		var pids []string
		_ = json.Unmarshal([]byte(rows[i].ProductIDsJSON), &pids)
		if pids == nil {
			pids = []string{}
		}
		rows[i].ProductIDs = pids

		var tags []string
		_ = json.Unmarshal([]byte(rows[i].TagsJSON), &tags)
		if tags == nil {
			tags = []string{}
		}
		rows[i].Tags = tags
	}
	return rows
}
