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

type reelProductSummary struct {
	ID           uuid.UUID `json:"id"`
	MerchantID   uuid.UUID `json:"merchant_id"`
	MerchantName string    `json:"merchant_name"`
	Name         string    `json:"name"`
	NameBn       string    `json:"name_bn"`
	Price        int64     `json:"price"`
	ImageURL     string    `json:"image_url"`
}

func uuidSliceCSV(ids []uuid.UUID) string {
	strs := make([]string, 0, len(ids))
	for _, id := range ids {
		strs = append(strs, id.String())
	}
	return strings.Join(strs, ",")
}

func (h *Handler) hydrateProductsByIDs(ids []uuid.UUID) []reelProductSummary {
	if len(ids) == 0 {
		return []reelProductSummary{}
	}
	var out []reelProductSummary
	_ = h.db.Raw(`
		SELECT p.id, p.merchant_id, COALESCE(m.business_name, 'KAZI Store') AS merchant_name,
		       p.name, COALESCE(p.name_bn, '') AS name_bn, p.price,
		       COALESCE(p.image_urls[1], '') AS image_url
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id
		WHERE p.id = ANY(COALESCE(string_to_array(NULLIF(?, ''), ',')::uuid[], '{}'::uuid[])) AND p.deleted_at IS NULL
	`, uuidSliceCSV(ids)).Scan(&out).Error
	if out == nil {
		return []reelProductSummary{}
	}
	return out
}

func parseUUIDSlice(raw []string) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(raw))
	for _, s := range raw {
		if id, err := uuid.Parse(strings.TrimSpace(s)); err == nil {
			out = append(out, id)
		}
	}
	return out
}

// â”€â”€ Public & Customer Reels / Live / UGC Routes â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€

func (h *Handler) RegisterPhase5ReelsLiveRoutes(api chi.Router, authMw, optMw func(http.Handler) http.Handler) {
	api.Get("/public/hero-showcase", h.GetPublicHeroShowcase)

	api.Route("/reels", func(r chi.Router) {
		r.With(optMw).Get("/feed", h.GetReelsFeed)
		r.Post("/{id}/view", h.IncrementReelView)
		r.Post("/{id}/click", h.IncrementReelClick)
		r.Post("/{id}/cart-add", h.IncrementReelCartAdd)

		r.Group(func(p chi.Router) {
			p.Use(authMw)
			p.Post("/{id}/like", h.ToggleReelLike)
			p.Post("/ugc", h.SubmitUGCVideo)
			p.Get("/ugc/mine", h.ListMyUGCSubmissions)
		})
	})

	api.Route("/live-streams", func(r chi.Router) {
		r.With(optMw).Get("/", h.ListLiveStreams)
		r.With(optMw).Get("/{id}", h.GetLiveStreamDetail)
		r.Post("/{id}/join", h.JoinLiveStream)

		r.Group(func(p chi.Router) {
			p.Use(authMw)
			p.Post("/{id}/like", h.LikeLiveStream)
			p.Post("/{id}/comments", h.PostLiveStreamComment)
		})
	})
}

func (h *Handler) RegisterPhase5MerchantReelsRoutes(p chi.Router) {
	p.Get("/my/reels", h.MerchantListReels)
	p.Post("/my/reels", h.MerchantCreateReel)
	p.Get("/my/reels/{id}", h.MerchantGetReel)
	p.Put("/my/reels/{id}", h.MerchantUpdateReel)
	p.Delete("/my/reels/{id}", h.MerchantDeleteReel)

	p.Get("/my/live-streams", h.MerchantListLiveStreams)
	p.Post("/my/live-streams", h.MerchantCreateLiveStream)
	p.Patch("/my/live-streams/{id}/status", h.MerchantUpdateLiveStreamStatus)
}

func (h *Handler) RegisterPhase5AdminReelsRoutes(p chi.Router) {
	p.Get("/ugc", h.AdminListUGCSubmissions)
	p.Put("/ugc/{id}/review", h.AdminReviewUGCSubmission)
	p.Get("/reels", h.AdminListReelsV2)
	p.Post("/reels", h.AdminCreateReel)
	p.Get("/reels/settings", h.AdminGetReelsSettings)
	p.Put("/reels/settings", h.AdminUpdateReelsSettings)
	p.Get("/hero-showcase", h.AdminGetHeroShowcase)
	p.Put("/hero-showcase", h.AdminUpdateHeroShowcase)
	p.Get("/reels/{id}", h.AdminGetReel)
	p.Put("/reels/{id}", h.AdminUpdateReel)
	p.Delete("/reels/{id}", h.AdminDeleteReel)
	p.Patch("/reels/{id}/status", h.AdminUpdateReelStatus)
	p.Patch("/reels/{id}/moderation", h.AdminModerateReel)
}

// â”€â”€ Reels Feed & Interactions â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€

