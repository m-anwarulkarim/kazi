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
		"is_featured":        r.IsFeatured,
		"is_active":          r.IsActive,
		"sort_order":         r.SortOrder,
		"created_at":         r.CreatedAt,
		"updated_at":         r.UpdatedAt,
	}
}

// ── Public / Customer Vertical Offers Endpoints ──────────────────────

func (h *Handler) GetVerticalsSummary(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		Vertical       string `json:"vertical"`
		ActiveOffers   int64  `json:"active_offers"`
		MinPricePaisa  int64  `json:"min_price_paisa"`
		TotalBookings  int64  `json:"total_bookings"`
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
	               metadata, is_featured, is_active, sort_order, created_at, updated_at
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
		       metadata, is_featured, is_active, sort_order, created_at, updated_at
		FROM service_offers WHERE id = ? AND is_active = true LIMIT 1`, offerID,
	).Scan(&row).Error; err != nil || row.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Service offer not found")
		return
	}
	occ := h.fetchOccupiedSeatsMap(r.Context(), []uuid.UUID{row.ID})
	response.Success(w, http.StatusOK, "Offer details", serializeOfferRow(row, occ[row.ID]))
}

// ── Customer Bookings with Real Domain Sync & Wallet Settlement ──────

func (h *Handler) ListMyBookings(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	vertical := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("vertical")))

	sql := `
		SELECT sb.id, sb.booking_number, sb.vertical, sb.offer_id, sb.domain_record_id, sb.domain_table,
		       sb.service_title, sb.provider_name, sb.scheduled_at, sb.address,
		       sb.amount_paisa, sb.payment_method, sb.payment_status, sb.status,
		       COALESCE(sb.ticket_code, '') AS ticket_code,
		       COALESCE(sb.seat_labels, '[]'::jsonb) AS seat_labels,
		       sb.quantity, COALESCE(sb.notes, '') AS notes,
		       sb.rating, COALESCE(sb.review_comment, '') AS review_comment,
		       COALESCE(sb.metadata, '{}'::jsonb) AS metadata,
		       sb.created_at, sb.updated_at,
		       COALESCE(ts.meeting_url, '') AS meeting_url,
		       COALESCE(ts.diagnosis, '') AS diagnosis,
		       COALESCE(ts.prescription, '[]'::jsonb) AS prescription,
		       COALESCE(ts.prescription_notes, '') AS prescription_notes,
		       COALESCE(ts.type, '') AS consult_mode
		FROM service_bookings sb
		LEFT JOIN telehealth_sessions ts ON sb.domain_table = 'telehealth_sessions' AND ts.id = sb.domain_record_id
		WHERE sb.user_id = ?`
	args := []interface{}{uid}
	if vertical != "" {
		sql += ` AND sb.vertical = ?`
		args = append(args, vertical)
	}
	sql += ` ORDER BY sb.created_at DESC LIMIT 100`

	var rows []struct {
		ID                uuid.UUID  `json:"id"`
		BookingNumber     string     `json:"booking_number"`
		Vertical          string     `json:"vertical"`
		OfferID           *uuid.UUID `json:"offer_id"`
		DomainRecordID    *uuid.UUID `json:"domain_record_id"`
		DomainTable       *string    `json:"domain_table"`
		ServiceTitle      string     `json:"service_title"`
		ProviderName      *string    `json:"provider_name"`
		ScheduledAt       *time.Time `json:"scheduled_at"`
		Address           *string    `json:"address"`
		AmountPaisa       int64      `json:"amount_paisa"`
		PaymentMethod     string     `json:"payment_method"`
		PaymentStatus     string     `json:"payment_status"`
		Status            string     `json:"status"`
		TicketCode        string     `json:"ticket_code"`
		SeatLabelsRaw     []byte     `json:"-" gorm:"column:seat_labels"`
		Quantity          int        `json:"quantity"`
		Notes             string     `json:"notes"`
		Rating            *int       `json:"rating"`
		ReviewComment     string     `json:"review_comment"`
		MetadataRaw       []byte     `json:"-" gorm:"column:metadata"`
		CreatedAt         time.Time  `json:"created_at"`
		UpdatedAt         time.Time  `json:"updated_at"`
		MeetingURL        string     `json:"meeting_url"`
		Diagnosis         string     `json:"diagnosis"`
		PrescriptionRaw   []byte     `json:"-" gorm:"column:prescription"`
		PrescriptionNotes string     `json:"prescription_notes"`
		ConsultMode       string     `json:"consult_mode"`
	}
	if err := h.db.WithContext(r.Context()).Raw(sql, args...).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	out := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		var rx interface{}
		if len(row.PrescriptionRaw) > 0 {
			_ = json.Unmarshal(row.PrescriptionRaw, &rx)
		}
		out = append(out, map[string]interface{}{
			"id":                 row.ID,
			"booking_number":     row.BookingNumber,
			"vertical":           row.Vertical,
			"offer_id":           row.OfferID,
			"domain_record_id":   row.DomainRecordID,
			"domain_table":       row.DomainTable,
			"service_title":      row.ServiceTitle,
			"provider_name":      row.ProviderName,
			"scheduled_at":       row.ScheduledAt,
			"address":            row.Address,
			"amount_paisa":       row.AmountPaisa,
			"amount_bdt":         float64(row.AmountPaisa) / 100.0,
			"payment_method":     row.PaymentMethod,
			"payment_status":     row.PaymentStatus,
			"status":             row.Status,
			"ticket_code":        row.TicketCode,
			"seat_labels":        parseStringSlice(row.SeatLabelsRaw),
			"quantity":           row.Quantity,
			"notes":              row.Notes,
			"rating":             row.Rating,
			"review_comment":     row.ReviewComment,
			"metadata":           parseJSONObject(row.MetadataRaw),
			"meeting_url":        row.MeetingURL,
			"diagnosis":          row.Diagnosis,
			"prescription":       rx,
			"prescription_notes": row.PrescriptionNotes,
			"consult_mode":       row.ConsultMode,
			"created_at":         row.CreatedAt,
			"updated_at":         row.UpdatedAt,
		})
	}
	response.Success(w, http.StatusOK, "Bookings list", out)
}

func (h *Handler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		Vertical      string                 `json:"vertical"`
		OfferID       string                 `json:"offer_id"`
		ServiceTitle  string                 `json:"service_title"`
		ProviderName  string                 `json:"provider_name"`
		ScheduledAt   string                 `json:"scheduled_at"`
		Address       string                 `json:"address"`
		AmountBDT     float64                `json:"amount_bdt"`
		PaymentMethod string                 `json:"payment_method"` // wallet | cod
		SeatLabels    []string               `json:"seat_labels"`
		Quantity      int                    `json:"quantity"`
		Notes         string                 `json:"notes"`
		ConsultMode   string                 `json:"consult_mode"` // video | audio | chat
		Symptoms      string                 `json:"symptoms"`
		CharityType   string                 `json:"charity_type"` // voluntary | fixed | roundup
		Metadata      map[string]interface{} `json:"metadata"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	req.Vertical = strings.ToLower(strings.TrimSpace(req.Vertical))
	if !validVerticalSlugs[req.Vertical] {
		response.Error(w, http.StatusBadRequest, "Invalid service vertical")
		return
	}
	if req.Quantity <= 0 {
		req.Quantity = 1
	}
	payMethod := strings.ToLower(strings.TrimSpace(req.PaymentMethod))
	if payMethod != "wallet" {
		payMethod = "cod"
	}
	schedTime := parseScheduledTime(req.ScheduledAt)
	if req.Metadata == nil {
		req.Metadata = map[string]interface{}{}
	}

	var bookingID, domainID uuid.UUID
	var bnum, ticketCode, domainTable, payStatus string
	var totalPaisa int64
	var offerTitle, providerName string
	var meetingURL string

	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var offerPtr *uuid.UUID
		var offerCategory string
		var offerMeta map[string]interface{}
		qty := req.Quantity

		if strings.TrimSpace(req.OfferID) != "" {
			oid, err := uuid.Parse(strings.TrimSpace(req.OfferID))
			if err != nil {
				return fmt.Errorf("অবৈধ অফার আইডি")
			}
			var off struct {
				ID            uuid.UUID
				Vertical      string
				Category      string
				Title         string
				ProviderName  string
				PricePaisa    int64
				BookingsCount int
				TotalCapacity *int
				IsActive      bool
				MetadataRaw   []byte `gorm:"column:metadata"`
				CreatedBy     *uuid.UUID
			}
			if err := tx.Raw(`
				SELECT id, vertical, category, title, provider_name, price_paisa, bookings_count, total_capacity, is_active, metadata, created_by
				FROM service_offers WHERE id = ? FOR UPDATE`, oid,
			).Scan(&off).Error; err != nil || off.ID == uuid.Nil {
				return fmt.Errorf("সার্ভিস অফারটি খুঁজে পাওয়া যায়নি")
			}
			if !off.IsActive {
				return fmt.Errorf("এই সার্ভিস অফারটি বর্তমানে নিষ্ক্রিয় রয়েছে")
			}
			if off.Vertical != req.Vertical {
				return fmt.Errorf("অফারটি নির্বাচিত সার্ভিসের সাথে মিলছে না")
			}

			offerPtr = &off.ID
			offerCategory = off.Category
			offerTitle = off.Title
			providerName = off.ProviderName
			offerMeta = parseJSONObject(off.MetadataRaw)

			// Validate & lock requested seats for Events/Transport
			if len(req.SeatLabels) > 0 {
				var activeSeats []struct{ SeatLabels []byte }
				_ = tx.Raw(`SELECT seat_labels FROM service_bookings WHERE offer_id = ? AND status NOT IN ('cancelled','expired')`, off.ID).Scan(&activeSeats)
				taken := map[string]bool{}
				for _, as := range activeSeats {
					for _, s := range parseStringSlice(as.SeatLabels) {
						taken[strings.ToUpper(strings.TrimSpace(s))] = true
					}
				}
				cleaned := make([]string, 0, len(req.SeatLabels))
				seen := map[string]bool{}
				for _, rawSeat := range req.SeatLabels {
					s := strings.ToUpper(strings.TrimSpace(rawSeat))
					if s == "" || seen[s] {
						continue
					}
					if taken[s] {
						return fmt.Errorf("সিট %s ইতিমধ্যে বুক হয়ে গেছে — অনুগ্রহ করে অন্য সিট বেছে নিন", s)
					}
					seen[s] = true
					cleaned = append(cleaned, s)
				}
				if len(cleaned) == 0 {
					return fmt.Errorf("কমপক্ষে একটি সঠিক সিট নির্বাচন করুন")
				}
				req.SeatLabels = cleaned
				qty = len(cleaned)
				totalPaisa = extractVIPRowPrice(offerMeta, cleaned, off.PricePaisa)
			} else {
				totalPaisa = off.PricePaisa * int64(qty)
			}

			// Charity voluntary custom donation support
			if req.Vertical == "charity" && req.AmountBDT >= 10 {
				if allow, _ := offerMeta["allow_custom_amount"].(bool); allow || off.PricePaisa == 0 {
					totalPaisa = int64(math.Round(req.AmountBDT * 100))
				}
			}

			if off.TotalCapacity != nil && *off.TotalCapacity > 0 {
				var bookedQty int64
				_ = tx.Raw(`SELECT COALESCE(SUM(quantity), 0) FROM service_bookings WHERE offer_id = ? AND status NOT IN ('cancelled','expired')`, off.ID).Scan(&bookedQty)
				if int(bookedQty)+qty > *off.TotalCapacity {
					return fmt.Errorf("দুঃখিত, পর্যাপ্ত সিট/স্লট খালি নেই (অবশিষ্ট: %d)", maxInt(*off.TotalCapacity-int(bookedQty), 0))
				}
			}

			_ = tx.Exec(`UPDATE service_offers SET bookings_count = bookings_count + 1, updated_at = now() WHERE id = ?`, off.ID).Error
			if req.Vertical == "charity" && totalPaisa > 0 {
				_ = tx.Exec(`
					UPDATE service_offers
					SET metadata = jsonb_set(COALESCE(metadata, '{}'::jsonb), '{raised_paisa}', to_jsonb(COALESCE((metadata->>'raised_paisa')::bigint, 0) + ?)),
					    updated_at = now()
					WHERE id = ?`, totalPaisa, off.ID,
				).Error
			}
		} else {
			if strings.TrimSpace(req.ServiceTitle) == "" {
				return fmt.Errorf("অফার আইডি অথবা সার্ভিসের শিরোনাম প্রয়োজন")
			}
			offerTitle = strings.TrimSpace(req.ServiceTitle)
			providerName = strings.TrimSpace(req.ProviderName)
			offerMeta = map[string]interface{}{}
			if req.AmountBDT < 0 {
				return fmt.Errorf("অবৈধ মূল্য")
			}
			totalPaisa = int64(math.Round(req.AmountBDT * 100)) * int64(qty)
		}

		// Deduct wallet if wallet selected
		payStatus = "pending"
		bookingID = uuid.New()
		bnum = generateShortVerticalCode("SRV-" + strings.ToUpper(req.Vertical[:minInt(3, len(req.Vertical))]))

		if payMethod == "wallet" && totalPaisa > 0 {
			var wal struct {
				ID      uuid.UUID
				Balance int64
			}
			if err := tx.Raw(`SELECT id, balance FROM wallets WHERE user_id = ? FOR UPDATE`, uid).Scan(&wal).Error; err != nil || wal.ID == uuid.Nil {
				return fmt.Errorf("ওয়ালেট পাওয়া যায়নি — অনুগ্রহ করে টপ-আপ করুন অথবা Cash বেছে নিন")
			}
			if wal.Balance < totalPaisa {
				return fmt.Errorf("ওয়ালেটে পর্যাপ্ত ব্যালেন্স নেই (বর্তমান ব্যালেন্স: ৳%.2f)", float64(wal.Balance)/100.0)
			}
			newBal := wal.Balance - totalPaisa
			if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newBal, wal.ID).Error; err != nil {
				return err
			}
			desc := fmt.Sprintf("Service Booking #%s: %s", bnum, offerTitle)
			if err := tx.Exec(`
				INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
				VALUES (gen_random_uuid(), ?, 'debit', ?, ?, 'service_booking', ?, ?, now())`,
				wal.ID, totalPaisa, newBal, bookingID, desc,
			).Error; err != nil {
				return err
			}
			payStatus = "paid"
		}

		// Persist to 000022 vertical-specific domain table inside the exact same transaction
		domainID = uuid.New()
		seatJSON := jsonStringSlice(req.SeatLabels)
		if len(req.SeatLabels) > 0 {
			req.Metadata["seats"] = req.SeatLabels
		}
		for k, v := range offerMeta {
			if _, exists := req.Metadata[k]; !exists && (k == "venue" || k == "from_station" || k == "to_station" || k == "departure_at" || k == "destination" || k == "bmdc_no" || k == "specialty" || k == "warranty_days") {
				req.Metadata[k] = v
			}
		}

		switch req.Vertical {
		case "home", "beauty", "laundry":
			domainTable = "home_service_bookings"
			svcType := mapHomeServiceType(req.Vertical, offerCategory)
			if err := tx.Exec(`
				INSERT INTO home_service_bookings (id, user_id, offer_id, service_type, scheduled_at, duration_mins, amount, status, notes, created_at)
				VALUES (?, ?, ?, ?, ?, 60, ?, 'confirmed', ?, now())`,
				domainID, uid, offerPtr, svcType, schedTime, totalPaisa, strings.TrimSpace(req.Notes),
			).Error; err != nil {
				return err
			}

		case "telehealth":
			domainTable = "telehealth_sessions"
			mode := mapTelehealthMode(req.ConsultMode)
			meetingURL = fmt.Sprintf("https://meet.jit.si/KAZI-Telehealth-%s", strings.ToLower(domainID.String()[:8]))
			sym := strings.TrimSpace(req.Symptoms)
			if sym == "" {
				sym = strings.TrimSpace(req.Notes)
			}
			if err := tx.Exec(`
				INSERT INTO telehealth_sessions (id, patient_id, offer_id, doctor_name, type, symptoms, meeting_url, scheduled_at, duration_mins, amount, status, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, 20, ?, 'scheduled', now())`,
				domainID, uid, offerPtr, providerName, mode, sym, meetingURL, schedTime, totalPaisa,
			).Error; err != nil {
				return err
			}

		case "events":
			domainTable = "event_tickets"
			ticketCode = generateShortVerticalCode("KAZI-EVT")
			venue, _ := offerMeta["venue"].(string)
			if venue == "" {
				venue = providerName
			}
			if err := tx.Exec(`
				INSERT INTO event_tickets (id, user_id, offer_id, event_name, event_type, venue, event_date, seat_info, quantity, amount, ticket_code, status, provider, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?::jsonb, ?, ?, ?, 'confirmed', ?, now())`,
				domainID, uid, offerPtr, offerTitle, mapEventType(offerCategory), venue, schedTime, seatJSON, qty, totalPaisa, ticketCode, providerName,
			).Error; err != nil {
				return err
			}

		case "transport":
			domainTable = "transport_tickets"
			ticketCode = generateShortVerticalCode("KAZI-TRN")
			fromSt, _ := offerMeta["from_station"].(string)
			toSt, _ := offerMeta["to_station"].(string)
			seatText := strings.Join(req.SeatLabels, ", ")
			if seatText == "" {
				seatText = fmt.Sprintf("%d Pass", qty)
			}
			if err := tx.Exec(`
				INSERT INTO transport_tickets (id, user_id, offer_id, type, route, from_station, to_station, departure_at, seat_info, amount, ticket_code, status, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'confirmed', now())`,
				domainID, uid, offerPtr, mapTransportType(offerCategory), offerTitle, fromSt, toSt, schedTime, seatText, totalPaisa, ticketCode,
			).Error; err != nil {
				return err
			}

		case "travel":
			domainTable = "travel_bookings"
			ticketCode = generateShortVerticalCode("KAZI-TVL")
			if err := tx.Exec(`
				INSERT INTO travel_bookings (id, user_id, offer_id, booking_type, provider, provider_ref, details, amount, status, booked_at, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?::jsonb, ?, 'confirmed', now(), now())`,
				domainID, uid, offerPtr, mapTravelType(offerCategory), providerName, ticketCode, sanitizeMetadataJSON(req.Metadata), totalPaisa,
			).Error; err != nil {
				return err
			}

		case "charity":
			domainTable = "charity_donations"
			ticketCode = generateShortVerticalCode("KAZI-DON")
			if err := tx.Exec(`
				INSERT INTO charity_donations (id, user_id, offer_id, charity_name, amount, type, donor_note, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, now())`,
				domainID, uid, offerPtr, providerName, totalPaisa, mapCharityType(req.CharityType), strings.TrimSpace(req.Notes),
			).Error; err != nil {
				return err
			}
		}

		// Save master unified record
		return tx.Exec(`
			INSERT INTO service_bookings (
				id, booking_number, user_id, vertical, offer_id, domain_record_id, domain_table,
				service_title, provider_name, scheduled_at, address, amount_paisa,
				payment_method, payment_status, status, ticket_code, seat_labels, quantity, notes, metadata, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'confirmed', ?, ?::jsonb, ?, ?, ?::jsonb, now(), now())`,
			bookingID, bnum, uid, req.Vertical, offerPtr, domainID, domainTable,
			offerTitle, providerName, schedTime, strings.TrimSpace(req.Address), totalPaisa,
			payMethod, payStatus, ticketCode, seatJSON, qty, strings.TrimSpace(req.Notes), sanitizeMetadataJSON(req.Metadata),
		).Error
	})

	if txErr != nil {
		response.Error(w, http.StatusBadRequest, txErr.Error())
		return
	}

	response.Success(w, http.StatusCreated, "Booking confirmed", map[string]interface{}{
		"id":             bookingID,
		"booking_number": bnum,
		"ticket_code":    ticketCode,
		"meeting_url":    meetingURL,
		"amount_paisa":   totalPaisa,
		"amount_bdt":     float64(totalPaisa) / 100.0,
		"payment_method": payMethod,
		"payment_status": payStatus,
		"status":         "confirmed",
	})
}

