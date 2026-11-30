package platform

// Customer-side dine-in booking:
//   GET /dine-in/merchants/{id}/availability?date=YYYY-MM-DD&party=4&area=&pref=
//   GET /dine-in/merchants/{id}/floor?time=RFC3339&party=4     (only when the merchant allows table choice)
// and fpReserve, which CreateReservation uses to place a dine-in booking on a
// real table under a per-merchant lock so two guests can never get the same table.

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/tablebooking"
	"gorm.io/gorm"
)

type fpSlot struct {
	Time      time.Time `json:"time"`
	Label     string    `json:"label"`
	Available bool      `json:"available"`
}

func (h *Handler) fpMerchantParam(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	raw := strings.TrimSpace(chi.URLParam(r, "id"))
	if raw == "" {
		fpBad("invalid_merchant", "Restaurant is required", "রেস্টুরেন্ট আইডি দিন").write(w)
		return uuid.Nil, false
	}
	mid, err := uuid.Parse(raw)
	if err == nil {
		return mid, true
	}
	// Fallback to slug lookup if param is not a UUID
	var midStr string
	if err := h.db.WithContext(r.Context()).Raw(`SELECT id::text FROM merchants WHERE slug = ? LIMIT 1`, raw).Row().Scan(&midStr); err == nil && midStr != "" {
		if parsed, err := uuid.Parse(midStr); err == nil {
			return parsed, true
		}
	}
	fpBad("invalid_merchant", "Invalid restaurant", "রেস্টুরেন্ট সঠিক নয়").write(w)
	return uuid.Nil, false
}

// fpSlotAvailability evaluates every slot of a day for one party.
func fpSlotAvailability(s fpSettings, l fpLayout, bookings []tablebooking.Booking, slots []time.Time, party int, area, pref string) []fpSlot {
	tables, combos, reservable, _ := fpEngineTables(l, true)
	loc := s.location()
	dur := time.Duration(tablebooking.TurnMinutes(s.TurnTimes, party)) * time.Minute
	buffer := time.Duration(s.BufferMin) * time.Minute
	interval := time.Duration(s.SlotIntervalMin) * time.Minute
	out := make([]fpSlot, 0, len(slots))
	for _, st := range slots {
		ok := true
		if s.MaxCoversPerSlot != nil && tablebooking.CoversStarting(bookings, st, st.Add(interval))+party > *s.MaxCoversPerSlot {
			ok = false
		}
		if ok && len(tables) > 0 {
			_, ok = tablebooking.BestAssignment(tables, combos, bookings, tablebooking.Request{
				PartySize: party, Start: st, Duration: dur, Buffer: buffer, AreaID: area, Preference: pref, ReservableAreas: reservable,
			})
		}
		out = append(out, fpSlot{Time: st, Label: st.In(loc).Format("15:04"), Available: ok})
	}
	return out
}

func fpHasTables(l fpLayout) bool {
	for _, a := range l.Areas {
		if a.IsActive && a.IsReservable {
			for _, t := range a.Tables {
				if t.IsActive && t.IsReservable {
					return true
				}
			}
		}
	}
	return false
}

