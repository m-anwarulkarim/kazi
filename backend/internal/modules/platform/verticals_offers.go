// verticals_offers.go manages public and admin catalog offers across all SuperApp service verticals.
package platform

import (
	"context"
	crand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/localize"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

var validVerticalSlugs = map[string]bool{
	"home": true, "beauty": true, "laundry": true, "telehealth": true,
	"travel": true, "transport": true, "events": true, "charity": true,
}

var allowedVerticalDomainTables = map[string]bool{
	"home_service_bookings": true,
	"telehealth_sessions":   true,
	"event_tickets":         true,
	"transport_tickets":     true,
	"travel_bookings":       true,
}

var verticalsSchemaOnce sync.Once

func ensureVerticalsAdminSchema(db *gorm.DB) {
	if db == nil {
		return
	}
	verticalsSchemaOnce.Do(func() {
		_ = db.Exec(`ALTER TABLE service_bookings ADD COLUMN IF NOT EXISTS cancel_reason TEXT`).Error
		_ = db.Exec(`ALTER TABLE service_bookings ADD COLUMN IF NOT EXISTS driver_id UUID REFERENCES drivers(id) ON DELETE SET NULL`).Error
		_ = db.Exec(`ALTER TABLE service_bookings ADD COLUMN IF NOT EXISTS archived_at TIMESTAMPTZ`).Error
		_ = db.Exec(`ALTER TABLE service_bookings ADD COLUMN IF NOT EXISTS archived_by UUID REFERENCES users(id) ON DELETE SET NULL`).Error
		_ = db.Exec(`ALTER TABLE service_bookings ADD COLUMN IF NOT EXISTS archive_reason TEXT`).Error
		_ = db.Exec(`ALTER TABLE service_offers ADD COLUMN IF NOT EXISTS translations JSONB NOT NULL DEFAULT '{}'::jsonb`).Error
		_ = db.Exec(`CREATE INDEX IF NOT EXISTS idx_service_bookings_vertical_status_created ON service_bookings (vertical, status, created_at DESC)`).Error
	})
}

func generateShortVerticalCode(prefix string) string {
	b := make([]byte, 3)
	if _, err := crand.Read(b); err != nil {
		return fmt.Sprintf("%s-%06d", prefix, time.Now().UnixNano()%1000000)
	}
	return fmt.Sprintf("%s-%s", prefix, strings.ToUpper(hex.EncodeToString(b)))
}

func sanitizeMetadataJSON(raw map[string]interface{}) string {
	if raw == nil {
		return "{}"
	}
	b, err := json.Marshal(raw)
	if err != nil || len(b) == 0 || string(b) == "null" {
		return "{}"
	}
	return string(b)
}

func parseJSONObject(raw []byte) map[string]interface{} {
	out := map[string]interface{}{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &out)
	}
	return out
}

func parseStringSlice(raw []byte) []string {
	var out []string
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &out)
	}
	if out == nil {
		return []string{}
	}
	return out
}

func jsonStringSlice(raw []string) string {
	cleaned := make([]string, 0, len(raw))
	seen := make(map[string]bool, len(raw))
	for _, s := range raw {
		t := strings.ToUpper(strings.TrimSpace(s))
		if t != "" && !seen[t] {
			seen[t] = true
			cleaned = append(cleaned, t)
		}
	}
	b, _ := json.Marshal(cleaned)
	return string(b)
}

func mapHomeServiceType(vertical, category string) string {
	c := strings.ToLower(strings.TrimSpace(category))
	switch vertical {
	case "laundry":
		return "laundry"
	case "beauty":
		if strings.Contains(c, "massage") || strings.Contains(c, "spa") {
			return "massage"
		}
		return "beauty"
	default:
		switch c {
		case "cleaning", "plumbing", "electrical", "ac_repair":
			return c
		case "electrician":
			return "electrical"
		case "ac", "ac_servicing":
			return "ac_repair"
		default:
			return "cleaning"
		}
	}
}

