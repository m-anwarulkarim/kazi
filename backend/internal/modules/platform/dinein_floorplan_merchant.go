package platform

// Merchant-side dine-in floor plan API:
//   GET  /restaurants/my/floor                     whole layout + booking settings
//   PUT  /restaurants/my/floor                     save the whole layout (editor)
//   POST /restaurants/my/floor/quick-setup         add N tables of a size without drawing
//   GET  /restaurants/my/floor/templates           list starter layouts
//   POST /restaurants/my/floor/template            replace layout with a starter template
//   GET  /restaurants/my/floor/settings            booking rules
//   PUT  /restaurants/my/floor/settings
//   GET  /restaurants/my/floor/live                live floor + today's reservations
//   PUT  /restaurants/my/floor/tables/{id}/live    seat / bill / cleaning / free a table
//   POST /restaurants/my/floor/walk-in             seat a walk-in on the best free table
//   POST /restaurants/my/reservations/{id}/assign  move a reservation to specific tables

import (
	"context"
	"encoding/json"
	"fmt"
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

func (h *Handler) RegisterFloorPlanMerchantRoutes(p chi.Router) {
	p.Get("/my/floor", h.FloorGetLayout)
	p.Put("/my/floor", h.FloorSaveLayout)
	p.Post("/my/floor/quick-setup", h.FloorQuickSetup)
	p.Get("/my/floor/templates", h.FloorListTemplates)
	p.Post("/my/floor/template", h.FloorApplyTemplate)
	p.Get("/my/floor/settings", h.FloorGetSettings)
	p.Put("/my/floor/settings", h.FloorSaveSettings)
	p.Get("/my/floor/live", h.FloorLive)
	p.Put("/my/floor/tables/{id}/live", h.FloorSetTableLive)
	p.Post("/my/floor/walk-in", h.FloorWalkIn)
	p.Post("/my/reservations/{id}/assign", h.FloorAssignReservation)
}

// editors may change the layout; floor staff may run service.
func (h *Handler) fpEditor(w http.ResponseWriter, r *http.Request) (merchantFixAccess, bool) {
	acc := h.merchantFixAccessFor(r, "")
	return acc, merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleAdmin)
}

func (h *Handler) fpFloorStaff(w http.ResponseWriter, r *http.Request) (merchantFixAccess, bool) {
	acc := h.merchantFixAccessFor(r, "")
	return acc, merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleAdmin,
		merchantFixRoleStaff, merchantFixRoleCashier)
}

func (h *Handler) fpRespondLayout(w http.ResponseWriter, r *http.Request, mid uuid.UUID, msg string) {
	layout, err := h.fpLoadLayout(r.Context(), h.db, mid, false)
	if err != nil {
		merchantFixInternal(w, "floorplan.load", err)
		return
	}
	settings, err := h.fpLoadSettings(r.Context(), mid)
	if err != nil {
		merchantFixInternal(w, "floorplan.settings", err)
		return
	}
	response.Success(w, http.StatusOK, msg, map[string]interface{}{
		"areas": layout.Areas, "combinations": layout.Combinations, "settings": settings,
	})
}

func (h *Handler) FloorGetLayout(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.fpFloorStaff(w, r)
	if !ok {
		return
	}
	h.fpRespondLayout(w, r, acc.MerchantID, "Floor plan")
}

func (h *Handler) FloorSaveLayout(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.fpEditor(w, r)
	if !ok {
		return
	}
	var in fpLayout
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		fpBad("invalid_json", "Invalid floor plan data", "ফ্লোর প্ল্যানের তথ্য সঠিক নয়").write(w)
		return
	}
	if ferr := h.fpSaveLayout(r.Context(), acc.MerchantID, in, r.URL.Query().Get("force") == "true"); ferr != nil {
		ferr.write(w)
		return
	}
	h.fpRespondLayout(w, r, acc.MerchantID, "Floor plan saved")
}

// ── Quick setup & templates ──

type fpGroup struct {
	Count    int      `json:"count"`
	Capacity int      `json:"capacity"`
	Shape    string   `json:"shape"`
	Features []string `json:"features"`
}

func fpSizeFor(shape string, capacity int) (int, int) {
	switch shape {
	case "bar":
		return 1, 1
	case "booth":
		if capacity <= 4 {
			return 3, 2
		}
		return 4, 2
	case "round":
		if capacity <= 2 {
			return 2, 2
		}
		if capacity <= 6 {
			return 3, 3
		}
		return 4, 4
	}
	switch {
	case capacity <= 4:
		return 2, 2
	case capacity <= 6:
		return 3, 2
	case capacity <= 8:
		return 4, 2
	default:
		return 5, 2
	}
}

func fpDefaultShape(capacity int) string {
	if capacity <= 4 {
		return "square"
	}
	return "rect"
}

func fpMinFor(shape string, capacity int) int {
	if shape == "bar" || capacity <= 2 {
		return 1
	}
	return (capacity + 1) / 2
}