func (h *Handler) cancelVerticalBookingTx(tx *gorm.DB, bookingID uuid.UUID, actorID uuid.UUID, isAdmin bool, cancelReason string) error {
	ensureVerticalsAdminSchema(tx)
	var sb struct {
		ID             uuid.UUID
		UserID         uuid.UUID
		BookingNumber  string
		OfferID        *uuid.UUID
		DomainRecordID *uuid.UUID
		DomainTable    *string
		AmountPaisa    int64
		PaymentMethod  string
		PaymentStatus  string
		Status         string
	}
	if err := tx.Raw(`
		SELECT id, user_id, booking_number, offer_id, domain_record_id, domain_table, amount_paisa, payment_method, payment_status, status
		FROM service_bookings WHERE id = ? FOR UPDATE`, bookingID,
	).Scan(&sb).Error; err != nil || sb.ID == uuid.Nil {
		return fmt.Errorf("বুকিং পাওয়া যায়নি")
	}
	if !isAdmin && sb.UserID != actorID {
		return fmt.Errorf("এই বুকিং বাতিল করার অনুমতি আপনার নেই")
	}
	if sb.Status == "cancelled" {
		return fmt.Errorf("বুকিংটি ইতিমধ্যে বাতিল করা হয়েছে")
	}
	if !isAdmin && (sb.Status == "completed" || sb.Status == "in_progress" || sb.Status == "used") {
		return fmt.Errorf("চলমান বা সম্পন্ন হওয়া বুকিং বাতিল করা যাবে না")
	}

	newPayStatus := sb.PaymentStatus
	if sb.PaymentMethod == "wallet" && sb.PaymentStatus == "paid" && sb.AmountPaisa > 0 {
		var wal struct {
			ID      uuid.UUID
			Balance int64
		}
		if err := tx.Raw(`SELECT id, balance FROM wallets WHERE user_id = ? FOR UPDATE`, sb.UserID).Scan(&wal).Error; err == nil && wal.ID != uuid.Nil {
			newBal := wal.Balance + sb.AmountPaisa
			if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newBal, wal.ID).Error; err != nil {
				return err
			}
			_ = tx.Exec(`
				INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
				VALUES (gen_random_uuid(), ?, 'credit', ?, ?, 'service_refund', ?, ?, now())`,
				wal.ID, sb.AmountPaisa, newBal, sb.ID, fmt.Sprintf("Refund for cancelled booking #%s", sb.BookingNumber),
			).Error
			newPayStatus = "refunded"
		}
	}

	cleanReason := strings.TrimSpace(cancelReason)
	if len([]rune(cleanReason)) > 500 {
		cleanReason = string([]rune(cleanReason)[:500])
	}
	if err := tx.Exec(`UPDATE service_bookings SET status = 'cancelled', payment_status = ?, cancel_reason = COALESCE(NULLIF(?, ''), cancel_reason), updated_at = now() WHERE id = ?`, newPayStatus, cleanReason, sb.ID).Error; err != nil {
		return err
	}
	if sb.DomainRecordID != nil && sb.DomainTable != nil && allowedVerticalDomainTables[*sb.DomainTable] {
		_ = tx.Exec(fmt.Sprintf(`UPDATE %s SET status = 'cancelled' WHERE id = ?`, *sb.DomainTable), *sb.DomainRecordID).Error
	}
	if sb.OfferID != nil {
		_ = tx.Exec(`UPDATE service_offers SET bookings_count = GREATEST(bookings_count - 1, 0), updated_at = now() WHERE id = ?`, *sb.OfferID).Error
	}
	return nil
}