func mapEventType(category string) string {
	switch strings.ToLower(strings.TrimSpace(category)) {
	case "movie", "concert", "theatre", "sports", "conference":
		return strings.ToLower(strings.TrimSpace(category))
	default:
		return "concert"
	}
}

func mapTransportType(category string) string {
	switch strings.ToLower(strings.TrimSpace(category)) {
	case "bus", "train", "metro", "ferry":
		return strings.ToLower(strings.TrimSpace(category))
	default:
		return "bus"
	}
}

func mapTravelType(category string) string {
	switch strings.ToLower(strings.TrimSpace(category)) {
	case "hotel", "flight", "tour_package":
		return strings.ToLower(strings.TrimSpace(category))
	default:
		return "tour_package"
	}
}

func mapTelehealthMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "video", "chat", "audio":
		return strings.ToLower(strings.TrimSpace(mode))
	default:
		return "video"
	}
}

func mapCharityType(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "roundup", "fixed", "voluntary":
		return strings.ToLower(strings.TrimSpace(kind))
	default:
		return "voluntary"
	}
}

func mapDomainStatus(domainTable, unified string) string {
	switch domainTable {
	case "telehealth_sessions":
		switch unified {
		case "confirmed":
			return "scheduled"
		case "in_progress", "completed", "cancelled":
			return unified
		default:
			return "scheduled"
		}
	case "event_tickets", "transport_tickets":
		switch unified {
		case "completed", "used":
			return "used"
		case "cancelled", "expired":
			return unified
		default:
			return "confirmed"
		}
	case "travel_bookings":
		switch unified {
		case "pending", "confirmed", "cancelled", "completed":
			return unified
		case "in_progress":
			return "confirmed"
		default:
			return "confirmed"
		}
	default:
		switch unified {
		case "pending", "confirmed", "in_progress", "completed", "cancelled":
			return unified
		default:
			return "confirmed"
		}
	}
}

func parseScheduledTime(raw string) time.Time {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Now().UTC()
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04", "2006-01-02 15:04"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC()
		}
	}
	return time.Now().UTC()
}

func extractVIPRowPrice(meta map[string]interface{}, seats []string, basePricePaisa int64) int64 {
	if len(seats) == 0 {
		return basePricePaisa
	}
	vipPrice := basePricePaisa
	if vp, ok := meta["vip_price_paisa"].(float64); ok && vp > 0 {
		vipPrice = int64(math.Round(vp))
	} else if vb, ok := meta["vip_price_bdt"].(float64); ok && vb > 0 {
		vipPrice = int64(math.Round(vb * 100))
	}
	vipRows := map[string]bool{}
	if arr, ok := meta["vip_rows"].([]interface{}); ok {
		for _, r := range arr {
			if rs, ok2 := r.(string); ok2 {
				vipRows[strings.ToUpper(strings.TrimSpace(rs))] = true
			}
		}
	}
	var total int64
	for _, seat := range seats {
		s := strings.ToUpper(strings.TrimSpace(seat))
		rowPrefix := ""
		if len(s) > 0 {
			rowPrefix = s[:1]
		}
		if vipRows[rowPrefix] {
			total += vipPrice
		} else {
			total += basePricePaisa
		}
	}
	return total
}

