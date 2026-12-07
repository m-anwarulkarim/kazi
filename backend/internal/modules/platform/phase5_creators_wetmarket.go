package platform

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

var slugCleanRe = regexp.MustCompile(`[^a-z0-9-]+`)

func sanitizeSlug(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, " ", "-")
	s = slugCleanRe.ReplaceAllString(s, "")
	s = strings.Trim(s, "-")
	return s
}

func (h *Handler) RegisterPhase5CreatorsAndWetMarketRoutes(api chi.Router, authMw, optMw func(http.Handler) http.Handler) {
	// Creator Storefronts & Affiliate Growth
	api.Route("/creators", func(c chi.Router) {
		c.With(optMw).Get("/", h.ListActiveCreators)
		c.With(optMw).Get("/{slug}", h.GetCreatorStorefront)
		c.With(optMw).Post("/{slug}/track", h.TrackCreatorAffiliateEvent)

		c.Group(func(p chi.Router) {
			p.Use(authMw)
			p.Post("/{slug}/follow", h.ToggleCreatorFollow)
			p.Get("/me/dashboard", h.GetMyCreatorDashboard)
			p.Post("/me/onboard", h.UpsertMyCreatorStorefront)
			p.Post("/me/products", h.AddCreatorCuratedProduct)
			p.Delete("/me/products/{productId}", h.RemoveCreatorCuratedProduct)
		})
	})

	// Wet-Market / à¦•à¦¾à¦à¦šà¦¾à¦¬à¦¾à¦œà¦¾à¦° Customer Flow
	api.Route("/fresh-market", func(fm chi.Router) {
		fm.Use(authMw)
		fm.Get("/orders", h.ListMyFreshMarketOrders)
		fm.Post("/orders", h.CreateFreshMarketOrder)
		fm.Post("/orders/{id}/confirm-weight", h.ConfirmFreshMarketActualTotal)
		fm.Post("/orders/{id}/cancel", h.CancelFreshMarketOrder)
	})
}

func (h *Handler) RegisterPhase5DriverWetMarketRoutes(d chi.Router) {
	d.Get("/drivers/fresh-market", h.DriverListFreshMarketOrders)
	d.Post("/drivers/fresh-market/{id}/claim", h.DriverClaimFreshMarketOrder)
	d.Put("/drivers/fresh-market/{id}/weight-adjust", h.DriverWeightAdjustFreshMarketOrder)
	d.Put("/drivers/fresh-market/{id}/status", h.DriverUpdateFreshMarketStatus)
}

func (h *Handler) RegisterPhase5AdminCreatorsAndWetMarketRoutes(p chi.Router) {
	p.Get("/creators", h.AdminListCreators)
	p.Patch("/creators/{id}/status", h.AdminUpdateCreatorStatus)
	p.Get("/fresh-market", h.AdminListFreshMarketOrders)
}

// â”€â”€ Creator Storefronts & Affiliate Commission â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€

func (h *Handler) ListActiveCreators(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		ID             uuid.UUID `json:"id"`
		UserID         uuid.UUID `json:"user_id"`
		Name           string    `json:"name"`
		Slug           string    `json:"slug"`
		Bio            string    `json:"bio"`
		AvatarURL      string    `json:"avatar_url"`
		Specialty      string    `json:"specialty"`
		FollowerCount  int       `json:"follower_count"`
		CommissionRate float64   `json:"commission_rate"`
		CuratedCount   int       `json:"curated_count"`
	}
	_ = h.db.Raw(`
		SELECT c.id, c.user_id, COALESCE(c.name, u.full_name, 'Creator') AS name,
		       c.slug, COALESCE(c.bio, '') AS bio, COALESCE(c.avatar_url, '') AS avatar_url,
		       COALESCE(c.specialty, '') AS specialty, c.follower_count,
		       COALESCE(c.commission_rate, 5.0) AS commission_rate,
		       (SELECT COUNT(*) FROM creator_curated_products cp WHERE cp.creator_id = c.id) AS curated_count
		FROM creator_storefronts c
		LEFT JOIN users u ON u.id = c.user_id
		WHERE c.is_active = true
		ORDER BY c.follower_count DESC, c.created_at DESC
		LIMIT 40
	`).Scan(&rows).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"creators": rows})
}