func (h *Handler) GetReelsFeed(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	q := r.URL.Query()
	onlyStories := q.Get("stories") == "true"

	var filterMerchantID, filterProductID, priorityReelID, filterCountryID uuid.UUID
	if v, err := uuid.Parse(strings.TrimSpace(q.Get("merchant_id"))); err == nil {
		filterMerchantID = v
	}
	if v, err := uuid.Parse(strings.TrimSpace(q.Get("product_id"))); err == nil {
		filterProductID = v
	}
	if v, err := uuid.Parse(strings.TrimSpace(q.Get("id"))); err == nil {
		priorityReelID = v
	}
	if v, err := uuid.Parse(strings.TrimSpace(q.Get("country_id"))); err == nil {
		filterCountryID = v
	} else if gc := middleware.GetGeoContext(r); gc != nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
		filterCountryID = gc.CountryID
	}

	type reelRow struct {
		ID               uuid.UUID  `json:"id"`
		AuthorID         uuid.UUID  `json:"author_id"`
		AuthorName       string     `json:"author_name"`
		MerchantID       *uuid.UUID `json:"merchant_id"`
		MerchantName     string     `json:"merchant_name"`
		CreatorID        *uuid.UUID `json:"creator_id"`
		CreatorSlug      string     `json:"creator_slug"`
		Title            string     `json:"title"`
		TitleBn          string     `json:"title_bn"`
		Caption          string     `json:"caption"`
		VideoURL         string     `json:"video_url"`
		ThumbnailURL     string     `json:"thumbnail_url"`
		ProductIDsJSON   string     `json:"-"`
		TagsJSON         string     `json:"-"`
		IsStory          bool       `json:"is_story"`
		Visibility       string     `json:"visibility"`
		MainFeedApproved bool       `json:"main_feed_approved"`
		IsPromoted       bool       `json:"is_promoted"`
		PinOrder         int        `json:"pin_order"`
		ViewCount        int        `json:"view_count"`
		LikeCount        int        `json:"like_count"`
		ShareCount       int        `json:"share_count"`
		ClickCount       int        `json:"click_count"`
		CartAddCount     int        `json:"cart_add_count"`
		LikedByMe        bool       `json:"liked_by_me"`
		CreatedAt        time.Time  `json:"created_at"`
	}

	args := []interface{}{uid, uid}
	sql := `
		SELECT r.id, r.author_id, COALESCE(u.full_name, 'Creator') AS author_name,
		       r.merchant_id, COALESCE(m.business_name, '') AS merchant_name,
		       r.creator_id, COALESCE(c.slug, '') AS creator_slug,
		       r.title, COALESCE(r.title_bn, '') AS title_bn,
		       COALESCE(r.caption, '') AS caption, r.video_url,
		       COALESCE(r.thumbnail_url, '') AS thumbnail_url,
		       COALESCE(array_to_json(r.product_ids), '[]')::text AS product_ids_json,
		       COALESCE(array_to_json(r.tags), '[]')::text AS tags_json,
		       r.is_story, r.visibility, r.main_feed_approved, r.is_promoted, r.pin_order,
		       r.view_count, r.like_count, r.share_count, r.click_count, r.cart_add_count,
		       CASE WHEN ? <> '00000000-0000-0000-0000-000000000000'::uuid
		            THEN EXISTS(SELECT 1 FROM reel_likes rl WHERE rl.reel_id = r.id AND rl.user_id = ?)
		            ELSE false END AS liked_by_me,
		       r.created_at
		FROM shoppable_reels r
		LEFT JOIN users u ON u.id = r.author_id
		LEFT JOIN merchants m ON m.id = r.merchant_id
		LEFT JOIN creator_storefronts c ON c.id = r.creator_id
		WHERE r.status = 'published'
		  AND (r.expires_at IS NULL OR r.expires_at > now())
	`
	if onlyStories {
		sql += ` AND r.is_story = true`
	}

	var orderBy string
	if filterMerchantID != uuid.Nil {
		// Store-scoped mode: strictly this store's published non-hidden reels (always visible on Storefront).
		sql += ` AND r.merchant_id = ? AND r.visibility IN ('public_and_store', 'store_only')`
		args = append(args, filterMerchantID)
		if filterProductID != uuid.Nil {
			sql += ` AND (r.primary_product_id = ? OR ? = ANY(COALESCE(r.product_ids, '{}'::uuid[])))`
			args = append(args, filterProductID, filterProductID)
		}
		if priorityReelID != uuid.Nil {
			orderBy = ` ORDER BY (r.id = ?) DESC, r.pin_order DESC, r.created_at DESC`
			args = append(args, priorityReelID)
		} else {
			orderBy = ` ORDER BY r.pin_order DESC, r.created_at DESC`
		}
	} else if filterProductID != uuid.Nil {
		// Direct product reel deep-link
		sql += ` AND r.visibility IN ('public_and_store', 'store_only') AND (r.primary_product_id = ? OR ? = ANY(COALESCE(r.product_ids, '{}'::uuid[])))`
		args = append(args, filterProductID, filterProductID)
		orderBy = ` ORDER BY r.pin_order DESC, r.created_at DESC`
	} else if priorityReelID != uuid.Nil {
		// Deep-linked specific reel + public feed below it
		policy := h.loadReelsPolicySettings(r.Context())
		whereExtra, baseOrder := buildPublicFeedFilterSQL(policy.PublicFeedMode)
		sql += ` AND (r.id = ? OR (1=1` + whereExtra + `))`
		args = append(args, priorityReelID)
		if filterCountryID != uuid.Nil {
			sql += ` AND (r.id = ? OR r.country_id IS NULL OR r.country_id = ?)`
			args = append(args, priorityReelID, filterCountryID)
		}
		orderBy = ` ORDER BY (r.id = ?) DESC, ` + strings.TrimPrefix(baseOrder, ` ORDER BY `)
		args = append(args, priorityReelID)
	} else {
		// Main Public Website Feed: governed 100% by Admin policy + active country scope.
		policy := h.loadReelsPolicySettings(r.Context())
		whereExtra, baseOrder := buildPublicFeedFilterSQL(policy.PublicFeedMode)
		sql += whereExtra
		if filterCountryID != uuid.Nil {
			sql += ` AND (r.country_id IS NULL OR r.country_id = ?)`
			args = append(args, filterCountryID)
		}
		orderBy = baseOrder
	}
	sql += orderBy + ` LIMIT 40`

	var rows []reelRow
	if err := h.db.Raw(sql, args...).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to load reels feed")
		return
	}

	type reelResp struct {
		reelRow
		Tags     []string             `json:"tags"`
		Products []reelProductSummary `json:"products"`
	}

	result := make([]reelResp, 0, len(rows))
	for _, row := range rows {
		var pIDStrs []string
		_ = json.Unmarshal([]byte(row.ProductIDsJSON), &pIDStrs)
		var tags []string
		_ = json.Unmarshal([]byte(row.TagsJSON), &tags)
		if tags == nil {
			tags = []string{}
		}
		result = append(result, reelResp{
			reelRow:  row,
			Tags:     tags,
			Products: h.hydrateProductsByIDs(parseUUIDSlice(pIDStrs)),
		})
	}
	response.Success(w, http.StatusOK, "", map[string]interface{}{"reels": result})
}