// fpNextCodeNumber returns the first free number for auto codes "T-NN".
func fpNextCodeNumber(l fpLayout) int {
	max := 0
	for _, a := range l.Areas {
		for _, t := range a.Tables {
			if m := fpCodeNumRe.FindStringSubmatch(t.Code); m != nil {
				if n, err := strconv.Atoi(m[1]); err == nil && n > max {
					max = n
				}
			}
		}
	}
	return max + 1
}

// fpAppendGroups adds tables for groups to `area`, auto-arranged below what is
// already there. next is the next auto code number; it returns the new value.
func fpAppendGroups(area *fpArea, groups []fpGroup, next int) (int, *fpError) {
	var sizes []tablebooking.Size
	var specs []fpTable
	for _, g := range groups {
		if g.Count <= 0 {
			continue
		}
		if g.Count > 100 || g.Capacity < 1 || g.Capacity > 40 {
			return next, fpBad("invalid_group", "Each group needs 1–100 tables of 1–40 seats", "প্রতিটি গ্রুপে ১–১০০টি টেবিল ও ১–৪০ আসন দিন")
		}
		shape := strings.ToLower(strings.TrimSpace(g.Shape))
		if shape == "" {
			shape = fpDefaultShape(g.Capacity)
		}
		if !fpShapes[shape] {
			return next, fpBad("invalid_shape", "Unknown table shape", "অজানা টেবিলের আকৃতি")
		}
		capacity := g.Capacity
		if shape == "bar" {
			capacity = 1
		}
		w, hgt := fpSizeFor(shape, capacity)
		for i := 0; i < g.Count; i++ {
			sizes = append(sizes, tablebooking.Size{W: w, H: hgt})
			specs = append(specs, fpTable{
				Shape: shape, MinCapacity: fpMinFor(shape, capacity), MaxCapacity: capacity, W: w, H: hgt,
				Features: g.Features, IsReservable: true, IsActive: true,
			})
		}
	}
	if len(specs) == 0 {
		return next, fpBad("empty_setup", "Add at least one table", "অন্তত একটি টেবিল যোগ করুন")
	}
	offsetY := 0
	for _, t := range area.Tables {
		_, y, _, h := fpFootprint(t.X, t.Y, t.W, t.H, t.Rotation)
		if y+h > offsetY {
			offsetY = y + h
		}
	}
	for _, o := range area.Objects {
		if o.Y < offsetY && o.Y+o.H > offsetY { // keep clear of objects straddling the seam
			offsetY = o.Y + o.H
		}
	}
	pos, rows := tablebooking.AutoArrange(sizes, area.GridCols)
	need := offsetY + rows
	if need > 80 {
		return next, fpBad("floor_full", "This area is full — add a new area for more tables", "এই এলাকায় আর জায়গা নেই — আরও টেবিলের জন্য নতুন এলাকা যোগ করুন")
	}
	if need > area.GridRows {
		area.GridRows = need
	}
	for i, t := range specs {
		t.X, t.Y = pos[i].X, pos[i].Y+offsetY
		t.Code = fmt.Sprintf("T-%02d", next)
		next++
		area.Tables = append(area.Tables, t)
	}
	return next, nil
}

