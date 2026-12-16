package platform

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type adminReelDTO struct {
	ID                 uuid.UUID  `json:"id"`
	AuthorID           uuid.UUID  `json:"author_id"`
	AuthorName         string     `json:"author_name"`
	MerchantID         *uuid.UUID `json:"merchant_id"`
	MerchantName       string     `json:"merchant_name"`
	CountryID          *uuid.UUID `json:"country_id"`
	CountryCode        string     `json:"country_code"`
	PrimaryProductID   *uuid.UUID `json:"primary_product_id"`
	Title              string     `json:"title"`
	TitleBn            string     `json:"title_bn"`
	Caption            string     `json:"caption"`
	VideoURL           string     `json:"video_url"`
	ThumbnailURL       string     `json:"thumbnail_url"`
	ProductIDsJSON     string     `json:"-"`
	TagsJSON           string     `json:"-"`
	IsStory            bool       `json:"is_story"`
	Visibility         string     `json:"visibility"`
	MainFeedApproved   bool       `json:"main_feed_approved"`
	PromotionRequested bool       `json:"promotion_requested"`
	IsPromoted         bool       `json:"is_promoted"`
	AdCampaignID       *uuid.UUID `json:"ad_campaign_id"`
	PinOrder           int        `json:"pin_order"`
	StoreFeeMinor      int64      `json:"store_fee_minor"`
	ViewCount          int        `json:"view_count"`
	LikeCount          int        `json:"like_count"`
	ClickCount         int        `json:"click_count"`
	CartAddCount       int        `json:"cart_add_count"`
	Status             string     `json:"status"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	ProductIDs         []string   `json:"product_ids" gorm:"-"`
	Tags               []string   `json:"tags" gorm:"-"`
}

func (h *Handler) AdminListReelsV2(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var conds []string
	var args []interface{}

	if st := strings.TrimSpace(q.Get("status")); st != "" && st != "all" {
		conds = append(conds, "r.status = ?")
		args = append(args, st)
	}
	if midStr := strings.TrimSpace(q.Get("merchant_id")); midStr != "" {
		if mid, err := uuid.Parse(midStr); err == nil {
			conds = append(conds, "r.merchant_id = ?")
			args = append(args, mid)
		}
	}
	if cidStr := strings.TrimSpace(q.Get("country_id")); cidStr != "" && cidStr != "all" {
		if cid, err := uuid.Parse(cidStr); err == nil {
			conds = append(conds, "(r.country_id = ? OR m.country_id = ?)")
			args = append(args, cid, cid)
		}
	}
	if app := strings.TrimSpace(q.Get("approved")); app == "true" || app == "false" {
		conds = append(conds, "r.main_feed_approved = ?")
		args = append(args, app == "true")
	}
	if prom := strings.TrimSpace(q.Get("promoted")); prom == "true" || prom == "false" {
		conds = append(conds, "r.is_promoted = ?")
		args = append(args, prom == "true")
	}
	if preq := strings.TrimSpace(q.Get("promo_requested")); preq == "true" {
		conds = append(conds, "r.promotion_requested = true")
	}
	if search := strings.TrimSpace(q.Get("q")); search != "" {
		like := "%" + strings.ToLower(search) + "%"
		conds = append(conds, "(LOWER(r.title) LIKE ? OR LOWER(COALESCE(m.business_name,'')) LIKE ? OR LOWER(COALESCE(r.caption,'')) LIKE ?)")
		args = append(args, like, like, like)
	}

	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}

	var rows []adminReelDTO
	sql := `
		SELECT r.id, r.author_id, COALESCE(u.full_name, 'Admin') AS author_name,
		       r.merchant_id, COALESCE(m.business_name, '') AS merchant_name,
		       COALESCE(r.country_id, m.country_id) AS country_id,
		       COALESCE(c.code, '') AS country_code,
		       r.primary_product_id, r.title, COALESCE(r.title_bn, '') AS title_bn,
		       COALESCE(r.caption, '') AS caption, r.video_url, COALESCE(r.thumbnail_url, '') AS thumbnail_url,
		       COALESCE(array_to_json(r.product_ids), '[]')::text AS product_ids_json,
		       COALESCE(array_to_json(r.tags), '[]')::text AS tags_json,
		       r.is_story, r.visibility, r.main_feed_approved, r.promotion_requested,
		       r.is_promoted, r.ad_campaign_id, r.pin_order, r.store_fee_minor,
		       r.view_count, r.like_count, r.click_count, r.cart_add_count,
		       r.status, r.created_at, r.updated_at
		FROM shoppable_reels r
		LEFT JOIN users u ON u.id = r.author_id
		LEFT JOIN merchants m ON m.id = r.merchant_id
		LEFT JOIN countries c ON c.id = COALESCE(r.country_id, m.country_id)` + where + `
		ORDER BY r.pin_order DESC, r.is_promoted DESC, r.created_at DESC
		LIMIT 200`

	if err := h.db.WithContext(r.Context()).Raw(sql, args...).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to load reels")
		return
	}
	if rows == nil {
		rows = []adminReelDTO{}
	}
	response.Success(w, http.StatusOK, "", map[string]interface{}{
		"reels":    hydrateAdminReelArrays(rows),
		"settings": h.loadReelsPolicySettings(r.Context()),
	})
}

func (h *Handler) AdminGetReel(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid reel id")
		return
	}
	var rows []adminReelDTO
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT r.id, r.author_id, COALESCE(u.full_name, 'Admin') AS author_name,
		       r.merchant_id, COALESCE(m.business_name, '') AS merchant_name,
		       COALESCE(r.country_id, m.country_id) AS country_id,
		       COALESCE(c.code, '') AS country_code,
		       r.primary_product_id, r.title, COALESCE(r.title_bn, '') AS title_bn,
		       COALESCE(r.caption, '') AS caption, r.video_url, COALESCE(r.thumbnail_url, '') AS thumbnail_url,
		       COALESCE(array_to_json(r.product_ids), '[]')::text AS product_ids_json,
		       COALESCE(array_to_json(r.tags), '[]')::text AS tags_json,
		       r.is_story, r.visibility, r.main_feed_approved, r.promotion_requested,
		       r.is_promoted, r.ad_campaign_id, r.pin_order, r.store_fee_minor,
		       r.view_count, r.like_count, r.click_count, r.cart_add_count,
		       r.status, r.created_at, r.updated_at
		FROM shoppable_reels r
		LEFT JOIN users u ON u.id = r.author_id
		LEFT JOIN merchants m ON m.id = r.merchant_id
		LEFT JOIN countries c ON c.id = COALESCE(r.country_id, m.country_id)
		WHERE r.id = ? LIMIT 1`, id).Scan(&rows).Error
	if len(rows) == 0 {
		response.Error(w, http.StatusNotFound, "reel not found")
		return
	}
	hydrateAdminReelArrays(rows)
	response.Success(w, http.StatusOK, "", rows[0])
}