func (h *Handler) IncrementReelView(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid reel id")
		return
	}
	_ = h.db.Exec(`UPDATE shoppable_reels SET view_count = view_count + 1 WHERE id = ?`, id).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"counted": true})
}

func (h *Handler) IncrementReelCartAdd(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid reel id")
		return
	}
	_ = h.db.Exec(`UPDATE shoppable_reels SET cart_add_count = cart_add_count + 1 WHERE id = ?`, id).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"counted": true})
}

func (h *Handler) ToggleReelLike(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid reel id")
		return
	}
	var exists bool
	_ = h.db.Raw(`SELECT EXISTS(SELECT 1 FROM reel_likes WHERE reel_id = ? AND user_id = ?)`, id, uid).Scan(&exists).Error
	if exists {
		_ = h.db.Exec(`DELETE FROM reel_likes WHERE reel_id = ? AND user_id = ?`, id, uid).Error
		_ = h.db.Exec(`UPDATE shoppable_reels SET like_count = GREATEST(0, like_count - 1) WHERE id = ?`, id).Error
	} else {
		_ = h.db.Exec(`INSERT INTO reel_likes (reel_id, user_id) VALUES (?, ?) ON CONFLICT DO NOTHING`, id, uid).Error
		_ = h.db.Exec(`UPDATE shoppable_reels SET like_count = like_count + 1 WHERE id = ?`, id).Error
	}
	var count int
	_ = h.db.Raw(`SELECT like_count FROM shoppable_reels WHERE id = ?`, id).Scan(&count).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"liked": !exists, "like_count": count})
}

// â”€â”€ UGC Submissions & Admin Moderation â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€

func (h *Handler) SubmitUGCVideo(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		Title        string `json:"title"`
		Caption      string `json:"caption"`
		VideoURL     string `json:"video_url"`
		ThumbnailURL string `json:"thumbnail_url"`
		ProductID    string `json:"product_id"`
		MerchantID   string `json:"merchant_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.VideoURL) == "" {
		response.Error(w, http.StatusBadRequest, "title and video_url are required")
		return
	}
	var prodID, merchID *uuid.UUID
	if p, err := uuid.Parse(strings.TrimSpace(req.ProductID)); err == nil {
		prodID = &p
	}
	if m, err := uuid.Parse(strings.TrimSpace(req.MerchantID)); err == nil {
		merchID = &m
	}
	newID := uuid.New()
	if err := h.db.Exec(`
		INSERT INTO ugc_submissions (id, user_id, merchant_id, product_id, title, caption, video_url, thumbnail_url)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, newID, uid, merchID, prodID, strings.TrimSpace(req.Title), strings.TrimSpace(req.Caption), strings.TrimSpace(req.VideoURL), strings.TrimSpace(req.ThumbnailURL)).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to submit UGC video")
		return
	}
	response.Success(w, http.StatusCreated, "", map[string]interface{}{"id": newID, "status": "pending"})
}

func (h *Handler) ListMyUGCSubmissions(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var rows []struct {
		ID           uuid.UUID  `json:"id"`
		Title        string     `json:"title"`
		Caption      string     `json:"caption"`
		VideoURL     string     `json:"video_url"`
		Status       string     `json:"status"`
		RewardPoints int        `json:"reward_points"`
		ReviewNote   string     `json:"review_note"`
		CreatedAt    time.Time  `json:"created_at"`
		ReviewedAt   *time.Time `json:"reviewed_at"`
	}
	_ = h.db.Raw(`
		SELECT id, title, caption, video_url, status, reward_points, review_note, created_at, reviewed_at
		FROM ugc_submissions WHERE user_id = ? ORDER BY created_at DESC LIMIT 30
	`, uid).Scan(&rows).Error
	if rows == nil {
		rows = append(rows, []struct {
			ID           uuid.UUID  `json:"id"`
			Title        string     `json:"title"`
			Caption      string     `json:"caption"`
			VideoURL     string     `json:"video_url"`
			Status       string     `json:"status"`
			RewardPoints int        `json:"reward_points"`
			ReviewNote   string     `json:"review_note"`
			CreatedAt    time.Time  `json:"created_at"`
			ReviewedAt   *time.Time `json:"reviewed_at"`
		}{}...)
	}
	response.Success(w, http.StatusOK, "", map[string]interface{}{"submissions": rows})
}