func (h *Handler) CancelMyBooking(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid booking ID")
		return
	}
	if err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		return h.cancelVerticalBookingTx(tx, id, uid, false, "")
	}); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Booking cancelled", nil)
}

func (h *Handler) RateMyBooking(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid booking ID")
		return
	}
	var req struct {
		Rating  int    `json:"rating"`
		Comment string `json:"comment"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Rating < 1 || req.Rating > 5 {
		response.Error(w, http.StatusBadRequest, "Rating between 1 and 5 is required")
		return
	}

	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var sb struct {
			ID             uuid.UUID
			UserID         uuid.UUID
			OfferID        *uuid.UUID
			DomainRecordID *uuid.UUID
			DomainTable    *string
			Status         string
		}
		if err := tx.Raw(`SELECT id, user_id, offer_id, domain_record_id, domain_table, status FROM service_bookings WHERE id = ? FOR UPDATE`, id).Scan(&sb).Error; err != nil || sb.ID == uuid.Nil {
			return fmt.Errorf("বুকিং পাওয়া যায়নি")
		}
		if sb.UserID != uid {
			return fmt.Errorf("অনুমতি নেই")
		}
		if sb.Status == "cancelled" {
			return fmt.Errorf("বাতিল বুকিংয়ে রেটিং দেওয়া যাবে না")
		}
		if err := tx.Exec(`UPDATE service_bookings SET rating = ?, review_comment = ?, updated_at = now() WHERE id = ?`, req.Rating, strings.TrimSpace(req.Comment), sb.ID).Error; err != nil {
			return err
		}
		if sb.DomainTable != nil && *sb.DomainTable == "home_service_bookings" && sb.DomainRecordID != nil {
			_ = tx.Exec(`UPDATE home_service_bookings SET rating = ? WHERE id = ?`, float64(req.Rating), *sb.DomainRecordID).Error
		}
		if sb.OfferID != nil {
			_ = tx.Exec(`
				UPDATE service_offers o
				SET rating_avg = COALESCE((SELECT ROUND(AVG(rating)::numeric, 2) FROM service_bookings WHERE offer_id = o.id AND rating IS NOT NULL), 0),
				    rating_count = (SELECT COUNT(*) FROM service_bookings WHERE offer_id = o.id AND rating IS NOT NULL),
				    updated_at = now()
				WHERE o.id = ?`, *sb.OfferID,
			).Error
		}
		return nil
	})
	if txErr != nil {
		response.Error(w, http.StatusBadRequest, txErr.Error())
		return
	}
	response.Success(w, http.StatusOK, "Thank you for your review", nil)
}

// ── Admin Vertical Offers & Bookings Management ──────────────────────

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
	               metadata, is_featured, is_active, sort_order, created_at, updated_at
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
	pricePaisa := int64(math.Round(req.PriceBDT * 100))
	id := uuid.New()
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO service_offers (
			id, vertical, category, title, title_bn, description, description_bn,
			provider_name, provider_name_bn, price_paisa, duration_label, duration_label_bn,
			badge, badge_bn, image_url, total_capacity, metadata, is_featured, is_active, sort_order, created_by
		) VALUES (?, ?, ?, ?, NULLIF(?,''), NULLIF(?,''), NULLIF(?,''), ?, NULLIF(?,''), ?, ?, NULLIF(?,''), NULLIF(?,''), NULLIF(?,''), NULLIF(?,''), ?, ?::jsonb, ?, ?, ?, ?)`,
		id, req.Vertical, strings.ToLower(strings.TrimSpace(req.Category)),
		strings.TrimSpace(req.Title), strings.TrimSpace(req.TitleBn),
		strings.TrimSpace(req.Description), strings.TrimSpace(req.DescriptionBn),
		strings.TrimSpace(req.ProviderName), strings.TrimSpace(req.ProviderNameBn),
		pricePaisa, strings.TrimSpace(req.DurationLabel), strings.TrimSpace(req.DurationLabelBn),
		strings.TrimSpace(req.Badge), strings.TrimSpace(req.BadgeBn),
		strings.TrimSpace(req.ImageURL), req.TotalCapacity, sanitizeMetadataJSON(req.Metadata),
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
	pricePaisa := int64(math.Round(req.PriceBDT * 100))
	res := h.db.WithContext(r.Context()).Exec(`
		UPDATE service_offers SET
			vertical = ?, category = ?, title = ?, title_bn = NULLIF(?,''),
			description = NULLIF(?,''), description_bn = NULLIF(?,''),
			provider_name = ?, provider_name_bn = NULLIF(?,''),
			price_paisa = ?, duration_label = ?, duration_label_bn = NULLIF(?,''),
			badge = NULLIF(?,''), badge_bn = NULLIF(?,''),
			image_url = NULLIF(?,''), total_capacity = ?, metadata = ?::jsonb,
			is_featured = ?, is_active = ?, sort_order = ?, updated_at = now()
		WHERE id = ?`,
		req.Vertical, strings.ToLower(strings.TrimSpace(req.Category)),
		strings.TrimSpace(req.Title), strings.TrimSpace(req.TitleBn),
		strings.TrimSpace(req.Description), strings.TrimSpace(req.DescriptionBn),
		strings.TrimSpace(req.ProviderName), strings.TrimSpace(req.ProviderNameBn),
		pricePaisa, strings.TrimSpace(req.DurationLabel), strings.TrimSpace(req.DurationLabelBn),
		strings.TrimSpace(req.Badge), strings.TrimSpace(req.BadgeBn),
		strings.TrimSpace(req.ImageURL), req.TotalCapacity, sanitizeMetadataJSON(req.Metadata),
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

func (h *Handler) AdminListVerticalBookings(w http.ResponseWriter, r *http.Request) {
	ensureVerticalsAdminSchema(h.db)
	vertical := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("vertical")))
	status := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}
	includeMeta := r.URL.Query().Get("include_meta") == "1"

	where := `WHERE sb.archived_at IS NULL`
	args := []interface{}{}
	if vertical != "" && vertical != "all" {
		where += ` AND sb.vertical = ?`
		args = append(args, vertical)
	}
	if status != "" && status != "all" {
		where += ` AND sb.status = ?`
		args = append(args, status)
	}
	if q != "" {
		like := "%" + q + "%"
		where += ` AND (sb.booking_number ILIKE ? OR sb.service_title ILIKE ? OR COALESCE(u.full_name,'') ILIKE ? OR COALESCE(u.phone,'') ILIKE ? OR COALESCE(sb.ticket_code,'') ILIKE ?)`
		args = append(args, like, like, like, like, like)
	}

	var stats struct {
		Total           int64 `gorm:"column:total"`
		GrossValuePaisa int64 `gorm:"column:gross_value_paisa"`
	}
	if includeMeta {
		_ = h.db.WithContext(r.Context()).Raw(`
			SELECT COUNT(*) AS total,
			       COALESCE(SUM(sb.amount_paisa) FILTER (WHERE sb.status <> 'cancelled'), 0) AS gross_value_paisa
			FROM service_bookings sb
			LEFT JOIN users u ON u.id = sb.user_id `+where, args...).Scan(&stats).Error
	}

	listArgs := append(append([]interface{}{}, args...), limit, offset)
	sql := `
		SELECT sb.id, sb.booking_number, sb.user_id, sb.vertical, sb.offer_id, sb.domain_record_id, sb.domain_table,
		       sb.service_title, sb.provider_name, sb.scheduled_at, sb.address,
		       sb.amount_paisa, sb.payment_method, sb.payment_status, sb.status,
		       COALESCE(sb.cancel_reason, '') AS cancel_reason,
		       COALESCE(sb.ticket_code, '') AS ticket_code,
		       COALESCE(sb.seat_labels, '[]'::jsonb) AS seat_labels,
		       sb.quantity, COALESCE(sb.notes, '') AS notes,
		       sb.rating, sb.created_at,
		       COALESCE(u.full_name, 'Guest') AS customer_name,
		       COALESCE(u.phone, '') AS customer_phone,
		       COALESCE(ts.meeting_url, '') AS meeting_url,
		       COALESCE(ts.diagnosis, '') AS diagnosis,
		       COALESCE(ts.prescription, '[]'::jsonb) AS prescription,
		       COALESCE(ts.prescription_notes, '') AS prescription_notes
		FROM service_bookings sb
		LEFT JOIN users u ON u.id = sb.user_id
		LEFT JOIN telehealth_sessions ts ON sb.domain_table = 'telehealth_sessions' AND ts.id = sb.domain_record_id
		` + where + ` ORDER BY sb.created_at DESC LIMIT ? OFFSET ?`

	var rows []struct {
		ID                uuid.UUID  `json:"id"`
		BookingNumber     string     `json:"booking_number"`
		UserID            uuid.UUID  `json:"user_id"`
		Vertical          string     `json:"vertical"`
		OfferID           *uuid.UUID `json:"offer_id"`
		DomainRecordID    *uuid.UUID `json:"domain_record_id"`
		DomainTable       *string    `json:"domain_table"`
		ServiceTitle      string     `json:"service_title"`
		ProviderName      *string    `json:"provider_name"`
		ScheduledAt       *time.Time `json:"scheduled_at"`
		Address           *string    `json:"address"`
		AmountPaisa       int64      `json:"amount_paisa"`
		PaymentMethod     string     `json:"payment_method"`
		PaymentStatus     string     `json:"payment_status"`
		Status            string     `json:"status"`
		CancelReason      string     `json:"cancel_reason"`
		TicketCode        string     `json:"ticket_code"`
		SeatLabelsRaw     []byte     `json:"-" gorm:"column:seat_labels"`
		Quantity          int        `json:"quantity"`
		Notes             string     `json:"notes"`
		Rating            *int       `json:"rating"`
		CreatedAt         time.Time  `json:"created_at"`
		CustomerName      string     `json:"customer_name"`
		CustomerPhone     string     `json:"customer_phone"`
		MeetingURL        string     `json:"meeting_url"`
		Diagnosis         string     `json:"diagnosis"`
		PrescriptionRaw   []byte     `json:"-" gorm:"column:prescription"`
		PrescriptionNotes string     `json:"prescription_notes"`
	}
	if err := h.db.WithContext(r.Context()).Raw(sql, listArgs...).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]map[string]interface{}, 0, len(rows))
	for _, r := range rows {
		var rx interface{}
		if len(r.PrescriptionRaw) > 0 {
			_ = json.Unmarshal(r.PrescriptionRaw, &rx)
		}
		out = append(out, map[string]interface{}{
			"id":                 r.ID,
			"booking_number":     r.BookingNumber,
			"user_id":            r.UserID,
			"vertical":           r.Vertical,
			"offer_id":           r.OfferID,
			"domain_record_id":   r.DomainRecordID,
			"domain_table":       r.DomainTable,
			"service_title":      r.ServiceTitle,
			"provider_name":      r.ProviderName,
			"scheduled_at":       r.ScheduledAt,
			"address":            r.Address,
			"amount_paisa":       r.AmountPaisa,
			"amount_bdt":         float64(r.AmountPaisa) / 100.0,
			"payment_method":     r.PaymentMethod,
			"payment_status":     r.PaymentStatus,
			"status":             r.Status,
			"cancel_reason":      r.CancelReason,
			"ticket_code":        r.TicketCode,
			"seat_labels":        parseStringSlice(r.SeatLabelsRaw),
			"quantity":           r.Quantity,
			"notes":              r.Notes,
			"rating":             r.Rating,
			"created_at":         r.CreatedAt,
			"customer_name":      r.CustomerName,
			"customer_phone":     r.CustomerPhone,
			"meeting_url":        r.MeetingURL,
			"diagnosis":          r.Diagnosis,
			"prescription":       rx,
			"prescription_notes": r.PrescriptionNotes,
		})
	}
	if includeMeta {
		response.Success(w, http.StatusOK, "Admin vertical bookings", map[string]interface{}{
			"items":             out,
			"total":             stats.Total,
			"gross_value_paisa": stats.GrossValuePaisa,
			"limit":             limit,
			"offset":            offset,
		})
		return
	}
	response.Success(w, http.StatusOK, "Admin vertical bookings", out)
}