type adminReelWriteReq struct {
	MerchantID       string   `json:"merchant_id"`
	CountryID        string   `json:"country_id"`
	Title            string   `json:"title"`
	TitleBn          string   `json:"title_bn"`
	Caption          string   `json:"caption"`
	VideoURL         string   `json:"video_url"`
	ThumbnailURL     string   `json:"thumbnail_url"`
	ProductIDs       []string `json:"product_ids"`
	Tags             []string `json:"tags"`
	IsStory          bool     `json:"is_story"`
	Visibility       string   `json:"visibility"`
	MainFeedApproved bool     `json:"main_feed_approved"`
	IsPromoted       bool     `json:"is_promoted"`
	AdCampaignID     string   `json:"ad_campaign_id"`
	PinOrder         int      `json:"pin_order"`
	Status           string   `json:"status"`
}

func (h *Handler) AdminCreateReel(w http.ResponseWriter, r *http.Request) {
	var req adminReelWriteReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.VideoURL) == "" {
		response.Error(w, http.StatusBadRequest, "title and video_url are required")
		return
	}
	var merchID, countryID, adCampID, primaryProdID *uuid.UUID
	if m, err := uuid.Parse(strings.TrimSpace(req.MerchantID)); err == nil && m != uuid.Nil {
		merchID = &m
		var mcStr string
		if err := h.db.Raw(`SELECT COALESCE(country_id::text, '') FROM merchants WHERE id = ? LIMIT 1`, m).Scan(&mcStr).Error; err == nil {
			if parsed, pErr := uuid.Parse(strings.TrimSpace(mcStr)); pErr == nil && parsed != uuid.Nil {
				countryID = &parsed
			}
		}
	}
	if c, err := uuid.Parse(strings.TrimSpace(req.CountryID)); err == nil && c != uuid.Nil {
		countryID = &c
	}
	if a, err := uuid.Parse(strings.TrimSpace(req.AdCampaignID)); err == nil && a != uuid.Nil {
		adCampID = &a
	}
	pIDs := parseUUIDSlice(req.ProductIDs)
	if len(pIDs) > 0 {
		p := pIDs[0]
		primaryProdID = &p
	}
	status := strings.TrimSpace(req.Status)
	if status != "draft" && status != "archived" && status != "rejected" {
		status = "published"
	}
	vis := normalizeVisibility(req.Visibility, "public_and_store")
	var expiresAt *time.Time
	if req.IsStory {
		t := time.Now().UTC().Add(24 * time.Hour)
		expiresAt = &t
	}
	id := uuid.New()
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO shoppable_reels (
			id, author_id, merchant_id, country_id, primary_product_id,
			title, title_bn, caption, video_url, thumbnail_url,
			product_ids, tags, is_story, expires_at,
			visibility, main_feed_approved, is_promoted, ad_campaign_id, pin_order, status
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?,
		        COALESCE(string_to_array(NULLIF(CAST(? AS text), ''), ',')::uuid[], '{}'::uuid[]),
		        COALESCE(string_to_array(NULLIF(CAST(? AS text), ''), ','), '{}'::text[]),
		        ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, middleware.GetUserID(r), merchID, countryID, primaryProdID,
		strings.TrimSpace(req.Title), strings.TrimSpace(req.TitleBn), strings.TrimSpace(req.Caption),
		strings.TrimSpace(req.VideoURL), strings.TrimSpace(req.ThumbnailURL),
		uuidSliceCSV(pIDs), strings.Join(req.Tags, ","),
		req.IsStory, expiresAt, vis, req.MainFeedApproved, req.IsPromoted, adCampID, req.PinOrder, status,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to create reel")
		return
	}
	response.Success(w, http.StatusCreated, "Reel created", map[string]interface{}{"id": id})
}