func (h *Handler) AdminListUGCSubmissions(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	sql := `
		SELECT g.id, g.user_id, COALESCE(u.full_name, u.phone, 'User') AS user_name,
		       g.product_id, COALESCE(p.name, '') AS product_name,
		       g.title, g.caption, g.video_url, g.status, g.reward_points, g.review_note, g.created_at
		FROM ugc_submissions g
		LEFT JOIN users u ON u.id = g.user_id
		LEFT JOIN products p ON p.id = g.product_id
		WHERE 1=1
	`
	args := []interface{}{}
	if status != "" {
		sql += ` AND g.status = ?`
		args = append(args, status)
	}
	sql += ` ORDER BY g.created_at DESC LIMIT 60`
	var rows []struct {
		ID           uuid.UUID  `json:"id"`
		UserID       uuid.UUID  `json:"user_id"`
		UserName     string     `json:"user_name"`
		ProductID    *uuid.UUID `json:"product_id"`
		ProductName  string     `json:"product_name"`
		Title        string     `json:"title"`
		Caption      string     `json:"caption"`
		VideoURL     string     `json:"video_url"`
		Status       string     `json:"status"`
		RewardPoints int        `json:"reward_points"`
		ReviewNote   string     `json:"review_note"`
		CreatedAt    time.Time  `json:"created_at"`
	}
	_ = h.db.Raw(sql, args...).Scan(&rows).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"submissions": rows})
}