func (h *Handler) DineInAvailability(w http.ResponseWriter, r *http.Request) {
	mid, ok := h.fpMerchantParam(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	var exists int64
	if err := h.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM merchants WHERE id = ?`, mid).Scan(&exists).Error; err != nil || exists == 0 {
		(&fpError{Status: http.StatusNotFound, Code: "not_found", En: "Restaurant not found", Bn: "রেস্টুরেন্ট পাওয়া যায়নি"}).write(w)
		return
	}
	s, err := h.fpLoadSettings(ctx, mid)
	if err != nil {
		merchantFixInternal(w, "dinein.availability.settings", err)
		return
	}
	loc := s.location()
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	day := today
	if d := strings.TrimSpace(r.URL.Query().Get("date")); d != "" {
		parsed, err := time.ParseInLocation("2006-01-02", d, loc)
		if err != nil {
			fpBad("invalid_date", "Date must be YYYY-MM-DD", "তারিখ YYYY-MM-DD আকারে দিন").write(w)
			return
		}
		day = parsed
	}
	party, _ := strconv.Atoi(r.URL.Query().Get("party"))
	if party < 1 {
		party = 2
	}
	area := strings.TrimSpace(r.URL.Query().Get("area"))
	if !fpIsUUID(area) {
		area = ""
	}
	pref := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("pref")))
	if !fpFeatureRe.MatchString(pref) {
		pref = ""
	}

	layout, err := h.fpLoadLayout(ctx, h.db, mid, true)
	if err != nil {
		merchantFixInternal(w, "dinein.availability.layout", err)
		return
	}
	areas := []map[string]interface{}{}
	featureSet := map[string]bool{}
	for _, a := range layout.Areas {
		if !a.IsReservable {
			continue
		}
		areas = append(areas, map[string]interface{}{"id": a.ID, "name": a.Name, "name_bn": a.NameBn})
		for _, t := range a.Tables {
			if t.IsReservable {
				for _, f := range t.Features {
					featureSet[f] = true
				}
			}
		}
	}
	features := make([]string, 0, len(featureSet))
	for f := range featureSet {
		features = append(features, f)
	}
	sort.Strings(features)

	data := map[string]interface{}{
		"enabled": s.Enabled, "timezone": loc.String(), "date": day.Format("2006-01-02"), "party_size": party,
		"max_party_size": s.MaxPartySize, "max_advance_days": s.MaxAdvanceDays, "slot_interval_min": s.SlotIntervalMin,
		"allow_table_choice": s.AllowTableChoice, "has_floor_plan": fpHasTables(layout),
		"areas": areas, "features": features, "slots": []fpSlot{},
		"duration_min": tablebooking.TurnMinutes(s.TurnTimes, party),
	}
	if !s.Enabled {
		data["reason"] = "disabled"
		response.Success(w, http.StatusOK, "Bookings are closed", data)
		return
	}
	if party > s.MaxPartySize {
		data["reason"] = "party_too_large"
		response.Success(w, http.StatusOK, "Party too large for online booking", data)
		return
	}
	if day.Before(today) || day.After(today.AddDate(0, 0, s.MaxAdvanceDays)) {
		data["reason"] = "date_out_of_range"
		response.Success(w, http.StatusOK, "Date not bookable", data)
		return
	}
	dur := time.Duration(tablebooking.TurnMinutes(s.TurnTimes, party)) * time.Minute
	slots := fpSlotsFor(s, loc, day, dur, now.Add(time.Duration(s.MinLeadMin)*time.Minute))
	bookings, err := fpLoadBookings(ctx, h.db, mid, day.Add(-12*time.Hour), day.Add(36*time.Hour), "")
	if err != nil {
		merchantFixInternal(w, "dinein.availability.bookings", err)
		return
	}
	data["slots"] = fpSlotAvailability(s, layout, bookings, slots, party, area, pref)
	response.Success(w, http.StatusOK, "Availability", data)
}

func (h *Handler) DineInPublicFloor(w http.ResponseWriter, r *http.Request) {
	mid, ok := h.fpMerchantParam(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	s, err := h.fpLoadSettings(ctx, mid)
	if err != nil {
		merchantFixInternal(w, "dinein.floor.settings", err)
		return
	}
	if !s.Enabled || !s.AllowTableChoice {
		(&fpError{Status: http.StatusForbidden, Code: "table_choice_off", En: "This restaurant assigns tables for you",
			Bn: "এই রেস্টুরেন্ট নিজেই আপনার টেবিল ঠিক করে দেয়"}).write(w)
		return
	}
	timeStr := strings.TrimSpace(r.URL.Query().Get("time"))
	var at time.Time
	if timeStr != "" {
		if parsed, err := time.Parse(time.RFC3339, timeStr); err == nil {
			at = parsed
		}
	}
	if at.IsZero() {
		at = time.Now().In(s.location())
	}
	party, _ := strconv.Atoi(r.URL.Query().Get("party"))
	if party < 1 {
		party = 2
	}
	layout, err := h.fpLoadLayout(ctx, h.db, mid, true)
	if err != nil {
		merchantFixInternal(w, "dinein.floor.layout", err)
		return
	}
	tables, _, reservable, _ := fpEngineTables(layout, true)
	bookings, err := fpLoadBookings(ctx, h.db, mid, at.Add(-12*time.Hour), at.Add(12*time.Hour), "")
	if err != nil {
		merchantFixInternal(w, "dinein.floor.bookings", err)
		return
	}
	free := tablebooking.FreeTableIDs(tables, bookings, tablebooking.Request{
		PartySize: party, Start: at, Duration: time.Duration(tablebooking.TurnMinutes(s.TurnTimes, party)) * time.Minute,
		Buffer: time.Duration(s.BufferMin) * time.Minute, ReservableAreas: reservable,
	})
	// Strip live service data; customers only see shapes, seats and availability.
	areas := make([]fpArea, 0, len(layout.Areas))
	for _, a := range layout.Areas {
		if !a.IsReservable {
			continue
		}
		clean := a
		clean.Tables = make([]fpTable, 0, len(a.Tables))
		for _, t := range a.Tables {
			if !t.IsReservable {
				continue
			}
			clean.Tables = append(clean.Tables, fpTable{
				ID: t.ID, AreaID: t.AreaID, Code: t.Code, Shape: t.Shape, MinCapacity: t.MinCapacity, MaxCapacity: t.MaxCapacity,
				X: t.X, Y: t.Y, W: t.W, H: t.H, Rotation: t.Rotation, Features: t.Features, IsReservable: true, IsActive: true,
			})
		}
		areas = append(areas, clean)
	}
	response.Success(w, http.StatusOK, "Floor plan", map[string]interface{}{"areas": areas, "available_table_ids": free})
}

// DineInTableByCode resolves a printed table QR code (e.g. "T-01") to its table_id,
// so the customer's phone — which only sees the human-readable code in the scanned
// URL — can start a QR ordering session without exposing internal table UUIDs on the
// printed card itself.
func (h *Handler) DineInTableByCode(w http.ResponseWriter, r *http.Request) {
	mid, ok := h.fpMerchantParam(w, r)
	if !ok {
		return
	}
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	if code == "" {
		fpBad("invalid_code", "Table code is required", "টেবিল কোড দিতে হবে").write(w)
		return
	}

	var out struct {
		TableID      uuid.UUID `json:"table_id"`
		TableCode    string    `json:"table_code"`
		AreaName     string    `json:"area_name"`
		MerchantName string    `json:"merchant_name"`
		QROrdering   bool      `json:"qr_ordering_enabled"`
	}
	err := h.db.WithContext(r.Context()).Raw(`
		SELECT dt.id AS table_id, dt.code AS table_code, COALESCE(fa.name, '') AS area_name,
		       COALESCE(m.business_name, '') AS merchant_name,
		       COALESCE(mbs.qr_ordering_enabled, FALSE) AS qr_ordering
		FROM dining_tables dt
		JOIN merchants m ON m.id = dt.merchant_id
		LEFT JOIN floor_areas fa ON fa.id = dt.area_id
		LEFT JOIN merchant_booking_settings mbs ON mbs.merchant_id = dt.merchant_id
		WHERE dt.merchant_id = ? AND dt.code = ? AND dt.is_active`, mid, code).Scan(&out).Error
	if err != nil || out.TableID == uuid.Nil {
		fpBad("table_not_found", "Table not found", "টেবিল পাওয়া যায়নি").write(w)
		return
	}
	response.Success(w, http.StatusOK, "Table found", out)
}

// fpReserveInput is the dine-in part of a reservation request.
type fpReserveInput struct {
	UserID     uuid.UUID
	GuestName  string
	GuestPhone string
	PartySize  int
	Time       time.Time
	Notes      string
	AreaID     string
	Preference string
	TableIDs   []string
}

type fpReserveResult struct {
	ID        uuid.UUID `json:"id"`
	QRToken   string    `json:"qr_token"`
	Status    string    `json:"status"`
	TableCode string    `json:"table_code,omitempty"`
	TableIDs  []string  `json:"table_ids,omitempty"`
	Time      time.Time `json:"reservation_time"`
	Duration  int       `json:"duration_min"`
}

// fpReserve validates and places a dine-in reservation. It returns handled=false
// when the merchant has no floor plan yet, so the caller keeps the legacy flow.
func (h *Handler) fpReserve(ctx context.Context, mid uuid.UUID, in fpReserveInput) (fpReserveResult, bool, *fpError) {
	var res fpReserveResult
	s, err := h.fpLoadSettings(ctx, mid)
	if err != nil {
		merchantFixLog("dinein.reserve.settings", err)
		return res, true, &fpError{Status: http.StatusInternalServerError, Code: "internal", En: "Please try again", Bn: "আবার চেষ্টা করুন"}
	}
	layout, err := h.fpLoadLayout(ctx, h.db, mid, true)
	if err != nil {
		merchantFixLog("dinein.reserve.layout", err)
		return res, true, &fpError{Status: http.StatusInternalServerError, Code: "internal", En: "Please try again", Bn: "আবার চেষ্টা করুন"}
	}
	if !fpHasTables(layout) {
		return res, false, nil
	}
	if !s.Enabled {
		return res, true, &fpError{Status: http.StatusForbidden, Code: "bookings_closed", En: "This restaurant is not taking table bookings right now",
			Bn: "এই রেস্টুরেন্ট এখন টেবিল বুকিং নিচ্ছে না"}
	}
	if in.PartySize > s.MaxPartySize {
		return res, true, fpBad("party_too_large", "Please call the restaurant for a group this large", "এত বড় দলের জন্য রেস্টুরেন্টে ফোন করুন")
	}
	loc := s.location()
	now := time.Now()
	if in.Time.Before(now.Add(time.Duration(s.MinLeadMin-1) * time.Minute)) {
		return res, true, fpBad("too_soon", "That time is too soon — please pick a later slot", "সময়টা খুব কাছাকাছি — পরের কোনো স্লট বাছুন")
	}
	if in.Time.After(now.AddDate(0, 0, s.MaxAdvanceDays+1)) {
		return res, true, fpBad("too_far", "That date is too far ahead", "তারিখটা অনেক দূরে")
	}
	dur := time.Duration(tablebooking.TurnMinutes(s.TurnTimes, in.PartySize)) * time.Minute
	interval := time.Duration(s.SlotIntervalMin) * time.Minute
	inHours := false
	var slotStart time.Time
	for _, st := range fpSlotsFor(s, loc, in.Time, dur, time.Time{}) {
		if !in.Time.Before(st) && in.Time.Before(st.Add(interval)) {
			inHours, slotStart = true, st
			break
		}
	}
	if !inHours {
		return res, true, fpBad("outside_hours", "The restaurant isn't seating at that time", "ওই সময়ে রেস্টুরেন্টে বসার ব্যবস্থা নেই")
	}
	if in.AreaID != "" && !fpIsUUID(in.AreaID) {
		in.AreaID = ""
	}
	if !fpFeatureRe.MatchString(in.Preference) {
		in.Preference = ""
	}
	var only []string
	if s.AllowTableChoice {
		for _, id := range in.TableIDs {
			if fpIsUUID(id) {
				only = append(only, id)
			}
		}
	}

	var ferr *fpError
	err = h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := fpLock(tx, mid); err != nil {
			return err
		}
		bookings, err := fpLoadBookings(ctx, tx, mid, in.Time.Add(-12*time.Hour), in.Time.Add(36*time.Hour), "")
		if err != nil {
			return err
		}
		// one guest can't hold several tables around the same time (stops accidental double taps and table hoarding)
		var dup int64
		if err := tx.Raw(`SELECT COUNT(*) FROM table_reservations
			WHERE merchant_id = ? AND user_id = ? AND booking_type = 'dine_in' AND status IN `+fpActiveResStat+`
			  AND reservation_time > ? AND reservation_time < ?`,
			mid, in.UserID, in.Time.Add(-3*time.Hour), in.Time.Add(3*time.Hour)).Scan(&dup).Error; err != nil {
			return err
		}
		if dup > 0 {
			ferr = &fpError{Status: http.StatusConflict, Code: "already_booked",
				En: "You already have a table here around that time — see My reservations",
				Bn: "ওই সময়ের কাছাকাছি এখানে আপনার একটি বুকিং আগেই আছে — 'আমার রিজার্ভেশন' দেখুন"}
			return ferr
		}
		tables, combos, reservable, byID := fpEngineTables(layout, true)
		if s.MaxCoversPerSlot != nil {
			if tablebooking.CoversStarting(bookings, slotStart, slotStart.Add(interval))+in.PartySize > *s.MaxCoversPerSlot {
				ferr = h.fpNoTable(s, layout, bookings, in, dur, "slot_full")
				return ferr
			}
		}
		req := tablebooking.Request{
			PartySize: in.PartySize, Start: in.Time, Duration: dur, Buffer: time.Duration(s.BufferMin) * time.Minute,
			AreaID: in.AreaID, Preference: in.Preference, ReservableAreas: reservable, OnlyTableIDs: only,
		}
		var a tablebooking.Assignment
		var ok bool
		if len(only) >= 2 {
			// Customer multi-selected specific free tables on the floor map
			// themselves — honor that exact set rather than requiring a
			// merchant-predefined Combination to happen to match it.
			a, ok = tablebooking.AssignExact(tables, bookings, req)
		} else {
			a, ok = tablebooking.BestAssignment(tables, combos, bookings, req)
		}
		if !ok {
			ferr = h.fpNoTable(s, layout, bookings, in, dur, "no_table")
			return ferr
		}
		status := "pending"
		if s.AutoConfirm {
			status = "confirmed"
		}
		res = fpReserveResult{
			ID: uuid.New(), QRToken: shortToken("RES"), Status: status, TableCode: fpCodes(byID, a.TableIDs),
			TableIDs: a.TableIDs, Time: in.Time, Duration: int(dur / time.Minute),
		}
		return tx.Exec(`
			INSERT INTO table_reservations
				(id, merchant_id, user_id, guest_name, guest_phone, party_size, reservation_time, booking_type, notes, status,
				 qr_token, table_ids, table_code, area_id, duration_min, seating_preference)
			VALUES (?, ?, ?, ?, ?, ?, ?, 'dine_in', NULLIF(?, ''), ?, ?, ?::uuid[], ?, ?::uuid, ?, NULLIF(?, ''))`,
			res.ID, mid, in.UserID, in.GuestName, in.GuestPhone, in.PartySize, in.Time, in.Notes, status,
			res.QRToken, fpArr(a.TableIDs), res.TableCode, byID[a.TableIDs[0]].AreaID, res.Duration, in.Preference).Error
	})
	if ferr != nil {
		return res, true, ferr
	}
	if err != nil {
		merchantFixLog("dinein.reserve", err)
		return res, true, &fpError{Status: http.StatusInternalServerError, Code: "internal", En: "Could not book the table. Please try again.",
			Bn: "টেবিল বুক করা যায়নি। আবার চেষ্টা করুন।"}
	}
	return res, true, nil
}

// fpNoTable builds a 409 with up to three nearby times that are still free.
func (h *Handler) fpNoTable(s fpSettings, l fpLayout, bookings []tablebooking.Booking, in fpReserveInput, dur time.Duration, code string) *fpError {
	loc := s.location()
	earliest := time.Now().Add(time.Duration(s.MinLeadMin) * time.Minute)
	slots := fpSlotAvailability(s, l, bookings, fpSlotsFor(s, loc, in.Time, dur, earliest), in.PartySize, in.AreaID, in.Preference)
	free := []fpSlot{}
	for _, sl := range slots {
		if sl.Available && !sl.Time.Equal(in.Time) {
			free = append(free, sl)
		}
	}
	sort.Slice(free, func(i, j int) bool {
		di, dj := free[i].Time.Sub(in.Time), free[j].Time.Sub(in.Time)
		if di < 0 {
			di = -di
		}
		if dj < 0 {
			dj = -dj
		}
		return di < dj
	})
	if len(free) > 3 {
		free = free[:3]
	}
	sort.Slice(free, func(i, j int) bool { return free[i].Time.Before(free[j].Time) })
	return &fpError{Status: http.StatusConflict, Code: code,
		En:    "No table is free for your party at that time",
		Bn:    "ওই সময়ে আপনার দলের জন্য কোনো টেবিল খালি নেই",
		Extra: map[string]interface{}{"alternatives": free}}
}