func (h *Handler) AdminUpdateReel(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid reel id")
		return
	}
	var req adminReelWriteReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.VideoURL) == "" {
		response.Error(w, http.StatusBadRequest, "title and video_url are required")
		return
	}
	var merchID, countryID, adCampID, primaryProdID *uuid.UUID
	if m, err := uuid.Parse(strings.TrimSpace(req.MerchantID)); err == nil && m != uuid.Nil {
		merchID = &m
		var mcStr string
		if err := h.db.Raw(`SELECT COALESCE(country_id::text, '') FROM merchants WHERE id = ? LIMIT 1`, m).Scan(&mcStr).Error; err == nil {
			if parsed, pErr := uuid.Parse(strings.TrimSpace(mcStr)); pErr == nil && parsed != uuid.Nil {
				countryID = &parsed
			}
		}
	}
	if c, err := uuid.Parse(strings.TrimSpace(req.CountryID)); err == nil && c != uuid.Nil {
		countryID = &c
	}
	if a, err := uuid.Parse(strings.TrimSpace(req.AdCampaignID)); err == nil && a != uuid.Nil {
		adCampID = &a
	}
	pIDs := parseUUIDSlice(req.ProductIDs)
	if len(pIDs) > 0 {
		p := pIDs[0]
		primaryProdID = &p
	}
	status := strings.TrimSpace(req.Status)
	if status != "draft" && status != "archived" && status != "rejected" {
		status = "published"
	}
	vis := normalizeVisibility(req.Visibility, "public_and_store")

	if err := h.db.WithContext(r.Context()).Exec(`
		UPDATE shoppable_reels
		SET merchant_id = ?, country_id = ?, primary_product_id = ?,
		    title = ?, title_bn = ?, caption = ?, video_url = ?, thumbnail_url = ?,
		    product_ids = COALESCE(string_to_array(NULLIF(CAST(? AS text), ''), ',')::uuid[], '{}'::uuid[]),
		    tags = COALESCE(string_to_array(NULLIF(CAST(? AS text), ''), ','), '{}'::text[]),
		    is_story = ?, visibility = ?, main_feed_approved = ?, is_promoted = ?,
		    ad_campaign_id = ?, pin_order = ?, status = ?, updated_at = now()
		WHERE id = ?`,
		merchID, countryID, primaryProdID,
		strings.TrimSpace(req.Title), strings.TrimSpace(req.TitleBn), strings.TrimSpace(req.Caption),
		strings.TrimSpace(req.VideoURL), strings.TrimSpace(req.ThumbnailURL),
		uuidSliceCSV(pIDs), strings.Join(req.Tags, ","),
		req.IsStory, vis, req.MainFeedApproved, req.IsPromoted, adCampID, req.PinOrder, status, id,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to update reel")
		return
	}
	response.Success(w, http.StatusOK, "Reel updated", map[string]interface{}{"id": id})
}