func (h *Handler) fetchOccupiedSeatsMap(ctx context.Context, offerIDs []uuid.UUID) map[uuid.UUID][]string {
	res := make(map[uuid.UUID][]string)
	if len(offerIDs) == 0 {
		return res
	}
	var rows []struct {
		OfferID    uuid.UUID
		SeatLabels []byte
	}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT offer_id, COALESCE(seat_labels, '[]'::jsonb) AS seat_labels
		FROM service_bookings
		WHERE offer_id IN ? AND status NOT IN ('cancelled', 'expired') AND jsonb_array_length(COALESCE(seat_labels, '[]'::jsonb)) > 0`,
		offerIDs,
	).Scan(&rows)
	for _, r := range rows {
		seats := parseStringSlice(r.SeatLabels)
		if len(seats) > 0 {
			res[r.OfferID] = append(res[r.OfferID], seats...)
		}
	}
	return res
}

type verticalOfferRow struct {
	ID              uuid.UUID `json:"id"`
	Vertical        string    `json:"vertical"`
	Category        string    `json:"category"`
	Title           string    `json:"title"`
	TitleBn         *string   `json:"title_bn"`
	Description     *string   `json:"description"`
	DescriptionBn   *string   `json:"description_bn"`
	ProviderName    string    `json:"provider_name"`
	ProviderNameBn  *string   `json:"provider_name_bn"`
	PricePaisa      int64     `json:"price_paisa"`
	DurationLabel   string    `json:"duration_label"`
	DurationLabelBn *string   `json:"duration_label_bn"`
	Badge           *string   `json:"badge"`
	BadgeBn         *string   `json:"badge_bn"`
	ImageURL        *string   `json:"image_url"`
	RatingAvg       float64   `json:"rating_avg"`
	RatingCount     int       `json:"rating_count"`
	BookingsCount   int       `json:"bookings_count"`
	TotalCapacity   *int      `json:"total_capacity"`
	MetadataRaw     []byte    `json:"-" gorm:"column:metadata"`
	TranslationsRaw []byte    `json:"-" gorm:"column:translations"`
	IsFeatured      bool      `json:"is_featured"`
	IsActive        bool      `json:"is_active"`
	SortOrder       int       `json:"sort_order"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func serializeOfferRow(r verticalOfferRow, occupied []string) map[string]interface{} {
	if occupied == nil {
		occupied = []string{}
	}
	var remaining *int
	if r.TotalCapacity != nil && *r.TotalCapacity > 0 {
		rem := *r.TotalCapacity - len(occupied)
		if len(occupied) == 0 && r.BookingsCount > 0 && (r.Vertical != "events" && r.Vertical != "transport") {
			rem = *r.TotalCapacity - r.BookingsCount
		}
		if rem < 0 {
			rem = 0
		}
		remaining = &rem
	}
	return map[string]interface{}{
		"id":                 r.ID,
		"vertical":           r.Vertical,
		"category":           r.Category,
		"title":              r.Title,
		"title_bn":           r.TitleBn,
		"description":        r.Description,
		"description_bn":     r.DescriptionBn,
		"provider_name":      r.ProviderName,
		"provider_name_bn":   r.ProviderNameBn,
		"price_paisa":        r.PricePaisa,
		"price_bdt":          float64(r.PricePaisa) / 100.0,
		"duration_label":     r.DurationLabel,
		"duration_label_bn":  r.DurationLabelBn,
		"badge":              r.Badge,
		"badge_bn":           r.BadgeBn,
		"image_url":          r.ImageURL,
		"rating_avg":         r.RatingAvg,
		"rating_count":       r.RatingCount,
		"bookings_count":     r.BookingsCount,
		"total_capacity":     r.TotalCapacity,
		"remaining_capacity": remaining,
		"occupied_seats":     occupied,
		"metadata":           parseJSONObject(r.MetadataRaw),
		"translations":       parseJSONObject(r.TranslationsRaw),
		"is_featured":        r.IsFeatured,
		"is_active":          r.IsActive,
		"sort_order":         r.SortOrder,
		"created_at":         r.CreatedAt,
		"updated_at":         r.UpdatedAt,
	}
}

// â”€â”€ Public / Customer Vertical Offers Endpoints â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€

func (h *Handler) GetVerticalsSummary(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		Vertical      string `json:"vertical"`
		ActiveOffers  int64  `json:"active_offers"`
		MinPricePaisa int64  `json:"min_price_paisa"`
		TotalBookings int64  `json:"total_bookings"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT v.vertical,
		       COUNT(o.id) FILTER (WHERE o.is_active = true) AS active_offers,
		       COALESCE(MIN(o.price_paisa) FILTER (WHERE o.is_active = true AND o.price_paisa > 0), 0) AS min_price_paisa,
		       COALESCE((SELECT COUNT(*) FROM service_bookings sb WHERE sb.vertical = v.vertical AND sb.status <> 'cancelled'), 0) AS total_bookings
		FROM unnest(ARRAY['home','beauty','laundry','telehealth','travel','transport','events','charity']) AS v(vertical)
		LEFT JOIN service_offers o ON o.vertical = v.vertical
		GROUP BY v.vertical
	`).Scan(&rows)
	bySlug := make(map[string]interface{}, len(rows))
	for _, row := range rows {
		bySlug[row.Vertical] = map[string]interface{}{
			"vertical":        row.Vertical,
			"active_offers":   row.ActiveOffers,
			"min_price_paisa": row.MinPricePaisa,
			"min_price_bdt":   float64(row.MinPricePaisa) / 100.0,
			"total_bookings":  row.TotalBookings,
		}
	}
	response.Success(w, http.StatusOK, "Verticals summary", bySlug)
}