func (h *Handler) FloorQuickSetup(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.fpEditor(w, r)
	if !ok {
		return
	}
	var req struct {
		AreaName   string    `json:"area_name"`
		AreaNameBn string    `json:"area_name_bn"`
		Replace    bool      `json:"replace"`
		Force      bool      `json:"force"`
		Groups     []fpGroup `json:"groups"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fpBad("invalid_json", "Invalid request", "অনুরোধ সঠিক নয়").write(w)
		return
	}
	layout := fpLayout{Areas: []fpArea{}, Combinations: []fpCombo{}}
	if !req.Replace {
		var err error
		if layout, err = h.fpLoadLayout(r.Context(), h.db, acc.MerchantID, false); err != nil {
			merchantFixInternal(w, "floorplan.quick.load", err)
			return
		}
	}
	name := strings.TrimSpace(req.AreaName)
	if name == "" {
		name = "Indoor"
	}
	idx := -1
	for i, a := range layout.Areas {
		if strings.EqualFold(a.Name, name) {
			idx = i
		}
	}
	if idx < 0 {
		layout.Areas = append(layout.Areas, fpArea{
			Name: name, NameBn: strings.TrimSpace(req.AreaNameBn), GridCols: 24, GridRows: 12,
			IsReservable: true, IsActive: true, Tables: []fpTable{}, Objects: []fpObject{},
		})
		idx = len(layout.Areas) - 1
	}
	if _, ferr := fpAppendGroups(&layout.Areas[idx], req.Groups, fpNextCodeNumber(layout)); ferr != nil {
		ferr.write(w)
		return
	}
	if ferr := h.fpSaveLayout(r.Context(), acc.MerchantID, layout, req.Force); ferr != nil {
		ferr.write(w)
		return
	}
	h.fpRespondLayout(w, r, acc.MerchantID, "Tables added")
}

type fpTemplateDef struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	NameBn      string `json:"name_bn"`
	Description string `json:"description"`
	DescBn      string `json:"description_bn"`
	Tables      int    `json:"tables"`
	Seats       int    `json:"seats"`
	areas       []fpTemplateArea
}

type fpTemplateArea struct {
	name, nameBn string
	cols         int
	groups       []fpGroup
	objects      func(rows, cols int) []fpObject
}

func fpStandardObjects(rows, cols int) []fpObject {
	return []fpObject{
		{Kind: "door", Label: "Entrance", X: cols/2 - 1, Y: rows - 1, W: 3, H: 1},
		{Kind: "cashier", Label: "Cashier", X: cols - 4, Y: rows - 3, W: 3, H: 2},
		{Kind: "kitchen", Label: "Kitchen", X: cols - 5, Y: 0, W: 5, H: 1},
		{Kind: "toilet", Label: "WC", X: 0, Y: rows - 2, W: 2, H: 2},
	}
}

var fpTemplates = []fpTemplateDef{
	{Key: "cafe_small", Name: "Small café", NameBn: "ছোট ক্যাফে", Description: "8 tables for 2–4 guests", DescBn: "২–৪ জনের ৮টি টেবিল",
		areas: []fpTemplateArea{{name: "Indoor", nameBn: "ভিতরে", cols: 20, groups: []fpGroup{
			{Count: 4, Capacity: 2, Shape: "round"}, {Count: 4, Capacity: 4, Shape: "square"},
		}, objects: fpStandardObjects}}},
	{Key: "family", Name: "Family restaurant", NameBn: "ফ্যামিলি রেস্টুরেন্ট", Description: "15 tables incl. 6- and 8-seaters", DescBn: "৬ ও ৮ জনের টেবিলসহ ১৫টি টেবিল",
		areas: []fpTemplateArea{{name: "Main hall", nameBn: "মূল হল", cols: 26, groups: []fpGroup{
			{Count: 4, Capacity: 2, Shape: "square"}, {Count: 6, Capacity: 4, Shape: "square", Features: []string{}},
			{Count: 3, Capacity: 6, Shape: "rect"}, {Count: 2, Capacity: 8, Shape: "rect", Features: []string{"quiet"}},
		}, objects: fpStandardObjects}}},
	{Key: "bar_booth", Name: "Bar & booths", NameBn: "বার ও বুথ", Description: "Bar stools, booths and a few tables", DescBn: "বার স্টুল, বুথ ও কিছু টেবিল",
		areas: []fpTemplateArea{
			{name: "Bar", nameBn: "বার", cols: 20, groups: []fpGroup{{Count: 8, Capacity: 1, Shape: "bar"}}, objects: func(rows, cols int) []fpObject {
				return []fpObject{{Kind: "bar", Label: "Bar counter", X: 1, Y: 0, W: 15, H: 1}}
			}},
			{name: "Lounge", nameBn: "লাউঞ্জ", cols: 22, groups: []fpGroup{
				{Count: 4, Capacity: 4, Shape: "booth", Features: []string{"sofa"}}, {Count: 4, Capacity: 4, Shape: "square"},
			}, objects: fpStandardObjects},
		}},
	{Key: "rooftop", Name: "Indoor + rooftop", NameBn: "ভিতরে + ছাদ", Description: "Indoor hall and an outdoor rooftop", DescBn: "ভিতরের হল ও খোলা ছাদ",
		areas: []fpTemplateArea{
			{name: "Indoor", nameBn: "ভিতরে", cols: 22, groups: []fpGroup{{Count: 6, Capacity: 4, Shape: "square"}, {Count: 2, Capacity: 6, Shape: "rect"}}, objects: fpStandardObjects},
			{name: "Rooftop", nameBn: "ছাদ", cols: 22, groups: []fpGroup{{Count: 6, Capacity: 4, Shape: "round", Features: []string{"outdoor", "view"}}}, objects: func(rows, cols int) []fpObject {
				return []fpObject{
					{Kind: "stairs", Label: "Stairs", X: 0, Y: rows - 2, W: 2, H: 2},
					{Kind: "plant", X: cols - 2, Y: 0, W: 1, H: 1}, {Kind: "plant", X: cols - 2, Y: rows - 2, W: 1, H: 1},
				}
			}},
		}},
}

func fpBuildTemplate(def fpTemplateDef) (fpLayout, *fpError) {
	l := fpLayout{Areas: []fpArea{}, Combinations: []fpCombo{}}
	next := 1
	for _, ta := range def.areas {
		a := fpArea{Name: ta.name, NameBn: ta.nameBn, GridCols: ta.cols, GridRows: 6, IsReservable: true, IsActive: true,
			Tables: []fpTable{}, Objects: []fpObject{}}
		var ferr *fpError
		if next, ferr = fpAppendGroups(&a, ta.groups, next); ferr != nil {
			return l, ferr
		}
		if ta.objects != nil {
			a.GridRows += 4 // breathing room for door/cashier/WC along the bottom
			if a.GridRows > 80 {
				a.GridRows = 80
			}
			a.Objects = ta.objects(a.GridRows, a.GridCols)
		}
		l.Areas = append(l.Areas, a)
	}
	return l, nil
}

func init() {
	for i := range fpTemplates {
		l, _ := fpBuildTemplate(fpTemplates[i])
		for _, a := range l.Areas {
			for _, t := range a.Tables {
				fpTemplates[i].Tables++
				fpTemplates[i].Seats += t.MaxCapacity
			}
		}
	}
}

func (h *Handler) FloorListTemplates(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.fpEditor(w, r); !ok {
		return
	}
	out := make([]map[string]interface{}, 0, len(fpTemplates))
	for _, t := range fpTemplates {
		l, _ := fpBuildTemplate(t)
		out = append(out, map[string]interface{}{
			"key": t.Key, "name": t.Name, "name_bn": t.NameBn, "description": t.Description, "description_bn": t.DescBn,
			"tables": t.Tables, "seats": t.Seats, "preview": l.Areas,
		})
	}
	response.Success(w, http.StatusOK, "Floor plan templates", out)
}

func (h *Handler) FloorApplyTemplate(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.fpEditor(w, r)
	if !ok {
		return
	}
	var req struct {
		Key   string `json:"key"`
		Force bool   `json:"force"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fpBad("invalid_json", "Invalid request", "অনুরোধ সঠিক নয়").write(w)
		return
	}
	for _, t := range fpTemplates {
		if t.Key == req.Key {
			l, ferr := fpBuildTemplate(t)
			if ferr == nil {
				ferr = h.fpSaveLayout(r.Context(), acc.MerchantID, l, req.Force)
			}
			if ferr != nil {
				ferr.write(w)
				return
			}
			h.fpRespondLayout(w, r, acc.MerchantID, "Template applied")
			return
		}
	}
	fpBad("unknown_template", "Unknown template", "অজানা টেমপ্লেট").write(w)
}