func (h *Handler) AdminDeleteReel(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid reel id")
		return
	}
	_ = h.db.WithContext(r.Context()).Exec(`DELETE FROM shoppable_reels WHERE id = ?`, id).Error
	response.Success(w, http.StatusOK, "Reel deleted", map[string]interface{}{"deleted": true})
}

func (h *Handler) AdminModerateReel(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid reel id")
		return
	}
	var req struct {
		MainFeedApproved   *bool   `json:"main_feed_approved"`
		IsPromoted         *bool   `json:"is_promoted"`
		PromotionRequested *bool   `json:"promotion_requested"`
		AdCampaignID       *string `json:"ad_campaign_id"`
		PinOrder           *int    `json:"pin_order"`
		Visibility         *string `json:"visibility"`
		Status             *string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	updates := map[string]interface{}{"updated_at": time.Now().UTC()}
	if req.MainFeedApproved != nil {
		updates["main_feed_approved"] = *req.MainFeedApproved
		if *req.MainFeedApproved {
			updates["visibility"] = "public_and_store"
		}
	}
	if req.IsPromoted != nil {
		updates["is_promoted"] = *req.IsPromoted
		if *req.IsPromoted {
			updates["main_feed_approved"] = true
			updates["visibility"] = "public_and_store"
			updates["promotion_requested"] = false
		}
	}
	if req.PromotionRequested != nil {
		updates["promotion_requested"] = *req.PromotionRequested
	}
	if req.PinOrder != nil {
		updates["pin_order"] = *req.PinOrder
	}
	if req.Visibility != nil {
		updates["visibility"] = normalizeVisibility(*req.Visibility, "public_and_store")
	}
	if req.Status != nil {
		st := strings.TrimSpace(*req.Status)
		if st == "draft" || st == "published" || st == "archived" || st == "rejected" {
			updates["status"] = st
		}
	}
	if req.AdCampaignID != nil {
		raw := strings.TrimSpace(*req.AdCampaignID)
		if raw == "" {
			updates["ad_campaign_id"] = nil
		} else if parsed, pErr := uuid.Parse(raw); pErr == nil {
			updates["ad_campaign_id"] = parsed
		}
	}
	if err := h.db.WithContext(r.Context()).Table("shoppable_reels").Where("id = ?", id).Updates(updates).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to update moderation settings")
		return
	}
	response.Success(w, http.StatusOK, "Moderation updated", map[string]interface{}{"id": id})
}