func (h *Handler) AdminReviewUGCSubmission(w http.ResponseWriter, r *http.Request) {
	adminID := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid submission id")
		return
	}
	var req struct {
		Status       string `json:"status"` // approved | rejected
		RewardPoints int    `json:"reward_points"`
		ReviewNote   string `json:"review_note"`
		PublishReel  bool   `json:"publish_reel"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.Status != "approved" && req.Status != "rejected" {
		response.Error(w, http.StatusBadRequest, "status must be approved or rejected")
		return
	}
	if req.Status == "approved" && req.RewardPoints <= 0 {
		req.RewardPoints = 150
	}

	var sub struct {
		UserID       uuid.UUID
		MerchantID   *uuid.UUID
		ProductID    *uuid.UUID
		Title        string
		Caption      string
		VideoURL     string
		ThumbnailURL string
		Status       string
	}
	if err := h.db.Raw(`SELECT user_id, merchant_id, product_id, title, caption, video_url, thumbnail_url, status FROM ugc_submissions WHERE id = ?`, id).Scan(&sub).Error; err != nil || sub.UserID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "submission not found")
		return
	}

	_ = h.db.Exec(`
		UPDATE ugc_submissions
		SET status = ?, reward_points = ?, review_note = ?, reviewed_by = ?, reviewed_at = now()
		WHERE id = ?
	`, req.Status, req.RewardPoints, req.ReviewNote, adminID, id).Error

	// Award loyalty points & optionally publish as Shoppable Reel
	if req.Status == "approved" && sub.Status != "approved" {
		_ = h.db.Exec(`
			INSERT INTO loyalty_accounts (id, user_id, total_points, available_points, updated_at)
			VALUES (gen_random_uuid(), ?, ?, ?, now())
			ON CONFLICT (user_id) DO UPDATE SET
			    total_points = loyalty_accounts.total_points + EXCLUDED.total_points,
			    available_points = loyalty_accounts.available_points + EXCLUDED.available_points,
			    updated_at = now()
		`, sub.UserID, req.RewardPoints, req.RewardPoints).Error

		if req.PublishReel {
			pIDs := []uuid.UUID{}
			if sub.ProductID != nil {
				pIDs = append(pIDs, *sub.ProductID)
			}
			_ = h.db.Exec(`
				INSERT INTO shoppable_reels (author_id, merchant_id, title, caption, video_url, thumbnail_url, product_ids, status)
				VALUES (?, ?, ?, ?, ?, ?, COALESCE(string_to_array(NULLIF(?, ''), ',')::uuid[], '{}'::uuid[]), 'published')
			`, sub.UserID, sub.MerchantID, sub.Title, sub.Caption, sub.VideoURL, sub.ThumbnailURL, uuidSliceCSV(pIDs)).Error
		}
	}

	response.Success(w, http.StatusOK, "", map[string]interface{}{"id": id, "status": req.Status, "reward_points": req.RewardPoints})
}

// â”€â”€ Live Shopping Streams â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€

func (h *Handler) ListLiveStreams(w http.ResponseWriter, r *http.Request) {
	type streamRow struct {
		ID              uuid.UUID  `json:"id"`
		HostUserID      uuid.UUID  `json:"host_user_id"`
		HostName        string     `json:"host_name"`
		MerchantID      *uuid.UUID `json:"merchant_id"`
		MerchantName    string     `json:"merchant_name"`
		Title           string     `json:"title"`
		TitleBn         string     `json:"title_bn"`
		Description     string     `json:"description"`
		StreamURL       string     `json:"stream_url"`
		ThumbnailURL    string     `json:"thumbnail_url"`
		ProductIDsJSON  string     `json:"-"`
		PinnedProductID *uuid.UUID `json:"pinned_product_id"`
		ViewerCount     int        `json:"viewer_count"`
		PeakViewers     int        `json:"peak_viewers"`
		LikeCount       int        `json:"like_count"`
		Status          string     `json:"status"`
		ScheduledAt     time.Time  `json:"scheduled_at"`
		StartedAt       *time.Time `json:"started_at"`
	}

	var rows []streamRow
	_ = h.db.Raw(`
		SELECT s.id, s.host_user_id, COALESCE(u.full_name, 'Host') AS host_name,
		       s.merchant_id, COALESCE(m.business_name, '') AS merchant_name,
		       s.title, COALESCE(s.title_bn, '') AS title_bn,
		       COALESCE(s.description, '') AS description,
		       s.stream_url, COALESCE(s.thumbnail_url, '') AS thumbnail_url,
		       COALESCE(array_to_json(s.product_ids), '[]')::text AS product_ids_json,
		       s.pinned_product_id, s.viewer_count, s.peak_viewers, s.like_count,
		       s.status, s.scheduled_at, s.started_at
		FROM live_shopping_streams s
		LEFT JOIN users u ON u.id = s.host_user_id
		LEFT JOIN merchants m ON m.id = s.merchant_id
		WHERE s.status IN ('live', 'scheduled', 'ended')
		ORDER BY CASE s.status WHEN 'live' THEN 0 WHEN 'scheduled' THEN 1 ELSE 2 END, s.scheduled_at DESC
		LIMIT 30
	`).Scan(&rows).Error

	type streamResp struct {
		streamRow
		Products []reelProductSummary `json:"products"`
	}
	out := make([]streamResp, 0, len(rows))
	for _, row := range rows {
		var pIDStrs []string
		_ = json.Unmarshal([]byte(row.ProductIDsJSON), &pIDStrs)
		out = append(out, streamResp{
			streamRow: row,
			Products:  h.hydrateProductsByIDs(parseUUIDSlice(pIDStrs)),
		})
	}
	response.Success(w, http.StatusOK, "", map[string]interface{}{"streams": out})
}

func (h *Handler) GetLiveStreamDetail(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid stream id")
		return
	}
	var comments []struct {
		ID        uuid.UUID `json:"id"`
		UserID    uuid.UUID `json:"user_id"`
		UserName  string    `json:"user_name"`
		Message   string    `json:"message"`
		CreatedAt time.Time `json:"created_at"`
	}
	_ = h.db.Raw(`
		SELECT id, user_id, user_name, message, created_at
		FROM live_stream_comments WHERE stream_id = ?
		ORDER BY created_at DESC LIMIT 50
	`, id).Scan(&comments).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"stream_id": id, "comments": comments})
}

func (h *Handler) JoinLiveStream(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid stream id")
		return
	}
	_ = h.db.Exec(`
		UPDATE live_shopping_streams
		SET viewer_count = viewer_count + 1,
		    peak_viewers = GREATEST(peak_viewers, viewer_count + 1)
		WHERE id = ?
	`, id).Error
	var count int
	_ = h.db.Raw(`SELECT viewer_count FROM live_shopping_streams WHERE id = ?`, id).Scan(&count).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"viewer_count": count})
}

func (h *Handler) LikeLiveStream(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid stream id")
		return
	}
	_ = h.db.Exec(`UPDATE live_shopping_streams SET like_count = like_count + 1 WHERE id = ?`, id).Error
	var count int
	_ = h.db.Raw(`SELECT like_count FROM live_shopping_streams WHERE id = ?`, id).Scan(&count).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"like_count": count})
}

func (h *Handler) PostLiveStreamComment(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid stream id")
		return
	}
	var req struct {
		Message string `json:"message"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Message) == "" {
		response.Error(w, http.StatusBadRequest, "message is required")
		return
	}
	var userName string
	_ = h.db.Raw(`SELECT COALESCE(full_name, 'Viewer') FROM users WHERE id = ?`, uid).Scan(&userName).Error
	cid := uuid.New()
	_ = h.db.Exec(`
		INSERT INTO live_stream_comments (id, stream_id, user_id, user_name, message)
		VALUES (?, ?, ?, ?, ?)
	`, cid, id, uid, userName, strings.TrimSpace(req.Message)).Error
	response.Success(w, http.StatusCreated, "", map[string]interface{}{
		"id":         cid,
		"user_name":  userName,
		"message":    strings.TrimSpace(req.Message),
		"created_at": time.Now().UTC(),
	})
}

// â”€â”€ Merchant Reels & Live Stream Management â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€