// ── Settings ──

func (h *Handler) FloorGetSettings(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.fpFloorStaff(w, r)
	if !ok {
		return
	}
	s, err := h.fpLoadSettings(r.Context(), acc.MerchantID)
	if err != nil {
		merchantFixInternal(w, "floorplan.settings", err)
		return
	}
	response.Success(w, http.StatusOK, "Booking settings", s)
}

func (h *Handler) FloorSaveSettings(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.fpEditor(w, r)
	if !ok {
		return
	}
	s := fpDefaultSettings()
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		fpBad("invalid_json", "Invalid settings", "সেটিংস সঠিক নয়").write(w)
		return
	}
	if ferr := fpValidateSettings(&s); ferr != nil {
		ferr.write(w)
		return
	}
	if err := h.fpSaveSettings(r.Context(), acc.MerchantID, s); err != nil {
		merchantFixInternal(w, "floorplan.settings.save", err)
		return
	}
	response.Success(w, http.StatusOK, "Booking settings saved", s)
}

// ── Live service ──

type fpLiveReservation struct {
	ID                string     `json:"id" gorm:"column:id"`
	GuestName         string     `json:"guest_name" gorm:"column:guest_name"`
	GuestPhone        string     `json:"guest_phone" gorm:"column:guest_phone"`
	PartySize         int        `json:"party_size" gorm:"column:party_size"`
	ReservationTime   time.Time  `json:"reservation_time" gorm:"column:reservation_time"`
	DurationMin       int        `json:"duration_min" gorm:"column:duration_min"`
	Status            string     `json:"status" gorm:"column:status"`
	TableCode         string     `json:"table_code" gorm:"column:table_code"`
	TableIDsRaw       string     `json:"-" gorm:"column:table_ids_raw"`
	TableIDs          []string   `json:"table_ids" gorm:"-"`
	Notes             string     `json:"notes" gorm:"column:notes"`
	SeatingPreference string     `json:"seating_preference" gorm:"column:seating_preference"`
	SeatedAt          *time.Time `json:"seated_at" gorm:"column:seated_at"`
	QRToken           string     `json:"qr_token" gorm:"column:qr_token"`
}

const fpReservedSoon = 30 * time.Minute

