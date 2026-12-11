// verticals_bookings.go manages customer and admin booking lifecycles across all SuperApp service verticals.
package platform

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// ── Customer Vertical Bookings ─────────────────────────────────────────────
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
				return fmt.Errorf("à¦…à¦¬à§ˆà¦§ à¦…à¦«à¦¾à¦° à¦†à¦‡à¦¡à¦¿")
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
				return fmt.Errorf("à¦¸à¦¾à¦°à§à¦­à¦¿à¦¸ à¦…à¦«à¦¾à¦°à¦Ÿà¦¿ à¦–à§à¦à¦œà§‡ à¦ªà¦¾à¦“à§Ÿà¦¾ à¦¯à¦¾à§Ÿà¦¨à¦¿")
			}
			if !off.IsActive {
				return fmt.Errorf("à¦à¦‡ à¦¸à¦¾à¦°à§à¦­à¦¿à¦¸ à¦…à¦«à¦¾à¦°à¦Ÿà¦¿ à¦¬à¦°à§à¦¤à¦®à¦¾à¦¨à§‡ à¦¨à¦¿à¦·à§à¦•à§à¦°à¦¿à§Ÿ à¦°à§Ÿà§‡à¦›à§‡")
			}
			if off.Vertical != req.Vertical {
				return fmt.Errorf("à¦…à¦«à¦¾à¦°à¦Ÿà¦¿ à¦¨à¦¿à¦°à§à¦¬à¦¾à¦šà¦¿à¦¤ à¦¸à¦¾à¦°à§à¦­à¦¿à¦¸à§‡à¦° à¦¸à¦¾à¦¥à§‡ à¦®à¦¿à¦²à¦›à§‡ à¦¨à¦¾")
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
						return fmt.Errorf("à¦¸à¦¿à¦Ÿ %s à¦‡à¦¤à¦¿à¦®à¦§à§à¦¯à§‡ à¦¬à§à¦• à¦¹à§Ÿà§‡ à¦—à§‡à¦›à§‡ â€” à¦…à¦¨à§à¦—à§à¦°à¦¹ à¦•à¦°à§‡ à¦…à¦¨à§à¦¯ à¦¸à¦¿à¦Ÿ à¦¬à§‡à¦›à§‡ à¦¨à¦¿à¦¨", s)
					}
					seen[s] = true
					cleaned = append(cleaned, s)
				}
				if len(cleaned) == 0 {
					return fmt.Errorf("à¦•à¦®à¦ªà¦•à§à¦·à§‡ à¦à¦•à¦Ÿà¦¿ à¦¸à¦ à¦¿à¦• à¦¸à¦¿à¦Ÿ à¦¨à¦¿à¦°à§à¦¬à¦¾à¦šà¦¨ à¦•à¦°à§à¦¨")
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
					return fmt.Errorf("à¦¦à§à¦ƒà¦–à¦¿à¦¤, à¦ªà¦°à§à¦¯à¦¾à¦ªà§à¦¤ à¦¸à¦¿à¦Ÿ/à¦¸à§à¦²à¦Ÿ à¦–à¦¾à¦²à¦¿ à¦¨à§‡à¦‡ (à¦…à¦¬à¦¶à¦¿à¦·à§à¦Ÿ: %d)", maxInt(*off.TotalCapacity-int(bookedQty), 0))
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
				return fmt.Errorf("à¦…à¦«à¦¾à¦° à¦†à¦‡à¦¡à¦¿ à¦…à¦¥à¦¬à¦¾ à¦¸à¦¾à¦°à§à¦­à¦¿à¦¸à§‡à¦° à¦¶à¦¿à¦°à§‹à¦¨à¦¾à¦® à¦ªà§à¦°à§Ÿà§‹à¦œà¦¨")
			}
			offerTitle = strings.TrimSpace(req.ServiceTitle)
			providerName = strings.TrimSpace(req.ProviderName)
			offerMeta = map[string]interface{}{}
			if req.AmountBDT < 0 {
				return fmt.Errorf("à¦…à¦¬à§ˆà¦§ à¦®à§‚à¦²à§à¦¯")
			}
			totalPaisa = int64(math.Round(req.AmountBDT*100)) * int64(qty)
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
				return fmt.Errorf("à¦“à§Ÿà¦¾à¦²à§‡à¦Ÿ à¦ªà¦¾à¦“à§Ÿà¦¾ à¦¯à¦¾à§Ÿà¦¨à¦¿ â€” à¦…à¦¨à§à¦—à§à¦°à¦¹ à¦•à¦°à§‡ à¦Ÿà¦ª-à¦†à¦ª à¦•à¦°à§à¦¨ à¦…à¦¥à¦¬à¦¾ Cash à¦¬à§‡à¦›à§‡ à¦¨à¦¿à¦¨")
			}
			if wal.Balance < totalPaisa {
				return fmt.Errorf("à¦“à§Ÿà¦¾à¦²à§‡à¦Ÿà§‡ à¦ªà¦°à§à¦¯à¦¾à¦ªà§à¦¤ à¦¬à§à¦¯à¦¾à¦²à§‡à¦¨à§à¦¸ à¦¨à§‡à¦‡ (à¦¬à¦°à§à¦¤à¦®à¦¾à¦¨ à¦¬à§à¦¯à¦¾à¦²à§‡à¦¨à§à¦¸: à§³%.2f)", float64(wal.Balance)/100.0)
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
		return fmt.Errorf("à¦¬à§à¦•à¦¿à¦‚ à¦ªà¦¾à¦“à§Ÿà¦¾ à¦¯à¦¾à§Ÿà¦¨à¦¿")
	}
	if !isAdmin && sb.UserID != actorID {
		return fmt.Errorf("à¦à¦‡ à¦¬à§à¦•à¦¿à¦‚ à¦¬à¦¾à¦¤à¦¿à¦² à¦•à¦°à¦¾à¦° à¦…à¦¨à§à¦®à¦¤à¦¿ à¦†à¦ªà¦¨à¦¾à¦° à¦¨à§‡à¦‡")
	}
	if sb.Status == "cancelled" {
		return fmt.Errorf("à¦¬à§à¦•à¦¿à¦‚à¦Ÿà¦¿ à¦‡à¦¤à¦¿à¦®à¦§à§à¦¯à§‡ à¦¬à¦¾à¦¤à¦¿à¦² à¦•à¦°à¦¾ à¦¹à§Ÿà§‡à¦›à§‡")
	}
	if !isAdmin && (sb.Status == "completed" || sb.Status == "in_progress" || sb.Status == "used") {
		return fmt.Errorf("à¦šà¦²à¦®à¦¾à¦¨ à¦¬à¦¾ à¦¸à¦®à§à¦ªà¦¨à§à¦¨ à¦¹à¦“à§Ÿà¦¾ à¦¬à§à¦•à¦¿à¦‚ à¦¬à¦¾à¦¤à¦¿à¦² à¦•à¦°à¦¾ à¦¯à¦¾à¦¬à§‡ à¦¨à¦¾")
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
			return fmt.Errorf("à¦¬à§à¦•à¦¿à¦‚ à¦ªà¦¾à¦“à§Ÿà¦¾ à¦¯à¦¾à§Ÿà¦¨à¦¿")
		}
		if sb.UserID != uid {
			return fmt.Errorf("à¦…à¦¨à§à¦®à¦¤à¦¿ à¦¨à§‡à¦‡")
		}
		if sb.Status == "cancelled" {
			return fmt.Errorf("à¦¬à¦¾à¦¤à¦¿à¦² à¦¬à§à¦•à¦¿à¦‚à§Ÿà§‡ à¦°à§‡à¦Ÿà¦¿à¦‚ à¦¦à§‡à¦“à§Ÿà¦¾ à¦¯à¦¾à¦¬à§‡ à¦¨à¦¾")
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

// â”€â”€ Admin Vertical Offers & Bookings Management â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€

// ── Admin Vertical Bookings & Telehealth Prescriptions ─────────────────────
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
		var curStatus string
		if qErr := h.db.WithContext(r.Context()).Raw(`SELECT status FROM service_bookings WHERE id = ?`, id).Scan(&curStatus).Error; qErr == nil {
			if strings.EqualFold(curStatus, "completed") || strings.EqualFold(curStatus, "cancelled") {
				response.Error(w, http.StatusConflict, "Completed or cancelled service bookings cannot be modified")
				return
			}
		}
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
		cur := strings.ToLower(strings.TrimSpace(sb.Status))
		if cur == "cancelled" || cur == "completed" {
			return fmt.Errorf("completed or cancelled service bookings cannot be modified")
		}
		allowed := map[string]map[string]bool{
			"pending":     {"confirmed": true, "in_progress": true, "completed": true},
			"confirmed":   {"in_progress": true, "completed": true},
			"in_progress": {"completed": true},
		}
		if nextMap, ok := allowed[cur]; ok && !nextMap[target] {
			return fmt.Errorf("cannot transition service booking from %s to %s", cur, target)
		}
		if strings.EqualFold(sb.Status, "cancelled") {
			return fmt.Errorf("à¦¬à¦¾à¦¤à¦¿à¦² à¦¹à§Ÿà§‡ à¦¯à¦¾à¦“à§Ÿà¦¾ à¦¬à§à¦•à¦¿à¦‚à§Ÿà§‡à¦° à¦¸à§à¦Ÿà§à¦¯à¦¾à¦Ÿà¦¾à¦¸ à¦†à¦° à¦ªà¦°à¦¿à¦¬à¦°à§à¦¤à¦¨ à¦•à¦°à¦¾ à¦¯à¦¾à¦¬à§‡ à¦¨à¦¾")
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
				parsed, parseErr = time.ParseInLocation(layout, raw, requestLocation(r.Context()))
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