func (h *Handler) GetCreatorStorefront(w http.ResponseWriter, r *http.Request) {
	slug := sanitizeSlug(chi.URLParam(r, "slug"))
	uid := middleware.GetUserID(r)

	var creator struct {
		ID             uuid.UUID `json:"id"`
		UserID         uuid.UUID `json:"user_id"`
		Name           string    `json:"name"`
		Slug           string    `json:"slug"`
		Bio            string    `json:"bio"`
		AvatarURL      string    `json:"avatar_url"`
		CoverURL       string    `json:"cover_url"`
		Specialty      string    `json:"specialty"`
		FollowerCount  int       `json:"follower_count"`
		CommissionRate float64   `json:"commission_rate"`
		TotalEarned    int64     `json:"total_earned"`
		IsActive       bool      `json:"is_active"`
		FollowingByMe  bool      `json:"following_by_me"`
	}
	if err := h.db.Raw(`
		SELECT c.id, c.user_id, COALESCE(c.name, 'Creator') AS name, c.slug,
		       COALESCE(c.bio, '') AS bio, COALESCE(c.avatar_url, '') AS avatar_url,
		       COALESCE(c.cover_url, '') AS cover_url, COALESCE(c.specialty, '') AS specialty,
		       c.follower_count, COALESCE(c.commission_rate, 5.0) AS commission_rate,
		       c.total_earned, c.is_active,
		       CASE WHEN ? <> '00000000-0000-0000-0000-000000000000'::uuid
		            THEN EXISTS(SELECT 1 FROM creator_follows cf WHERE cf.creator_id = c.id AND cf.user_id = ?)
		            ELSE false END AS following_by_me
		FROM creator_storefronts c
		WHERE c.slug = ? AND c.is_active = true
	`, uid, uid, slug).Scan(&creator).Error; err != nil || creator.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "creator storefront not found")
		return
	}

	var products []struct {
		ProductID    uuid.UUID `json:"product_id"`
		MerchantID   uuid.UUID `json:"merchant_id"`
		MerchantName string    `json:"merchant_name"`
		Name         string    `json:"name"`
		NameBn       string    `json:"name_bn"`
		Price        int64     `json:"price"`
		ImageURL     string    `json:"image_url"`
		Note         string    `json:"note"`
	}
	_ = h.db.Raw(`
		SELECT cp.product_id, p.merchant_id, COALESCE(m.business_name, 'Store') AS merchant_name,
		       p.name, COALESCE(p.name_bn, '') AS name_bn, p.price,
		       COALESCE(p.image_urls[1], '') AS image_url, COALESCE(cp.note, '') AS note
		FROM creator_curated_products cp
		JOIN products p ON p.id = cp.product_id AND p.deleted_at IS NULL
		JOIN merchants m ON m.id = p.merchant_id
		WHERE cp.creator_id = ?
		ORDER BY cp.sort_order ASC, cp.created_at DESC
	`, creator.ID).Scan(&products).Error

	response.Success(w, http.StatusOK, "", map[string]interface{}{
		"creator":  creator,
		"products": products,
	})
}

func (h *Handler) ToggleCreatorFollow(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	slug := sanitizeSlug(chi.URLParam(r, "slug"))
	var cidStr string
	if err := h.db.Raw(`SELECT id::text FROM creator_storefronts WHERE slug = ?`, slug).Scan(&cidStr).Error; err != nil || cidStr == "" {
		response.Error(w, http.StatusNotFound, "creator not found")
		return
	}
	cid, _ := uuid.Parse(cidStr)
	var exists bool
	_ = h.db.Raw(`SELECT EXISTS(SELECT 1 FROM creator_follows WHERE creator_id = ? AND user_id = ?)`, cid, uid).Scan(&exists).Error
	if exists {
		_ = h.db.Exec(`DELETE FROM creator_follows WHERE creator_id = ? AND user_id = ?`, cid, uid).Error
		_ = h.db.Exec(`UPDATE creator_storefronts SET follower_count = GREATEST(0, follower_count - 1) WHERE id = ?`, cid).Error
	} else {
		_ = h.db.Exec(`INSERT INTO creator_follows (creator_id, user_id) VALUES (?, ?) ON CONFLICT DO NOTHING`, cid, uid).Error
		_ = h.db.Exec(`UPDATE creator_storefronts SET follower_count = follower_count + 1 WHERE id = ?`, cid).Error
	}
	var count int
	_ = h.db.Raw(`SELECT follower_count FROM creator_storefronts WHERE id = ?`, cid).Scan(&count).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"following": !exists, "follower_count": count})
}