func (h *Handler) MerchantListReels(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleStaff, merchantFixRoleAdmin) {
		return
	}
	var rows []struct {
		ID                 uuid.UUID `json:"id"`
		Title              string    `json:"title"`
		TitleBn            string    `json:"title_bn"`
		Caption            string    `json:"caption"`
		VideoURL           string    `json:"video_url"`
		ThumbnailURL       string    `json:"thumbnail_url"`
		ProductIDsJSON     string    `json:"-"`
		TagsJSON           string    `json:"-"`
		IsStory            bool      `json:"is_story"`
		Visibility         string    `json:"visibility"`
		MainFeedApproved   bool      `json:"main_feed_approved"`
		PromotionRequested bool      `json:"promotion_requested"`
		IsPromoted         bool      `json:"is_promoted"`
		PinOrder           int       `json:"pin_order"`
		ViewCount          int       `json:"view_count"`
		LikeCount          int       `json:"like_count"`
		ClickCount         int       `json:"click_count"`
		CartAddCount       int       `json:"cart_add_count"`
		Status             string    `json:"status"`
		CreatedAt          time.Time `json:"created_at"`
		ProductIDs         []string  `json:"product_ids" gorm:"-"`
		Tags               []string  `json:"tags" gorm:"-"`
	}
	_ = h.db.Raw(`
		SELECT id, title, COALESCE(title_bn, '') AS title_bn, COALESCE(caption, '') AS caption,
		       video_url, COALESCE(thumbnail_url, '') AS thumbnail_url,
		       COALESCE(array_to_json(product_ids), '[]')::text AS product_ids_json,
		       COALESCE(array_to_json(tags), '[]')::text AS tags_json,
		       is_story, visibility, main_feed_approved, promotion_requested, is_promoted, pin_order,
		       view_count, like_count, click_count, cart_add_count, status, created_at
		FROM shoppable_reels WHERE merchant_id = ? ORDER BY created_at DESC LIMIT 100
	`, acc.MerchantID).Scan(&rows).Error
	for i := range rows {
		_ = json.Unmarshal([]byte(rows[i].ProductIDsJSON), &rows[i].ProductIDs)
		if rows[i].ProductIDs == nil {
			rows[i].ProductIDs = []string{}
		}
		_ = json.Unmarshal([]byte(rows[i].TagsJSON), &rows[i].Tags)
		if rows[i].Tags == nil {
			rows[i].Tags = []string{}
		}
	}
	response.Success(w, http.StatusOK, "", map[string]interface{}{"reels": rows})
}

func (h *Handler) MerchantGetReel(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleStaff, merchantFixRoleAdmin) {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	var row struct {
		ID                 uuid.UUID `json:"id"`
		Title              string    `json:"title"`
		TitleBn            string    `json:"title_bn"`
		Caption            string    `json:"caption"`
		VideoURL           string    `json:"video_url"`
		ThumbnailURL       string    `json:"thumbnail_url"`
		ProductIDsJSON     string    `json:"-"`
		TagsJSON           string    `json:"-"`
		IsStory            bool      `json:"is_story"`
		Visibility         string    `json:"visibility"`
		MainFeedApproved   bool      `json:"main_feed_approved"`
		PromotionRequested bool      `json:"promotion_requested"`
		IsPromoted         bool      `json:"is_promoted"`
		PinOrder           int       `json:"pin_order"`
		Status             string    `json:"status"`
		ProductIDs         []string  `json:"product_ids" gorm:"-"`
		Tags               []string  `json:"tags" gorm:"-"`
	}
	if err := h.db.Raw(`
		SELECT id, title, COALESCE(title_bn, '') AS title_bn, COALESCE(caption, '') AS caption,
		       video_url, COALESCE(thumbnail_url, '') AS thumbnail_url,
		       COALESCE(array_to_json(product_ids), '[]')::text AS product_ids_json,
		       COALESCE(array_to_json(tags), '[]')::text AS tags_json,
		       is_story, visibility, main_feed_approved, promotion_requested, is_promoted, pin_order, status
		FROM shoppable_reels WHERE id = ? AND merchant_id = ? LIMIT 1
	`, id, acc.MerchantID).Scan(&row).Error; err != nil || row.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "reel not found")
		return
	}
	_ = json.Unmarshal([]byte(row.ProductIDsJSON), &row.ProductIDs)
	if row.ProductIDs == nil {
		row.ProductIDs = []string{}
	}
	_ = json.Unmarshal([]byte(row.TagsJSON), &row.Tags)
	if row.Tags == nil {
		row.Tags = []string{}
	}
	response.Success(w, http.StatusOK, "", row)
}