func (h *Handler) ListPublicVerticalOffers(w http.ResponseWriter, r *http.Request) {
	vertical := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("vertical")))
	category := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("category")))
	q := strings.TrimSpace(r.URL.Query().Get("q"))

	sql := `SELECT id, vertical, category, title, title_bn, description, description_bn,
	               provider_name, provider_name_bn, price_paisa, duration_label, duration_label_bn,
	               badge, badge_bn, image_url, rating_avg, rating_count, bookings_count, total_capacity,
	               metadata, COALESCE(translations, '{}'::jsonb) AS translations, is_featured, is_active, sort_order, created_at, updated_at
	        FROM service_offers WHERE is_active = true`
	args := []interface{}{}
	if vertical != "" {
		sql += ` AND vertical = ?`
		args = append(args, vertical)
	}
	if category != "" && category != "all" {
		sql += ` AND LOWER(category) = ?`
		args = append(args, category)
	}
	if q != "" {
		like := "%" + q + "%"
		sql += ` AND (title ILIKE ? OR COALESCE(title_bn,'') ILIKE ? OR provider_name ILIKE ? OR COALESCE(description,'') ILIKE ?)`
		args = append(args, like, like, like, like)
	}
	sql += ` ORDER BY is_featured DESC, sort_order DESC, created_at DESC LIMIT 100`

	var rows []verticalOfferRow
	if err := h.db.WithContext(r.Context()).Raw(sql, args...).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	occupiedMap := h.fetchOccupiedSeatsMap(r.Context(), ids)
	out := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		out = append(out, serializeOfferRow(row, occupiedMap[row.ID]))
	}
	response.Success(w, http.StatusOK, "Vertical offers retrieved", out)
}