func (h *Handler) TrackCreatorAffiliateEvent(w http.ResponseWriter, r *http.Request) {
	slug := sanitizeSlug(chi.URLParam(r, "slug"))
	uid := middleware.GetUserID(r)
	var req struct {
		ProductID   string `json:"product_id"`
		EventType   string `json:"event_type"` // click | add_to_cart | purchase
		OrderID     string `json:"order_id"`
		OrderAmount int64  `json:"order_amount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.EventType != "click" && req.EventType != "add_to_cart" && req.EventType != "purchase" {
		req.EventType = "click"
	}

	var creator struct {
		ID             uuid.UUID
		CommissionRate float64
	}
	if err := h.db.Raw(`SELECT id, COALESCE(commission_rate, 5.0) AS commission_rate FROM creator_storefronts WHERE slug = ?`, slug).Scan(&creator).Error; err != nil || creator.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "creator not found")
		return
	}

	var prodID, orderID, visitorID *uuid.UUID
	if p, err := uuid.Parse(strings.TrimSpace(req.ProductID)); err == nil {
		prodID = &p
	}
	if o, err := uuid.Parse(strings.TrimSpace(req.OrderID)); err == nil {
		orderID = &o
	}
	if uid != uuid.Nil {
		visitorID = &uid
	}

	var commission int64
	if req.EventType == "purchase" && req.OrderAmount > 0 {
		commission = int64(float64(req.OrderAmount) * creator.CommissionRate / 100.0)
		_ = h.db.Exec(`UPDATE creator_storefronts SET total_earned = total_earned + ? WHERE id = ?`, commission, creator.ID).Error
	}

	_ = h.db.Exec(`
		INSERT INTO creator_affiliate_events (creator_id, product_id, visitor_user_id, event_type, order_id, order_amount, commission_amount)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, creator.ID, prodID, visitorID, req.EventType, orderID, req.OrderAmount, commission).Error

	response.Success(w, http.StatusOK, "", map[string]interface{}{"tracked": true, "commission_amount": commission})
}

func (h *Handler) GetMyCreatorDashboard(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var creator struct {
		ID             uuid.UUID `json:"id"`
		Name           string    `json:"name"`
		Slug           string    `json:"slug"`
		Bio            string    `json:"bio"`
		AvatarURL      string    `json:"avatar_url"`
		Specialty      string    `json:"specialty"`
		FollowerCount  int       `json:"follower_count"`
		CommissionRate float64   `json:"commission_rate"`
		TotalEarned    int64     `json:"total_earned"`
		IsActive       bool      `json:"is_active"`
	}
	_ = h.db.Raw(`
		SELECT id, COALESCE(name, '') AS name, slug, COALESCE(bio, '') AS bio,
		       COALESCE(avatar_url, '') AS avatar_url, COALESCE(specialty, '') AS specialty,
		       follower_count, COALESCE(commission_rate, 5.0) AS commission_rate,
		       total_earned, is_active
		FROM creator_storefronts WHERE user_id = ? LIMIT 1
	`, uid).Scan(&creator).Error

	if creator.ID == uuid.Nil {
		response.Success(w, http.StatusOK, "", map[string]interface{}{"onboarded": false})
		return
	}

	var stats struct {
		Clicks     int   `json:"clicks"`
		CartAdds   int   `json:"cart_adds"`
		Purchases  int   `json:"purchases"`
		Commission int64 `json:"commission"`
	}
	_ = h.db.Raw(`
		SELECT
		  COUNT(*) FILTER (WHERE event_type = 'click') AS clicks,
		  COUNT(*) FILTER (WHERE event_type = 'add_to_cart') AS cart_adds,
		  COUNT(*) FILTER (WHERE event_type = 'purchase') AS purchases,
		  COALESCE(SUM(commission_amount), 0) AS commission
		FROM creator_affiliate_events WHERE creator_id = ?
	`, creator.ID).Scan(&stats).Error

	var curated []struct {
		ProductID uuid.UUID `json:"product_id"`
		Name      string    `json:"name"`
		Price     int64     `json:"price"`
		Note      string    `json:"note"`
	}
	_ = h.db.Raw(`
		SELECT cp.product_id, p.name, p.price, COALESCE(cp.note, '') AS note
		FROM creator_curated_products cp
		JOIN products p ON p.id = cp.product_id
		WHERE cp.creator_id = ? ORDER BY cp.created_at DESC
	`, creator.ID).Scan(&curated).Error

	response.Success(w, http.StatusOK, "", map[string]interface{}{
		"onboarded": true,
		"creator":   creator,
		"stats":     stats,
		"curated":   curated,
	})
}