func (h *Handler) MerchantCreateReel(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleAdmin) {
		return
	}
	var req struct {
		Title              string   `json:"title"`
		TitleBn            string   `json:"title_bn"`
		Caption            string   `json:"caption"`
		VideoURL           string   `json:"video_url"`
		ThumbnailURL       string   `json:"thumbnail_url"`
		ProductIDs         []string `json:"product_ids"`
		Tags               []string `json:"tags"`
		IsStory            bool     `json:"is_story"`
		Visibility         string   `json:"visibility"`
		PromotionRequested bool     `json:"promotion_requested"`
		Status             string   `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.VideoURL) == "" {
		response.Error(w, http.StatusBadRequest, "title and video_url are required")
		return
	}
	var expiresAt *time.Time
	if req.IsStory {
		t := time.Now().UTC().Add(24 * time.Hour)
		expiresAt = &t
	}
	pIDs := parseUUIDSlice(req.ProductIDs)
	var primaryProdID *uuid.UUID
	if len(pIDs) > 0 {
		p := pIDs[0]
		primaryProdID = &p
	}
	var countryID *uuid.UUID
	_ = h.db.Raw(`SELECT country_id FROM merchants WHERE id = ? LIMIT 1`, acc.MerchantID).Scan(&countryID).Error

	policy := h.loadReelsPolicySettings(r.Context())
	vis := normalizeVisibility(req.Visibility, "store_only")
	if req.PromotionRequested {
		vis = "public_and_store"
	}
	mainApproved := !policy.RequireAdminApproval && vis == "public_and_store"
	status := "published"
	if strings.TrimSpace(req.Status) == "draft" {
		status = "draft"
	}

	tagsCSV := strings.Join(req.Tags, ",")
	id := uuid.New()
	if err := h.db.Exec(`
		INSERT INTO shoppable_reels (
			id, author_id, merchant_id, country_id, primary_product_id,
			title, title_bn, caption, video_url, thumbnail_url,
			product_ids, tags, is_story, expires_at,
			visibility, main_feed_approved, promotion_requested, store_fee_minor, status
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?,
		        COALESCE(string_to_array(NULLIF(CAST(? AS text), ''), ',')::uuid[], '{}'::uuid[]),
		        COALESCE(string_to_array(NULLIF(CAST(? AS text), ''), ','), '{}'::text[]),
		        ?, ?, ?, ?, ?, ?, ?)
	`, id, middleware.GetUserID(r), acc.MerchantID, countryID, primaryProdID,
		strings.TrimSpace(req.Title), strings.TrimSpace(req.TitleBn), strings.TrimSpace(req.Caption),
		strings.TrimSpace(req.VideoURL), strings.TrimSpace(req.ThumbnailURL),
		uuidSliceCSV(pIDs), tagsCSV, req.IsStory, expiresAt,
		vis, mainApproved, req.PromotionRequested, policy.StoreFeeMinor, status).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to create reel: "+err.Error())
		return
	}
	// Link primary tagged product if it has no reel yet
	if primaryProdID != nil {
		_ = h.db.Exec(`UPDATE products SET reel_id = COALESCE(reel_id, ?), video_url = CASE WHEN COALESCE(video_url, '') = '' THEN ? ELSE video_url END WHERE id = ? AND merchant_id = ?`,
			id, strings.TrimSpace(req.VideoURL), *primaryProdID, acc.MerchantID).Error
	}
	response.Success(w, http.StatusCreated, "", map[string]interface{}{"id": id, "status": status})
}

func (h *Handler) MerchantUpdateReel(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleAdmin) {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req struct {
		Title              string   `json:"title"`
		TitleBn            string   `json:"title_bn"`
		Caption            string   `json:"caption"`
		VideoURL           string   `json:"video_url"`
		ThumbnailURL       string   `json:"thumbnail_url"`
		ProductIDs         []string `json:"product_ids"`
		Tags               []string `json:"tags"`
		IsStory            bool     `json:"is_story"`
		Visibility         string   `json:"visibility"`
		PromotionRequested bool     `json:"promotion_requested"`
		Status             string   `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.VideoURL) == "" {
		response.Error(w, http.StatusBadRequest, "title and video_url are required")
		return
	}
	pIDs := parseUUIDSlice(req.ProductIDs)
	var primaryProdID *uuid.UUID
	if len(pIDs) > 0 {
		p := pIDs[0]
		primaryProdID = &p
	}
	vis := normalizeVisibility(req.Visibility, "store_only")
	if req.PromotionRequested {
		vis = "public_and_store"
	}
	status := "published"
	if strings.TrimSpace(req.Status) == "draft" {
		status = "draft"
	}
	res := h.db.Exec(`
		UPDATE shoppable_reels
		SET title = ?, title_bn = ?, caption = ?, video_url = ?, thumbnail_url = ?,
		    primary_product_id = ?,
		    product_ids = COALESCE(string_to_array(NULLIF(CAST(? AS text), ''), ',')::uuid[], '{}'::uuid[]),
		    tags = COALESCE(string_to_array(NULLIF(CAST(? AS text), ''), ','), '{}'::text[]),
		    is_story = ?, visibility = ?, promotion_requested = ?, status = ?, updated_at = now()
		WHERE id = ? AND merchant_id = ?
	`, strings.TrimSpace(req.Title), strings.TrimSpace(req.TitleBn), strings.TrimSpace(req.Caption),
		strings.TrimSpace(req.VideoURL), strings.TrimSpace(req.ThumbnailURL), primaryProdID,
		uuidSliceCSV(pIDs), strings.Join(req.Tags, ","),
		req.IsStory, vis, req.PromotionRequested, status, id, acc.MerchantID)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "failed to update reel")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "reel not found")
		return
	}
	response.Success(w, http.StatusOK, "Reel updated", map[string]interface{}{"id": id, "status": status})
}

func (h *Handler) MerchantDeleteReel(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleAdmin) {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	_ = h.db.Exec(`DELETE FROM shoppable_reels WHERE id = ? AND merchant_id = ?`, id, acc.MerchantID).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"deleted": true})
}