func (h *Handler) GetPublicVerticalOfferDetail(w http.ResponseWriter, r *http.Request) {
	offerID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid offer ID")
		return
	}
	var row verticalOfferRow
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT id, vertical, category, title, title_bn, description, description_bn,
		       provider_name, provider_name_bn, price_paisa, duration_label, duration_label_bn,
		       badge, badge_bn, image_url, rating_avg, rating_count, bookings_count, total_capacity,
		       metadata, COALESCE(translations, '{}'::jsonb) AS translations, is_featured, is_active, sort_order, created_at, updated_at
		FROM service_offers WHERE id = ? AND is_active = true LIMIT 1`, offerID,
	).Scan(&row).Error; err != nil || row.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Service offer not found")
		return
	}
	occ := h.fetchOccupiedSeatsMap(r.Context(), []uuid.UUID{row.ID})
	response.Success(w, http.StatusOK, "Offer details", serializeOfferRow(row, occ[row.ID]))
}

// â”€â”€ Customer Bookings with Real Domain Sync & Wallet Settlement â”€â”€â”€â”€â”€â”€

// ── Admin Vertical Offers CRUD ─────────────────────────────────────────────
func (h *Handler) AdminListVerticalOffers(w http.ResponseWriter, r *http.Request) {
	vertical := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("vertical")))
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}
	includeMeta := r.URL.Query().Get("include_meta") == "1"

	where := `WHERE 1=1`
	args := []interface{}{}
	if vertical != "" && vertical != "all" {
		where += ` AND vertical = ?`
		args = append(args, vertical)
	}
	if q != "" {
		like := "%" + q + "%"
		where += ` AND (title ILIKE ? OR COALESCE(title_bn,'') ILIKE ? OR provider_name ILIKE ?)`
		args = append(args, like, like, like)
	}

	var stats struct {
		Total  int64 `gorm:"column:total"`
		Active int64 `gorm:"column:active"`
	}
	if includeMeta {
		_ = h.db.WithContext(r.Context()).Raw(`
			SELECT COUNT(*) AS total,
			       COUNT(*) FILTER (WHERE is_active) AS active
			FROM service_offers `+where, args...).Scan(&stats).Error
	}

	listArgs := append(append([]interface{}{}, args...), limit, offset)
	sql := `SELECT id, vertical, category, title, title_bn, description, description_bn,
	               provider_name, provider_name_bn, price_paisa, duration_label, duration_label_bn,
	               badge, badge_bn, image_url, rating_avg, rating_count, bookings_count, total_capacity,
	               metadata, COALESCE(translations, '{}'::jsonb) AS translations, is_featured, is_active, sort_order, created_at, updated_at
	        FROM service_offers ` + where + ` ORDER BY vertical ASC, is_featured DESC, sort_order DESC, created_at DESC LIMIT ? OFFSET ?`

	var rows []verticalOfferRow
	if err := h.db.WithContext(r.Context()).Raw(sql, listArgs...).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	occMap := h.fetchOccupiedSeatsMap(r.Context(), ids)
	out := make([]map[string]interface{}, 0, len(rows))
	for _, r := range rows {
		out = append(out, serializeOfferRow(r, occMap[r.ID]))
	}
	if includeMeta {
		response.Success(w, http.StatusOK, "Admin vertical offers", map[string]interface{}{
			"items":        out,
			"total":        stats.Total,
			"active_count": stats.Active,
			"limit":        limit,
			"offset":       offset,
		})
		return
	}
	response.Success(w, http.StatusOK, "Admin vertical offers", out)
}

type adminOfferInput struct {
	Vertical        string                 `json:"vertical"`
	Category        string                 `json:"category"`
	Title           string                 `json:"title"`
	TitleBn         string                 `json:"title_bn"`
	Description     string                 `json:"description"`
	DescriptionBn   string                 `json:"description_bn"`
	ProviderName    string                 `json:"provider_name"`
	ProviderNameBn  string                 `json:"provider_name_bn"`
	PriceBDT        float64                `json:"price_bdt"`
	DurationLabel   string                 `json:"duration_label"`
	DurationLabelBn string                 `json:"duration_label_bn"`
	Badge           string                 `json:"badge"`
	BadgeBn         string                 `json:"badge_bn"`
	ImageURL        string                 `json:"image_url"`
	TotalCapacity   *int                   `json:"total_capacity"`
	IsFeatured      bool                   `json:"is_featured"`
	IsActive        *bool                  `json:"is_active"`
	SortOrder       int                    `json:"sort_order"`
	Metadata        map[string]interface{} `json:"metadata"`
	Translations    json.RawMessage        `json:"translations,omitempty"`
}

func (h *Handler) AdminCreateVerticalOffer(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req adminOfferInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	req.Vertical = strings.ToLower(strings.TrimSpace(req.Vertical))
	if !validVerticalSlugs[req.Vertical] {
		response.Error(w, http.StatusBadRequest, "Valid vertical slug is required")
		return
	}
	if strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.ProviderName) == "" {
		response.Error(w, http.StatusBadRequest, "Title and provider name are required")
		return
	}
	if req.PriceBDT < 0 {
		response.Error(w, http.StatusBadRequest, "Price cannot be negative")
		return
	}
	if strings.TrimSpace(req.Category) == "" {
		req.Category = "general"
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	var createdByPtr *uuid.UUID
	if uid != uuid.Nil {
		createdByPtr = &uid
	}
	title := strings.TrimSpace(req.Title)
	desc := strings.TrimSpace(req.Description)
	providerName := strings.TrimSpace(req.ProviderName)
	durationLabel := strings.TrimSpace(req.DurationLabel)
	badge := strings.TrimSpace(req.Badge)
	titleBn := localize.ResolveBnField(title, req.TitleBn, "", false)
	descBn := localize.ResolveBnField(desc, req.DescriptionBn, "", false)
	providerNameBn := localize.ResolveBnField(providerName, req.ProviderNameBn, "", false)
	durationLabelBn := localize.ResolveBnField(durationLabel, req.DurationLabelBn, "", false)
	badgeBn := localize.ResolveBnField(badge, req.BadgeBn, "", false)
	translations := localize.MergeTranslation(nil, map[string]string{
		"title":          title,
		"description":    desc,
		"provider_name":  providerName,
		"duration_label": durationLabel,
		"badge":          badge,
	}, req.Translations)

	pricePaisa := int64(math.Round(req.PriceBDT * 100))
	id := uuid.New()
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO service_offers (
			id, vertical, category, title, title_bn, description, description_bn,
			provider_name, provider_name_bn, price_paisa, duration_label, duration_label_bn,
			badge, badge_bn, image_url, total_capacity, metadata, translations, is_featured, is_active, sort_order, created_by
		) VALUES (?, ?, ?, ?, NULLIF(?,''), NULLIF(?,''), NULLIF(?,''), ?, NULLIF(?,''), ?, ?, NULLIF(?,''), NULLIF(?,''), NULLIF(?,''), NULLIF(?,''), ?, ?::jsonb, ?::jsonb, ?, ?, ?, ?)`,
		id, req.Vertical, strings.ToLower(strings.TrimSpace(req.Category)),
		title, titleBn,
		desc, descBn,
		providerName, providerNameBn,
		pricePaisa, durationLabel, durationLabelBn,
		badge, badgeBn,
		strings.TrimSpace(req.ImageURL), req.TotalCapacity, sanitizeMetadataJSON(req.Metadata), string(translations),
		req.IsFeatured, active, req.SortOrder, createdByPtr,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeAudit(r, "create_vertical_offer", "service_offers", id.String(), req)
	response.Success(w, http.StatusCreated, "Service offer created", map[string]interface{}{"id": id})
}