func (h *Handler) FloorLive(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.fpFloorStaff(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	settings, err := h.fpLoadSettings(ctx, acc.MerchantID)
	if err != nil {
		merchantFixInternal(w, "floorplan.live.settings", err)
		return
	}
	loc := settings.location()
	now := time.Now().In(loc)
	day := now
	if d := strings.TrimSpace(r.URL.Query().Get("date")); d != "" {
		if parsed, err := time.ParseInLocation("2006-01-02", d, loc); err == nil {
			day = parsed
		}
	}
	dayStart := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, loc)
	dayEnd := dayStart.AddDate(0, 0, 1)

	layout, err := h.fpLoadLayout(ctx, h.db, acc.MerchantID, false)
	if err != nil {
		merchantFixInternal(w, "floorplan.live.layout", err)
		return
	}
	var res []fpLiveReservation
	if err := h.db.WithContext(ctx).Raw(`
		SELECT id::text AS id, guest_name, COALESCE(guest_phone, '') AS guest_phone, party_size, reservation_time, duration_min,
		       status, COALESCE(table_code, '') AS table_code, array_to_string(table_ids, ',') AS table_ids_raw,
		       COALESCE(notes, '') AS notes, COALESCE(seating_preference, '') AS seating_preference, seated_at, qr_token
		FROM table_reservations
		WHERE merchant_id = ? AND booking_type = 'dine_in' AND reservation_time >= ? AND reservation_time < ?
		ORDER BY reservation_time`, acc.MerchantID, dayStart, dayEnd).Scan(&res).Error; err != nil {
		merchantFixInternal(w, "floorplan.live.reservations", err)
		return
	}
	hold := time.Duration(settings.HoldNoShowMin) * time.Minute
	next := map[string]*fpNextRes{}
	for i := range res {
		res[i].TableIDs = fpSplit(res[i].TableIDsRaw, ",")
		rv := res[i]
		if rv.Status != "pending" && rv.Status != "confirmed" {
			continue
		}
		if rv.ReservationTime.Add(hold).Before(now) {
			continue // past the no-show hold — don't keep the table blocked on the map
		}
		for _, tid := range rv.TableIDs {
			if cur, ok := next[tid]; !ok || rv.ReservationTime.Before(cur.Time) {
				next[tid] = &fpNextRes{ID: rv.ID, GuestName: rv.GuestName, PartySize: rv.PartySize, Time: rv.ReservationTime, Status: rv.Status}
			}
		}
	}
	counts := map[string]int{}
	for ai := range layout.Areas {
		for ti := range layout.Areas[ai].Tables {
			t := &layout.Areas[ai].Tables[ti]
			t.NextReservation = next[t.ID]
			t.DisplayStatus = t.LiveStatus
			if t.LiveStatus == "free" && t.NextReservation != nil && t.NextReservation.Time.Sub(now) <= fpReservedSoon {
				t.DisplayStatus = "reserved"
			}
			if t.IsActive {
				counts[t.DisplayStatus]++
			}
		}
	}
	response.Success(w, http.StatusOK, "Live floor", map[string]interface{}{
		"date": dayStart.Format("2006-01-02"), "timezone": loc.String(), "now": now,
		"areas": layout.Areas, "combinations": layout.Combinations, "reservations": res,
		"counts": counts, "settings": settings,
	})
}