func (h *Handler) MerchantListLiveStreams(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleStaff) {
		return
	}
	var rows []struct {
		ID           uuid.UUID  `json:"id"`
		Title        string     `json:"title"`
		TitleBn      string     `json:"title_bn"`
		StreamURL    string     `json:"stream_url"`
		ThumbnailURL string     `json:"thumbnail_url"`
		ViewerCount  int        `json:"viewer_count"`
		PeakViewers  int        `json:"peak_viewers"`
		LikeCount    int        `json:"like_count"`
		Status       string     `json:"status"`
		ScheduledAt  time.Time  `json:"scheduled_at"`
		StartedAt    *time.Time `json:"started_at"`
		EndedAt      *time.Time `json:"ended_at"`
	}
	_ = h.db.Raw(`
		SELECT id, title, title_bn, stream_url, thumbnail_url, viewer_count, peak_viewers, like_count, status, scheduled_at, started_at, ended_at
		FROM live_shopping_streams WHERE merchant_id = ? ORDER BY created_at DESC LIMIT 30
	`, acc.MerchantID).Scan(&rows).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"streams": rows})
}

func (h *Handler) MerchantCreateLiveStream(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager) {
		return
	}
	var req struct {
		Title           string   `json:"title"`
		TitleBn         string   `json:"title_bn"`
		Description     string   `json:"description"`
		StreamURL       string   `json:"stream_url"`
		ThumbnailURL    string   `json:"thumbnail_url"`
		ProductIDs      []string `json:"product_ids"`
		PinnedProductID string   `json:"pinned_product_id"`
		ScheduledAt     string   `json:"scheduled_at"`
		GoLiveNow       bool     `json:"go_live_now"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.StreamURL) == "" {
		response.Error(w, http.StatusBadRequest, "title and stream_url are required")
		return
	}
	sched := time.Now().UTC()
	if req.ScheduledAt != "" {
		if parsed, err := time.Parse(time.RFC3339, req.ScheduledAt); err == nil {
			sched = parsed
		}
	}
	status := "scheduled"
	var startedAt *time.Time
	if req.GoLiveNow {
		status = "live"
		now := time.Now().UTC()
		startedAt = &now
	}
	var pinned *uuid.UUID
	if p, err := uuid.Parse(strings.TrimSpace(req.PinnedProductID)); err == nil {
		pinned = &p
	}
	pIDs := parseUUIDSlice(req.ProductIDs)
	id := uuid.New()
	if err := h.db.Exec(`
		INSERT INTO live_shopping_streams (id, host_user_id, merchant_id, title, title_bn, description, stream_url, thumbnail_url, product_ids, pinned_product_id, status, scheduled_at, started_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, COALESCE(string_to_array(NULLIF(CAST(? AS text), ''), ',')::uuid[], '{}'::uuid[]), ?, ?, ?, ?)
	`, id, middleware.GetUserID(r), acc.MerchantID, strings.TrimSpace(req.Title), strings.TrimSpace(req.TitleBn), strings.TrimSpace(req.Description),
		strings.TrimSpace(req.StreamURL), strings.TrimSpace(req.ThumbnailURL), uuidSliceCSV(pIDs), pinned, status, sched, startedAt).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to create live stream")
		return
	}
	response.Success(w, http.StatusCreated, "", map[string]interface{}{"id": id, "status": status})
}

func (h *Handler) MerchantUpdateLiveStreamStatus(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager) {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid stream id")
		return
	}
	var req struct {
		Status          string `json:"status"`
		PinnedProductID string `json:"pinned_product_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.PinnedProductID != "" {
		if pid, err := uuid.Parse(req.PinnedProductID); err == nil {
			_ = h.db.Exec(`UPDATE live_shopping_streams SET pinned_product_id = ? WHERE id = ? AND merchant_id = ?`, pid, id, acc.MerchantID).Error
		}
	}
	if req.Status == "live" {
		_ = h.db.Exec(`UPDATE live_shopping_streams SET status = 'live', started_at = COALESCE(started_at, now()) WHERE id = ? AND merchant_id = ?`, id, acc.MerchantID).Error
	} else if req.Status == "ended" || req.Status == "cancelled" {
		_ = h.db.Exec(`UPDATE live_shopping_streams SET status = ?, ended_at = now() WHERE id = ? AND merchant_id = ?`, req.Status, id, acc.MerchantID).Error
	}
	response.Success(w, http.StatusOK, "", map[string]interface{}{"id": id, "updated": true})
}

func (h *Handler) AdminListReels(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		ID           uuid.UUID `json:"id"`
		Title        string    `json:"title"`
		AuthorName   string    `json:"author_name"`
		MerchantName string    `json:"merchant_name"`
		ViewCount    int       `json:"view_count"`
		LikeCount    int       `json:"like_count"`
		CartAddCount int       `json:"cart_add_count"`
		Status       string    `json:"status"`
		CreatedAt    time.Time `json:"created_at"`
	}
	_ = h.db.Raw(`
		SELECT r.id, r.title, COALESCE(u.full_name, 'User') AS author_name,
		       COALESCE(m.business_name, '') AS merchant_name,
		       r.view_count, r.like_count, r.cart_add_count, r.status, r.created_at
		FROM shoppable_reels r
		LEFT JOIN users u ON u.id = r.author_id
		LEFT JOIN merchants m ON m.id = r.merchant_id
		ORDER BY r.created_at DESC LIMIT 60
	`).Scan(&rows).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"reels": rows})
}

func (h *Handler) AdminUpdateReelStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid reel id")
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	_ = h.db.Exec(`UPDATE shoppable_reels SET status = ? WHERE id = ?`, req.Status, id).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"id": id, "status": req.Status})
}