func (h *Handler) AdminUpdateVerticalBookingStatus(w http.ResponseWriter, r *http.Request) {
	ensureVerticalsAdminSchema(h.db)
	adminID := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid booking ID")
		return
	}
	var req struct {
		Status       string `json:"status"`
		CancelReason string `json:"cancel_reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	target := strings.ToLower(strings.TrimSpace(req.Status))
	switch target {
	case "confirmed", "in_progress", "completed", "cancelled":
	default:
		response.Error(w, http.StatusBadRequest, "Invalid booking status")
		return
	}

	if target == "cancelled" {
		if err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
			return h.cancelVerticalBookingTx(tx, id, adminID, true, req.CancelReason)
		}); err != nil {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		h.writeAudit(r, "cancel_vertical_booking", "service_bookings", id.String(), req)
		response.Success(w, http.StatusOK, "Booking cancelled & refunded if applicable", nil)
		return
	}

	err = h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var sb struct {
			ID             uuid.UUID
			Status         string
			DomainRecordID *uuid.UUID
			DomainTable    *string
		}
		if err := tx.Raw(`SELECT id, status, domain_record_id, domain_table FROM service_bookings WHERE id = ? FOR UPDATE`, id).Scan(&sb).Error; err != nil || sb.ID == uuid.Nil {
			return fmt.Errorf("booking not found")
		}
		if strings.EqualFold(sb.Status, "cancelled") {
			return fmt.Errorf("বাতিল হয়ে যাওয়া বুকিংয়ের স্ট্যাটাস আর পরিবর্তন করা যাবে না")
		}
		payUpd := ""
		if target == "completed" {
			payUpd = ", payment_status = CASE WHEN payment_status = 'pending' THEN 'paid' ELSE payment_status END"
		}
		if err := tx.Exec(fmt.Sprintf(`UPDATE service_bookings SET status = ?, updated_at = now()%s WHERE id = ?`, payUpd), target, sb.ID).Error; err != nil {
			return err
		}
		if sb.DomainRecordID != nil && sb.DomainTable != nil && allowedVerticalDomainTables[*sb.DomainTable] {
			domSt := mapDomainStatus(*sb.DomainTable, target)
			_ = tx.Exec(fmt.Sprintf(`UPDATE %s SET status = ? WHERE id = ?`, *sb.DomainTable), domSt, *sb.DomainRecordID).Error
		}
		return nil
	})
	if err != nil {
		response.Error(w, http.StatusConflict, err.Error())
		return
	}
	h.writeAudit(r, "update_vertical_booking_status", "service_bookings", id.String(), req)
	response.Success(w, http.StatusOK, "Booking status updated", nil)
}

// AdminUpdateVerticalBooking lets an admin edit schedule, address, provider, amount, or notes on a service booking.
func (h *Handler) AdminUpdateVerticalBooking(w http.ResponseWriter, r *http.Request) {
	ensureVerticalsAdminSchema(h.db)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid booking ID")
		return
	}
	var req struct {
		ScheduledAt  *string  `json:"scheduled_at"`
		Address      *string  `json:"address"`
		ProviderName *string  `json:"provider_name"`
		AmountBDT    *float64 `json:"amount_bdt"`
		Notes        *string  `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	var cur struct {
		ID     uuid.UUID
		Status string
	}
	if err := h.db.WithContext(r.Context()).Raw(`SELECT id, status FROM service_bookings WHERE id = ?`, id).Scan(&cur).Error; err != nil || cur.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Booking not found")
		return
	}
	st := strings.ToLower(strings.TrimSpace(cur.Status))
	if st == "cancelled" || st == "completed" {
		response.Error(w, http.StatusBadRequest, fmt.Sprintf("Booking cannot be edited when status is %s", st))
		return
	}

	setClauses := []string{"updated_at = now()"}
	args := []interface{}{}

	if req.ScheduledAt != nil {
		raw := strings.TrimSpace(*req.ScheduledAt)
		if raw == "" {
			setClauses = append(setClauses, "scheduled_at = NULL")
		} else {
			var parsed time.Time
			var parseErr error
			for _, layout := range []string{time.RFC3339, "2006-01-02T15:04", "2006-01-02 15:04:05", "2006-01-02 15:04"} {
				parsed, parseErr = time.ParseInLocation(layout, raw, dhakaLocation())
				if parseErr == nil {
					break
				}
			}
			if parseErr != nil {
				response.Error(w, http.StatusBadRequest, "Invalid scheduled_at datetime format")
				return
			}
			setClauses = append(setClauses, "scheduled_at = ?")
			args = append(args, parsed)
		}
	}
	if req.Address != nil {
		addr := strings.TrimSpace(*req.Address)
		if len(addr) > 400 {
			response.Error(w, http.StatusBadRequest, "Address too long (max 400 chars)")
			return
		}
		setClauses = append(setClauses, "address = ?")
		args = append(args, addr)
	}
	if req.ProviderName != nil {
		prov := strings.TrimSpace(*req.ProviderName)
		if len(prov) > 150 {
			response.Error(w, http.StatusBadRequest, "Provider name too long (max 150 chars)")
			return
		}
		setClauses = append(setClauses, "provider_name = ?")
		args = append(args, prov)
	}
	if req.AmountBDT != nil {
		if *req.AmountBDT < 0 {
			response.Error(w, http.StatusBadRequest, "Amount must be non-negative")
			return
		}
		paisa := int64(math.Round(*req.AmountBDT * 100))
		setClauses = append(setClauses, "amount_paisa = ?")
		args = append(args, paisa)
	}
	if req.Notes != nil {
		notes := strings.TrimSpace(*req.Notes)
		if len(notes) > 1000 {
			response.Error(w, http.StatusBadRequest, "Notes too long (max 1000 chars)")
			return
		}
		setClauses = append(setClauses, "notes = ?")
		args = append(args, notes)
	}

	if len(setClauses) == 1 {
		response.Error(w, http.StatusBadRequest, "No fields provided to update")
		return
	}
	args = append(args, id)
	sql := fmt.Sprintf("UPDATE service_bookings SET %s WHERE id = ?", strings.Join(setClauses, ", "))
	if err := h.db.WithContext(r.Context()).Exec(sql, args...).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update booking", err.Error())
		return
	}
	h.writeAudit(r, "admin.vertical_booking.edit", "service_bookings", id.String(), req)
	response.Success(w, http.StatusOK, "Booking updated", nil)
}