func (h *Handler) FloorSetTableLive(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.fpFloorStaff(w, r)
	if !ok {
		return
	}
	tid := chi.URLParam(r, "id")
	if !fpIsUUID(tid) {
		fpBad("invalid_table", "Invalid table", "টেবিল সঠিক নয়").write(w)
		return
	}
	var req struct {
		Status    string `json:"status"`
		PartySize int    `json:"party_size"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fpBad("invalid_json", "Invalid request", "অনুরোধ সঠিক নয়").write(w)
		return
	}
	st := strings.ToLower(strings.TrimSpace(req.Status))
	if !fpLiveStatuses[st] {
		fpBad("invalid_status", "Invalid table status", "টেবিলের অবস্থা সঠিক নয়").write(w)
		return
	}
	ctx := r.Context()
	err := h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cur []struct {
			LiveStatus        string  `gorm:"column:live_status"`
			LiveReservationID *string `gorm:"column:live_reservation_id"`
		}
		if err := tx.Raw(`SELECT live_status, live_reservation_id::text AS live_reservation_id FROM dining_tables
			WHERE id = ?::uuid AND merchant_id = ? FOR UPDATE`, tid, acc.MerchantID).Scan(&cur).Error; err != nil {
			return err
		}
		if len(cur) == 0 {
			return &fpError{Status: http.StatusNotFound, Code: "not_found", En: "Table not found", Bn: "টেবিল পাওয়া যায়নি"}
		}
		switch st {
		case "free", "cleaning":
			if cur[0].LiveReservationID != nil {
				if err := tx.Exec(`UPDATE table_reservations SET status = 'completed', updated_at = now()
					WHERE id = ?::uuid AND merchant_id = ? AND status = 'seated'`, *cur[0].LiveReservationID, acc.MerchantID).Error; err != nil {
					return err
				}
				// free every table of that party, not just this one
				return tx.Exec(`UPDATE dining_tables SET live_status = ?, live_since = CASE WHEN ? = 'free' THEN NULL ELSE now() END,
					live_party_size = NULL, live_reservation_id = NULL, updated_at = now()
					WHERE merchant_id = ? AND live_reservation_id = ?::uuid`, st, st, acc.MerchantID, *cur[0].LiveReservationID).Error
			}
			return tx.Exec(`UPDATE dining_tables SET live_status = ?, live_since = CASE WHEN ? = 'free' THEN NULL ELSE now() END,
				live_party_size = NULL, live_reservation_id = NULL, updated_at = now() WHERE id = ?::uuid`, st, st, tid).Error
		case "seated":
			if cur[0].LiveStatus != "free" && cur[0].LiveStatus != "cleaning" {
				return &fpError{Status: http.StatusConflict, Code: "table_busy", En: "This table is already occupied", Bn: "এই টেবিলে এখন অতিথি আছেন"}
			}
			if req.PartySize < 1 || req.PartySize > 80 {
				return fpBad("invalid_party", "How many guests?", "কতজন অতিথি?")
			}
			return tx.Exec(`UPDATE dining_tables SET live_status = 'seated', live_since = now(), live_party_size = ?,
				live_reservation_id = NULL, updated_at = now() WHERE id = ?::uuid`, req.PartySize, tid).Error
		default: // ordered, bill
			if cur[0].LiveStatus == "free" || cur[0].LiveStatus == "cleaning" {
				return &fpError{Status: http.StatusConflict, Code: "table_empty", En: "Seat guests at this table first", Bn: "আগে এই টেবিলে অতিথি বসান"}
			}
			return tx.Exec(`UPDATE dining_tables SET live_status = ?, updated_at = now() WHERE merchant_id = ?
				AND (id = ?::uuid OR (live_reservation_id IS NOT NULL AND live_reservation_id =
				     (SELECT live_reservation_id FROM dining_tables WHERE id = ?::uuid)))`, st, acc.MerchantID, tid, tid).Error
		}
	})
	if fe, ok := err.(*fpError); ok {
		fe.write(w)
		return
	}
	if err != nil {
		merchantFixInternal(w, "floorplan.table.live", err)
		return
	}
	response.Success(w, http.StatusOK, "Table updated", map[string]string{"status": st})
}

// fpSeatNowAssignment finds tables free right now (not occupied, not about to
// be needed by a reservation) for a party, including non-online tables.
func (h *Handler) fpSeatNowAssignment(ctx context.Context, tx *gorm.DB, mid uuid.UUID, settings fpSettings, party int, only []string, excludeRes string) (tablebooking.Assignment, map[string]fpTable, bool, error) {
	layout, err := h.fpLoadLayout(ctx, tx, mid, true)
	if err != nil {
		return tablebooking.Assignment{}, nil, false, err
	}
	tables, combos, _, byID := fpEngineTables(layout, false)
	now := time.Now()
	dur := time.Duration(tablebooking.TurnMinutes(settings.TurnTimes, party)) * time.Minute
	buffer := time.Duration(settings.BufferMin) * time.Minute
	bookings, err := fpLoadBookings(ctx, tx, mid, now.Add(-12*time.Hour), now.Add(dur+buffer+time.Hour), excludeRes)
	if err != nil {
		return tablebooking.Assignment{}, nil, false, err
	}
	// A late reservation within the hold window still owns its table; but a
	// party already seated elsewhere doesn't block — live status covers that.
	for _, t := range byID {
		if t.LiveStatus != "free" {
			bookings = append(bookings, tablebooking.Booking{TableIDs: []string{t.ID}, Start: now.Add(-time.Minute), End: now.Add(dur)})
		}
	}
	a, ok := tablebooking.BestAssignment(tables, combos, bookings, tablebooking.Request{
		PartySize: party, Start: now, Duration: dur, Buffer: buffer, OnlyTableIDs: only,
	})
	return a, byID, ok, nil
}

func (h *Handler) FloorWalkIn(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.fpFloorStaff(w, r)
	if !ok {
		return
	}
	var req struct {
		PartySize int      `json:"party_size"`
		TableIDs  []string `json:"table_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.PartySize < 1 || req.PartySize > 80 {
		fpBad("invalid_party", "How many guests?", "কতজন অতিথি?").write(w)
		return
	}
	ctx := r.Context()
	settings, err := h.fpLoadSettings(ctx, acc.MerchantID)
	if err != nil {
		merchantFixInternal(w, "floorplan.walkin.settings", err)
		return
	}
	var seated []string
	var codes string
	err = h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := fpLock(tx, acc.MerchantID); err != nil {
			return err
		}
		var only []string
		for _, id := range req.TableIDs {
			if fpIsUUID(id) {
				only = append(only, id)
			}
		}
		var (
			a    tablebooking.Assignment
			byID map[string]fpTable
			ok   bool
			err  error
		)
		if len(only) > 0 {
			// host picked tables: honour the pick as long as they are free now
			layout, lerr := h.fpLoadLayout(ctx, tx, acc.MerchantID, true)
			if lerr != nil {
				return lerr
			}
			_, _, _, byID = fpEngineTables(layout, false)
			for _, id := range only {
				t, found := byID[id]
				if !found {
					return &fpError{Status: http.StatusNotFound, Code: "not_found", En: "Table not found", Bn: "টেবিল পাওয়া যায়নি"}
				}
				if t.LiveStatus != "free" && t.LiveStatus != "cleaning" {
					return &fpError{Status: http.StatusConflict, Code: "table_busy", En: fmt.Sprintf("Table %s is occupied", t.Code), Bn: fmt.Sprintf("টেবিল %s-এ এখন অতিথি আছেন", t.Code)}
				}
			}
			a, ok = tablebooking.Assignment{TableIDs: only}, true
		} else {
			a, byID, ok, err = h.fpSeatNowAssignment(ctx, tx, acc.MerchantID, settings, req.PartySize, nil, "")
			if err != nil {
				return err
			}
		}
		if !ok {
			return &fpError{Status: http.StatusConflict, Code: "no_table", En: "No free table fits this party right now", Bn: "এই মুহূর্তে এতজনের জন্য কোনো খালি টেবিল নেই"}
		}
		if err := tx.Exec(`UPDATE dining_tables SET live_status = 'seated', live_since = now(), live_party_size = ?,
			live_reservation_id = NULL, updated_at = now() WHERE merchant_id = ? AND id = ANY(?::uuid[])`,
			req.PartySize, acc.MerchantID, fpArr(a.TableIDs)).Error; err != nil {
			return err
		}
		seated, codes = a.TableIDs, fpCodes(byID, a.TableIDs)
		return nil
	})
	if fe, ok := err.(*fpError); ok {
		fe.write(w)
		return
	}
	if err != nil {
		merchantFixInternal(w, "floorplan.walkin", err)
		return
	}
	response.Success(w, http.StatusOK, "Walk-in seated", map[string]interface{}{"table_ids": seated, "table_code": codes})
}