func (h *Handler) UpsertMyCreatorStorefront(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		Name      string `json:"name"`
		Slug      string `json:"slug"`
		Bio       string `json:"bio"`
		AvatarURL string `json:"avatar_url"`
		Specialty string `json:"specialty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "name is required")
		return
	}
	slug := sanitizeSlug(req.Slug)
	if slug == "" {
		slug = sanitizeSlug(req.Name) + "-" + uid.String()[:6]
	}

	var existingIDStr string
	_ = h.db.Raw(`SELECT id::text FROM creator_storefronts WHERE user_id = ? LIMIT 1`, uid).Scan(&existingIDStr).Error
	if existingID, err := uuid.Parse(existingIDStr); err == nil && existingID != uuid.Nil {
		_ = h.db.Exec(`
			UPDATE creator_storefronts SET name = ?, slug = ?, bio = ?, avatar_url = ?, specialty = ? WHERE id = ?
		`, strings.TrimSpace(req.Name), slug, strings.TrimSpace(req.Bio), strings.TrimSpace(req.AvatarURL), strings.TrimSpace(req.Specialty), existingID).Error
		response.Success(w, http.StatusOK, "", map[string]interface{}{"id": existingID, "slug": slug})
		return
	}

	newID := uuid.New()
	if err := h.db.Exec(`
		INSERT INTO creator_storefronts (id, user_id, name, slug, bio, avatar_url, specialty, commission_rate, is_active)
		VALUES (?, ?, ?, ?, ?, ?, ?, 6.0, true)
	`, newID, uid, strings.TrimSpace(req.Name), slug, strings.TrimSpace(req.Bio), strings.TrimSpace(req.AvatarURL), strings.TrimSpace(req.Specialty)).Error; err != nil {
		response.Error(w, http.StatusBadRequest, "slug already taken or invalid")
		return
	}
	response.Success(w, http.StatusCreated, "", map[string]interface{}{"id": newID, "slug": slug})
}

func (h *Handler) AddCreatorCuratedProduct(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		ProductID string `json:"product_id"`
		Note      string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	pid, err := uuid.Parse(strings.TrimSpace(req.ProductID))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid product_id")
		return
	}
	var cidStr string
	if err := h.db.Raw(`SELECT id::text FROM creator_storefronts WHERE user_id = ? LIMIT 1`, uid).Scan(&cidStr).Error; err != nil || cidStr == "" {
		response.Error(w, http.StatusBadRequest, "create your creator storefront first")
		return
	}
	cid, _ := uuid.Parse(cidStr)
	_ = h.db.Exec(`
		INSERT INTO creator_curated_products (creator_id, product_id, note)
		VALUES (?, ?, ?) ON CONFLICT (creator_id, product_id) DO UPDATE SET note = EXCLUDED.note
	`, cid, pid, strings.TrimSpace(req.Note)).Error
	response.Success(w, http.StatusCreated, "", map[string]interface{}{"creator_id": cid, "product_id": pid})
}

func (h *Handler) RemoveCreatorCuratedProduct(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	pid, err := uuid.Parse(chi.URLParam(r, "productId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid productId")
		return
	}
	_ = h.db.Exec(`
		DELETE FROM creator_curated_products
		WHERE product_id = ? AND creator_id IN (SELECT id FROM creator_storefronts WHERE user_id = ?)
	`, pid, uid).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"removed": true})
}

func (h *Handler) AdminListCreators(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		ID             uuid.UUID `json:"id"`
		Name           string    `json:"name"`
		Slug           string    `json:"slug"`
		Specialty      string    `json:"specialty"`
		FollowerCount  int       `json:"follower_count"`
		CommissionRate float64   `json:"commission_rate"`
		TotalEarned    int64     `json:"total_earned"`
		IsActive       bool      `json:"is_active"`
		CreatedAt      time.Time `json:"created_at"`
	}
	_ = h.db.Raw(`
		SELECT id, COALESCE(name, '') AS name, slug, COALESCE(specialty, '') AS specialty,
		       follower_count, COALESCE(commission_rate, 5.0) AS commission_rate, total_earned, is_active, created_at
		FROM creator_storefronts ORDER BY created_at DESC LIMIT 60
	`).Scan(&rows).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"creators": rows})
}

func (h *Handler) AdminUpdateCreatorStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req struct {
		IsActive       *bool    `json:"is_active"`
		CommissionRate *float64 `json:"commission_rate"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.IsActive != nil {
		_ = h.db.Exec(`UPDATE creator_storefronts SET is_active = ? WHERE id = ?`, *req.IsActive, id).Error
	}
	if req.CommissionRate != nil {
		_ = h.db.Exec(`UPDATE creator_storefronts SET commission_rate = ? WHERE id = ?`, *req.CommissionRate, id).Error
	}
	response.Success(w, http.StatusOK, "", map[string]interface{}{"id": id, "updated": true})
}