func (h *Handler) AdminSaveTelehealthPrescription(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid booking ID")
		return
	}
	var req struct {
		Diagnosis         string                   `json:"diagnosis"`
		Prescription      []map[string]interface{} `json:"prescription"`
		PrescriptionNotes string                   `json:"prescription_notes"`
		MeetingURL        string                   `json:"meeting_url"`
		MarkCompleted     bool                     `json:"mark_completed"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	rxBytes, _ := json.Marshal(req.Prescription)
	if len(rxBytes) == 0 || string(rxBytes) == "null" {
		rxBytes = []byte("[]")
	}

	err = h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var sb struct {
			ID             uuid.UUID
			DomainRecordID *uuid.UUID
			DomainTable    *string
			Vertical       string
		}
		if err := tx.Raw(`SELECT id, domain_record_id, domain_table, vertical FROM service_bookings WHERE id = ? FOR UPDATE`, id).Scan(&sb).Error; err != nil || sb.ID == uuid.Nil {
			return fmt.Errorf("booking not found")
		}
		if sb.Vertical != "telehealth" || sb.DomainRecordID == nil {
			return fmt.Errorf("only telehealth bookings support prescriptions")
		}
		sessStatus := "in_progress"
		bkStatus := "in_progress"
		if req.MarkCompleted {
			sessStatus = "completed"
			bkStatus = "completed"
		}
		if err := tx.Exec(`
			UPDATE telehealth_sessions
			SET diagnosis = ?, prescription = ?::jsonb, prescription_notes = ?,
			    meeting_url = COALESCE(NULLIF(?, ''), meeting_url),
			    status = ?, ended_at = CASE WHEN ? = 'completed' THEN now() ELSE ended_at END
			WHERE id = ?`,
			strings.TrimSpace(req.Diagnosis), string(rxBytes), strings.TrimSpace(req.PrescriptionNotes),
			strings.TrimSpace(req.MeetingURL), sessStatus, sessStatus, *sb.DomainRecordID,
		).Error; err != nil {
			return err
		}
		return tx.Exec(`UPDATE service_bookings SET status = ?, updated_at = now() WHERE id = ?`, bkStatus, sb.ID).Error
	})
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	h.writeAudit(r, "save_telehealth_prescription", "service_bookings", id.String(), req)
	response.Success(w, http.StatusOK, "E-Prescription saved", nil)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