func (h *Handler) FloorAssignReservation(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.fpFloorStaff(w, r)
	if !ok {
		return
	}
	rid := chi.URLParam(r, "id")
	if !fpIsUUID(rid) {
		fpBad("invalid_reservation", "Invalid reservation", "রিজার্ভেশন সঠিক নয়").write(w)
		return
	}
	var req struct {
		TableIDs []string `json:"table_ids"`
		Force    bool     `json:"force"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fpBad("invalid_json", "Invalid request", "অনুরোধ সঠিক নয়").write(w)
		return
	}
	ids := []string{}
	seen := map[string]bool{}
	for _, id := range req.TableIDs {
		if fpIsUUID(id) && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	ctx := r.Context()
	settings, err := h.fpLoadSettings(ctx, acc.MerchantID)
	if err != nil {
		merchantFixInternal(w, "floorplan.assign.settings", err)
		return
	}
	var codes string
	err = h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := fpLock(tx, acc.MerchantID); err != nil {
			return err
		}
		var rows []struct {
			PartySize       int       `gorm:"column:party_size"`
			ReservationTime time.Time `gorm:"column:reservation_time"`
			DurationMin     int       `gorm:"column:duration_min"`
			Status          string    `gorm:"column:status"`
		}
		if err := tx.Raw(`SELECT party_size, reservation_time, duration_min, status FROM table_reservations
			WHERE id = ?::uuid AND merchant_id = ? FOR UPDATE`, rid, acc.MerchantID).Scan(&rows).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return &fpError{Status: http.StatusNotFound, Code: "not_found", En: "Reservation not found", Bn: "রিজার্ভেশন পাওয়া যায়নি"}
		}
		rv := rows[0]
		if rv.Status == "completed" || rv.Status == "cancelled" || rv.Status == "no_show" {
			return fpBad("closed_reservation", "This reservation is already closed", "এই রিজার্ভেশন ইতিমধ্যে বন্ধ")
		}
		layout, err := h.fpLoadLayout(ctx, tx, acc.MerchantID, true)
		if err != nil {
			return err
		}
		_, _, _, byID := fpEngineTables(layout, false)
		capSum, area := 0, ""
		for i, id := range ids {
			t, ok := byID[id]
			if !ok {
				return &fpError{Status: http.StatusNotFound, Code: "not_found", En: "Table not found", Bn: "টেবিল পাওয়া যায়নি"}
			}
			if i == 0 {
				area = t.AreaID
			}
			capSum += t.MaxCapacity
		}
		if len(ids) > 0 && !req.Force {
			if capSum < rv.PartySize {
				return &fpError{Status: http.StatusConflict, Code: "too_small",
					En: fmt.Sprintf("These tables seat %d but the party is %d", capSum, rv.PartySize),
					Bn: fmt.Sprintf("এই টেবিলগুলোতে %d জন বসতে পারে, কিন্তু অতিথি %d জন", capSum, rv.PartySize)}
			}
			bookings, err := fpLoadBookings(ctx, tx, acc.MerchantID, rv.ReservationTime.Add(-12*time.Hour), rv.ReservationTime.Add(12*time.Hour), rid)
			if err != nil {
				return err
			}
			end := rv.ReservationTime.Add(time.Duration(rv.DurationMin) * time.Minute)
			busy := tablebooking.BusyTables(bookings, rv.ReservationTime, end, time.Duration(settings.BufferMin)*time.Minute)
			for _, id := range ids {
				if busy[id] {
					return &fpError{Status: http.StatusConflict, Code: "table_conflict",
						En: fmt.Sprintf("Table %s is booked by someone else at that time", byID[id].Code),
						Bn: fmt.Sprintf("ওই সময়ে টেবিল %s অন্য কেউ বুক করেছেন", byID[id].Code)}
				}
			}
		}
		codes = fpCodes(byID, ids)
		if err := tx.Exec(`UPDATE table_reservations SET table_ids = ?::uuid[], table_code = NULLIF(?, ''),
			area_id = NULLIF(?, '')::uuid, updated_at = now() WHERE id = ?::uuid`, fpArr(ids), codes, area, rid).Error; err != nil {
			return err
		}
		if rv.Status == "seated" { // party already sitting: move them on the live map too
			if err := tx.Exec(`UPDATE dining_tables SET live_status = 'cleaning', live_since = now(), live_party_size = NULL,
				live_reservation_id = NULL WHERE merchant_id = ? AND live_reservation_id = ?::uuid AND NOT (id = ANY(?::uuid[]))`,
				acc.MerchantID, rid, fpArr(ids)).Error; err != nil {
				return err
			}
			return tx.Exec(`UPDATE dining_tables SET live_status = 'seated', live_since = COALESCE(live_since, now()),
				live_party_size = ?, live_reservation_id = ?::uuid WHERE merchant_id = ? AND id = ANY(?::uuid[])`,
				rv.PartySize, rid, acc.MerchantID, fpArr(ids)).Error
		}
		return nil
	})
	if fe, ok := err.(*fpError); ok {
		fe.write(w)
		return
	}
	if err != nil {
		merchantFixInternal(w, "floorplan.assign", err)
		return
	}
	response.Success(w, http.StatusOK, "Reservation tables updated", map[string]interface{}{"table_ids": ids, "table_code": codes})
}

// fpSyncReservationStatus keeps the live map in step when a reservation's
// status changes from the reservations list (seat / complete / cancel / no-show)
// and auto-assigns a table on confirm when none was picked yet.
func (h *Handler) fpSyncReservationStatus(ctx context.Context, mid uuid.UUID, rid uuid.UUID, status string) {
	err := h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := fpLock(tx, mid); err != nil {
			return err
		}
		var rows []struct {
			PartySize       int       `gorm:"column:party_size"`
			ReservationTime time.Time `gorm:"column:reservation_time"`
			DurationMin     int       `gorm:"column:duration_min"`
			TableIDsRaw     string    `gorm:"column:table_ids_raw"`
			BookingType     string    `gorm:"column:booking_type"`
			Preference      string    `gorm:"column:seating_preference"`
		}
		if err := tx.Raw(`SELECT party_size, reservation_time, duration_min, array_to_string(table_ids, ',') AS table_ids_raw,
			booking_type, COALESCE(seating_preference, '') AS seating_preference
			FROM table_reservations WHERE id = ? AND merchant_id = ?`, rid, mid).Scan(&rows).Error; err != nil || len(rows) == 0 {
			return err
		}
		rv := rows[0]
		if rv.BookingType != "dine_in" {
			return nil
		}
		ids := fpSplit(rv.TableIDsRaw, ",")
		switch status {
		case "confirmed":
			if len(ids) > 0 {
				return nil
			}
			settings, err := h.fpLoadSettings(ctx, mid)
			if err != nil {
				return err
			}
			layout, err := h.fpLoadLayout(ctx, tx, mid, true)
			if err != nil {
				return err
			}
			tables, combos, _, byID := fpEngineTables(layout, false)
			if len(tables) == 0 {
				return nil
			}
			bookings, err := fpLoadBookings(ctx, tx, mid, rv.ReservationTime.Add(-12*time.Hour), rv.ReservationTime.Add(12*time.Hour), rid.String())
			if err != nil {
				return err
			}
			a, ok := tablebooking.BestAssignment(tables, combos, bookings, tablebooking.Request{
				PartySize: rv.PartySize, Start: rv.ReservationTime, Duration: time.Duration(rv.DurationMin) * time.Minute,
				Buffer: time.Duration(settings.BufferMin) * time.Minute, Preference: rv.Preference,
			})
			if !ok {
				return nil // host assigns manually from the live view
			}
			return tx.Exec(`UPDATE table_reservations SET table_ids = ?::uuid[], table_code = ?, area_id = ?::uuid WHERE id = ?`,
				fpArr(a.TableIDs), fpCodes(byID, a.TableIDs), byID[a.TableIDs[0]].AreaID, rid).Error
		case "seated":
			if err := tx.Exec(`UPDATE table_reservations SET seated_at = COALESCE(seated_at, now()) WHERE id = ?`, rid).Error; err != nil {
				return err
			}
			if len(ids) == 0 {
				return nil
			}
			return tx.Exec(`UPDATE dining_tables SET live_status = 'seated', live_since = now(), live_party_size = ?,
				live_reservation_id = ? WHERE merchant_id = ? AND id = ANY(?::uuid[])`, rv.PartySize, rid, mid, fpArr(ids)).Error
		case "completed":
			return tx.Exec(`UPDATE dining_tables SET live_status = 'cleaning', live_since = now(), live_party_size = NULL,
				live_reservation_id = NULL WHERE merchant_id = ? AND live_reservation_id = ?`, mid, rid).Error
		case "cancelled", "no_show":
			return tx.Exec(`UPDATE dining_tables SET live_status = 'free', live_since = NULL, live_party_size = NULL,
				live_reservation_id = NULL WHERE merchant_id = ? AND live_reservation_id = ?`, mid, rid).Error
		}
		return nil
	})
	if err != nil {
		merchantFixLog("floorplan.sync", err)
	}
}

// fpOccupiedBy returns the codes of this reservation's tables that another
// party is sitting at right now ("" when they are all free).
func (h *Handler) fpOccupiedBy(ctx context.Context, mid uuid.UUID, rid uuid.UUID) string {
	var codes []string
	_ = h.db.WithContext(ctx).Raw(`
		SELECT dt.code FROM dining_tables dt
		JOIN table_reservations tr ON dt.id = ANY(tr.table_ids)
		WHERE tr.id = ? AND tr.merchant_id = ? AND dt.live_status NOT IN ('free', 'cleaning')
		  AND (dt.live_reservation_id IS NULL OR dt.live_reservation_id <> tr.id)
		ORDER BY dt.code`, rid, mid).Scan(&codes)
	return strings.Join(codes, ", ")
}