func (h *Handler) AdminUpdateVerticalOffer(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid offer ID")
		return
	}
	var req adminOfferInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	req.Vertical = strings.ToLower(strings.TrimSpace(req.Vertical))
	if !validVerticalSlugs[req.Vertical] || strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.ProviderName) == "" {
		response.Error(w, http.StatusBadRequest, "Valid vertical, title, and provider name are required")
		return
	}
	if req.PriceBDT < 0 {
		response.Error(w, http.StatusBadRequest, "Price cannot be negative")
		return
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	var cur struct {
		ID              uuid.UUID `gorm:"column:id"`
		TitleBn         string    `gorm:"column:title_bn"`
		DescriptionBn   string    `gorm:"column:description_bn"`
		ProviderNameBn  string    `gorm:"column:provider_name_bn"`
		DurationLabelBn string    `gorm:"column:duration_label_bn"`
		BadgeBn         string    `gorm:"column:badge_bn"`
		Translations    []byte    `gorm:"column:translations"`
	}
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT id, COALESCE(title_bn,'') AS title_bn, COALESCE(description_bn,'') AS description_bn,
		       COALESCE(provider_name_bn,'') AS provider_name_bn, COALESCE(duration_label_bn,'') AS duration_label_bn,
		       COALESCE(badge_bn,'') AS badge_bn, COALESCE(translations,'{}'::jsonb) AS translations
		FROM service_offers WHERE id = ?`, id).Scan(&cur).Error; err != nil || cur.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Offer not found")
		return
	}
	title := strings.TrimSpace(req.Title)
	desc := strings.TrimSpace(req.Description)
	providerName := strings.TrimSpace(req.ProviderName)
	durationLabel := strings.TrimSpace(req.DurationLabel)
	badge := strings.TrimSpace(req.Badge)
	titleBn := localize.ResolveBnField(title, req.TitleBn, cur.TitleBn, true)
	descBn := localize.ResolveBnField(desc, req.DescriptionBn, cur.DescriptionBn, true)
	providerNameBn := localize.ResolveBnField(providerName, req.ProviderNameBn, cur.ProviderNameBn, true)
	durationLabelBn := localize.ResolveBnField(durationLabel, req.DurationLabelBn, cur.DurationLabelBn, true)
	badgeBn := localize.ResolveBnField(badge, req.BadgeBn, cur.BadgeBn, true)
	translations := localize.MergeTranslation(cur.Translations, map[string]string{
		"title":          title,
		"description":    desc,
		"provider_name":  providerName,
		"duration_label": durationLabel,
		"badge":          badge,
	}, req.Translations)

	pricePaisa := int64(math.Round(req.PriceBDT * 100))
	res := h.db.WithContext(r.Context()).Exec(`
		UPDATE service_offers SET
			vertical = ?, category = ?, title = ?, title_bn = NULLIF(?,''),
			description = NULLIF(?,''), description_bn = NULLIF(?,''),
			provider_name = ?, provider_name_bn = NULLIF(?,''),
			price_paisa = ?, duration_label = ?, duration_label_bn = NULLIF(?,''),
			badge = NULLIF(?,''), badge_bn = NULLIF(?,''),
			image_url = NULLIF(?,''), total_capacity = ?, metadata = ?::jsonb, translations = ?::jsonb,
			is_featured = ?, is_active = ?, sort_order = ?, updated_at = now()
		WHERE id = ?`,
		req.Vertical, strings.ToLower(strings.TrimSpace(req.Category)),
		title, titleBn,
		desc, descBn,
		providerName, providerNameBn,
		pricePaisa, durationLabel, durationLabelBn,
		badge, badgeBn,
		strings.TrimSpace(req.ImageURL), req.TotalCapacity, sanitizeMetadataJSON(req.Metadata), string(translations),
		req.IsFeatured, active, req.SortOrder, id,
	)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Offer not found")
		return
	}
	h.writeAudit(r, "update_vertical_offer", "service_offers", id.String(), req)
	response.Success(w, http.StatusOK, "Service offer updated", nil)
}

func (h *Handler) AdminToggleVerticalOfferStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid offer ID")
		return
	}
	var req struct {
		IsActive bool `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`UPDATE service_offers SET is_active = ?, updated_at = now() WHERE id = ?`, req.IsActive, id)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Offer not found")
		return
	}
	h.writeAudit(r, "toggle_vertical_offer_status", "service_offers", id.String(), req)
	response.Success(w, http.StatusOK, "Offer status updated", nil)
}

func (h *Handler) AdminDeleteVerticalOffer(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid offer ID")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`DELETE FROM service_offers WHERE id = ?`, id)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Offer not found")
		return
	}
	h.writeAudit(r, "delete_vertical_offer", "service_offers", id.String(), nil)
	response.Success(w, http.StatusOK, "Service offer deleted", nil)
}