// â”€â”€ Wet-Market / à¦•à¦¾à¦à¦šà¦¾à¦¬à¦¾à¦œà¦¾à¦° Personal Shopper & Weight-Based Pricing â”€â”€â”€

type freshMarketOrderRow struct {
	ID                  uuid.UUID  `json:"id"`
	UserID              uuid.UUID  `json:"user_id"`
	CustomerName        string     `json:"customer_name"`
	ShopperID           *uuid.UUID `json:"shopper_id"`
	ShopperName         string     `json:"shopper_name"`
	MarketName          string     `json:"market_name"`
	ItemsJSON           string     `json:"-"`
	StallsJSON          string     `json:"-"`
	WeightAdjJSON       string     `json:"-"`
	EstimatedTotal      int64      `json:"estimated_total"`
	ActualTotal         int64      `json:"actual_total"`
	Status              string     `json:"status"`
	DeliverySlot        string     `json:"delivery_slot"`
	VoiceNoteURL        string     `json:"voice_note_url"`
	VoiceNoteTranscript string     `json:"voice_note_transcript"`
	ShopperNotes        string     `json:"shopper_notes"`
	CustomerConfirmedAt *time.Time `json:"customer_confirmed_at"`
	CreatedAt           time.Time  `json:"created_at"`
}

type freshMarketOrderResp struct {
	freshMarketOrderRow
	Items             interface{} `json:"items"`
	Stalls            interface{} `json:"stalls"`
	WeightAdjustments interface{} `json:"weight_adjustments"`
}

func hydrateFreshMarketRows(rows []freshMarketOrderRow) []freshMarketOrderResp {
	out := make([]freshMarketOrderResp, 0, len(rows))
	for _, r := range rows {
		var items, stalls, adj interface{}
		_ = json.Unmarshal([]byte(r.ItemsJSON), &items)
		_ = json.Unmarshal([]byte(r.StallsJSON), &stalls)
		_ = json.Unmarshal([]byte(r.WeightAdjJSON), &adj)
		if items == nil {
			items = []interface{}{}
		}
		if stalls == nil {
			stalls = []interface{}{}
		}
		if adj == nil {
			adj = []interface{}{}
		}
		out = append(out, freshMarketOrderResp{
			freshMarketOrderRow: r,
			Items:               items,
			Stalls:              stalls,
			WeightAdjustments:   adj,
		})
	}
	return out
}

func (h *Handler) ListMyFreshMarketOrders(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var rows []freshMarketOrderRow
	_ = h.db.Raw(`
		SELECT f.id, f.user_id, COALESCE(cu.full_name, 'Customer') AS customer_name,
		       f.shopper_id, COALESCE(su.full_name, '') AS shopper_name,
		       f.market_name, COALESCE(f.items, '[]'::jsonb)::text AS items_json,
		       COALESCE(f.stalls, '[]'::jsonb)::text AS stalls_json,
		       COALESCE(f.weight_adjustments, '[]'::jsonb)::text AS weight_adj_json,
		       COALESCE(f.estimated_total, 0) AS estimated_total,
		       COALESCE(f.actual_total, 0) AS actual_total,
		       f.status, COALESCE(f.delivery_slot, 'standard') AS delivery_slot,
		       COALESCE(f.voice_note_url, '') AS voice_note_url,
		       COALESCE(f.voice_note_transcript, '') AS voice_note_transcript,
		       COALESCE(f.shopper_notes, '') AS shopper_notes,
		       f.customer_confirmed_at, f.created_at
		FROM fresh_market_orders f
		LEFT JOIN users cu ON cu.id = f.user_id
		LEFT JOIN users su ON su.id = f.shopper_id
		WHERE f.user_id = ?
		ORDER BY f.created_at DESC LIMIT 30
	`, uid).Scan(&rows).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"orders": hydrateFreshMarketRows(rows)})
}

func (h *Handler) CreateFreshMarketOrder(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		MarketName     string        `json:"market_name"`
		DeliverySlot   string        `json:"delivery_slot"` // morning_express | standard | evening
		Items          []interface{} `json:"items"`
		Stalls         []string      `json:"stalls"`
		EstimatedTotal int64         `json:"estimated_total"`
		VoiceNoteURL   string        `json:"voice_note_url"`
		ShopperNotes   string        `json:"shopper_notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.MarketName) == "" || len(req.Items) == 0 {
		response.Error(w, http.StatusBadRequest, "market_name and items are required")
		return
	}
	if req.DeliverySlot == "" {
		req.DeliverySlot = "morning_express"
	}
	itemsJSON, _ := json.Marshal(req.Items)
	stallsJSON, _ := json.Marshal(req.Stalls)

	id := uuid.New()
	if err := h.db.Exec(`
		INSERT INTO fresh_market_orders (id, user_id, market_name, items, stalls, estimated_total, actual_total, status, delivery_slot, voice_note_url, shopper_notes)
		VALUES (?, ?, ?, ?::jsonb, ?::jsonb, ?, ?, 'pending', ?, ?, ?)
	`, id, uid, strings.TrimSpace(req.MarketName), string(itemsJSON), string(stallsJSON), req.EstimatedTotal, req.EstimatedTotal,
		req.DeliverySlot, strings.TrimSpace(req.VoiceNoteURL), strings.TrimSpace(req.ShopperNotes)).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to create fresh market order")
		return
	}
	response.Success(w, http.StatusCreated, "", map[string]interface{}{"id": id, "status": "pending", "estimated_total": req.EstimatedTotal})
}

func (h *Handler) ConfirmFreshMarketActualTotal(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid order id")
		return
	}
	res := h.db.Exec(`
		UPDATE fresh_market_orders
		SET status = 'confirmed', customer_confirmed_at = now(), updated_at = now()
		WHERE id = ? AND user_id = ? AND status = 'review'
	`, id, uid)
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusBadRequest, "order not in review state")
		return
	}
	response.Success(w, http.StatusOK, "", map[string]interface{}{"id": id, "status": "confirmed"})
}

func (h *Handler) CancelFreshMarketOrder(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid order id")
		return
	}
	_ = h.db.Exec(`
		UPDATE fresh_market_orders SET status = 'cancelled', updated_at = now()
		WHERE id = ? AND user_id = ? AND status IN ('pending','review')
	`, id, uid).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"id": id, "status": "cancelled"})
}

func (h *Handler) DriverListFreshMarketOrders(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var rows []freshMarketOrderRow
	_ = h.db.Raw(`
		SELECT f.id, f.user_id, COALESCE(cu.full_name, 'Customer') AS customer_name,
		       f.shopper_id, COALESCE(su.full_name, '') AS shopper_name,
		       f.market_name, COALESCE(f.items, '[]'::jsonb)::text AS items_json,
		       COALESCE(f.stalls, '[]'::jsonb)::text AS stalls_json,
		       COALESCE(f.weight_adjustments, '[]'::jsonb)::text AS weight_adj_json,
		       COALESCE(f.estimated_total, 0) AS estimated_total,
		       COALESCE(f.actual_total, 0) AS actual_total,
		       f.status, COALESCE(f.delivery_slot, 'standard') AS delivery_slot,
		       COALESCE(f.voice_note_url, '') AS voice_note_url,
		       COALESCE(f.voice_note_transcript, '') AS voice_note_transcript,
		       COALESCE(f.shopper_notes, '') AS shopper_notes,
		       f.customer_confirmed_at, f.created_at
		FROM fresh_market_orders f
		LEFT JOIN users cu ON cu.id = f.user_id
		LEFT JOIN users su ON su.id = f.shopper_id
		WHERE f.status = 'pending' OR f.shopper_id = ?
		ORDER BY f.created_at DESC LIMIT 40
	`, uid).Scan(&rows).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"orders": hydrateFreshMarketRows(rows)})
}

func (h *Handler) DriverClaimFreshMarketOrder(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid order id")
		return
	}
	res := h.db.Exec(`
		UPDATE fresh_market_orders
		SET shopper_id = ?, status = 'shopping', updated_at = now()
		WHERE id = ? AND status = 'pending'
	`, uid, id)
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusBadRequest, "order already claimed or unavailable")
		return
	}
	response.Success(w, http.StatusOK, "", map[string]interface{}{"id": id, "status": "shopping", "shopper_id": uid})
}

func (h *Handler) DriverWeightAdjustFreshMarketOrder(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid order id")
		return
	}
	var req struct {
		ActualTotal         int64         `json:"actual_total"`
		WeightAdjustments   []interface{} `json:"weight_adjustments"`
		VoiceNoteURL        string        `json:"voice_note_url"`
		VoiceNoteTranscript string        `json:"voice_note_transcript"`
		ShopperNotes        string        `json:"shopper_notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ActualTotal <= 0 {
		response.Error(w, http.StatusBadRequest, "actual_total > 0 is required")
		return
	}
	adjJSON, _ := json.Marshal(req.WeightAdjustments)
	_ = h.db.Exec(`
		UPDATE fresh_market_orders
		SET actual_total = ?, weight_adjustments = ?::jsonb,
		    voice_note_url = COALESCE(NULLIF(?, ''), voice_note_url),
		    voice_note_transcript = COALESCE(NULLIF(?, ''), voice_note_transcript),
		    shopper_notes = COALESCE(NULLIF(?, ''), shopper_notes),
		    status = 'review', updated_at = now()
		WHERE id = ? AND (shopper_id = ? OR shopper_id IS NULL)
	`, req.ActualTotal, string(adjJSON), req.VoiceNoteURL, req.VoiceNoteTranscript, req.ShopperNotes, id, uid).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"id": id, "status": "review", "actual_total": req.ActualTotal})
}

func (h *Handler) DriverUpdateFreshMarketStatus(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid order id")
		return
	}
	var req struct {
		Status string `json:"status"` // delivering | delivered
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || (req.Status != "delivering" && req.Status != "delivered") {
		response.Error(w, http.StatusBadRequest, "status must be delivering or delivered")
		return
	}
	_ = h.db.Exec(`
		UPDATE fresh_market_orders SET status = ?, updated_at = now()
		WHERE id = ? AND shopper_id = ?
	`, req.Status, id, uid).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"id": id, "status": req.Status})
}

func (h *Handler) AdminListFreshMarketOrders(w http.ResponseWriter, r *http.Request) {
	var rows []freshMarketOrderRow
	_ = h.db.Raw(`
		SELECT f.id, f.user_id, COALESCE(cu.full_name, 'Customer') AS customer_name,
		       f.shopper_id, COALESCE(su.full_name, '') AS shopper_name,
		       f.market_name, COALESCE(f.items, '[]'::jsonb)::text AS items_json,
		       COALESCE(f.stalls, '[]'::jsonb)::text AS stalls_json,
		       COALESCE(f.weight_adjustments, '[]'::jsonb)::text AS weight_adj_json,
		       COALESCE(f.estimated_total, 0) AS estimated_total,
		       COALESCE(f.actual_total, 0) AS actual_total,
		       f.status, COALESCE(f.delivery_slot, 'standard') AS delivery_slot,
		       COALESCE(f.voice_note_url, '') AS voice_note_url,
		       COALESCE(f.voice_note_transcript, '') AS voice_note_transcript,
		       COALESCE(f.shopper_notes, '') AS shopper_notes,
		       f.customer_confirmed_at, f.created_at
		FROM fresh_market_orders f
		LEFT JOIN users cu ON cu.id = f.user_id
		LEFT JOIN users su ON su.id = f.shopper_id
		ORDER BY f.created_at DESC LIMIT 60
	`).Scan(&rows).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"orders": hydrateFreshMarketRows(rows)})
}
