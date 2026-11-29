package platform

// Dine-in floor plan: data types, validation, and load/save of a merchant's
// whole layout (areas → tables + decorative objects, plus joinable table
// combinations and booking rules). The HTTP handlers live in
// dinein_floorplan_merchant.go (merchant) and dinein_floorplan_public.go (customer).

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/tablebooking"
	"gorm.io/gorm"
)

const (
	fpMaxAreas   = 20
	fpMaxTables  = 300
	fpMaxObjects = 600
	fpMaxCombos  = 100
)

var (
	fpShapes        = map[string]bool{"round": true, "square": true, "rect": true, "booth": true, "bar": true}
	fpRotations     = map[int]bool{0: true, 90: true, 180: true, 270: true}
	fpLiveStatuses  = map[string]bool{"free": true, "seated": true, "ordered": true, "bill": true, "cleaning": true}
	fpFeatureRe     = regexp.MustCompile(`^[a-z0-9_]{1,20}$`)
	fpCodeRe        = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 _\-]{0,19}$`)
	fpCodeNumRe     = regexp.MustCompile(`^[Tt]-?(\d{1,4})$`)
	fpObjectKinds   = map[string]bool{"door": true, "window": true, "toilet": true, "kitchen": true, "counter": true, "bar": true, "pillar": true, "wall": true, "plant": true, "stairs": true, "cashier": true, "label": true}
	fpWeekdayKeys   = []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}
	fpActiveResStat = "('pending', 'confirmed', 'seated')"
)

// ── API types ──

type fpNextRes struct {
	ID        string    `json:"id"`
	GuestName string    `json:"guest_name"`
	PartySize int       `json:"party_size"`
	Time      time.Time `json:"time"`
	Status    string    `json:"status"`
}

type fpTable struct {
	ID                string     `json:"id"`
	AreaID            string     `json:"area_id"`
	Code              string     `json:"code"`
	Shape             string     `json:"shape"`
	MinCapacity       int        `json:"min_capacity"`
	MaxCapacity       int        `json:"max_capacity"`
	X                 int        `json:"x"`
	Y                 int        `json:"y"`
	W                 int        `json:"w"`
	H                 int        `json:"h"`
	Rotation          int        `json:"rotation"`
	Features          []string   `json:"features"`
	IsReservable      bool       `json:"is_reservable"`
	IsActive          bool       `json:"is_active"`
	LiveStatus        string     `json:"live_status,omitempty"`
	LiveSince         *time.Time `json:"live_since,omitempty"`
	LivePartySize     *int       `json:"live_party_size,omitempty"`
	LiveReservationID *string    `json:"live_reservation_id,omitempty"`
	// derived for the live view only
	DisplayStatus   string     `json:"display_status,omitempty"`
	NextReservation *fpNextRes `json:"next_reservation,omitempty"`
}

type fpObject struct {
	ID       string `json:"id"`
	AreaID   string `json:"area_id"`
	Kind     string `json:"kind"`
	Label    string `json:"label"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	W        int    `json:"w"`
	H        int    `json:"h"`
	Rotation int    `json:"rotation"`
}

type fpArea struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	NameBn       string     `json:"name_bn"`
	SortOrder    int        `json:"sort_order"`
	GridCols     int        `json:"grid_cols"`
	GridRows     int        `json:"grid_rows"`
	IsReservable bool       `json:"is_reservable"`
	IsActive     bool       `json:"is_active"`
	Tables       []fpTable  `json:"tables"`
	Objects      []fpObject `json:"objects"`
}

type fpCombo struct {
	ID          string   `json:"id"`
	TableIDs    []string `json:"table_ids"`
	MinCapacity int      `json:"min_capacity"`
	MaxCapacity int      `json:"max_capacity"`
	IsActive    bool     `json:"is_active"`
}

type fpLayout struct {
	Areas        []fpArea  `json:"areas"`
	Combinations []fpCombo `json:"combinations"`
}

type fpSettings struct {
	Enabled          bool                             `json:"enabled"`
	Timezone         string                           `json:"timezone"`
	SlotIntervalMin  int                              `json:"slot_interval_min"`
	TurnTimes        map[string]int                   `json:"turn_times"`
	BufferMin        int                              `json:"buffer_min"`
	MaxCoversPerSlot *int                             `json:"max_covers_per_slot"`
	MinLeadMin       int                              `json:"min_lead_min"`
	MaxAdvanceDays   int                              `json:"max_advance_days"`
	HoldNoShowMin    int                              `json:"hold_no_show_min"`
	MaxPartySize     int                              `json:"max_party_size"`
	AllowTableChoice bool                             `json:"allow_table_choice"`
	AutoConfirm      bool                             `json:"auto_confirm"`
	ServiceHours     map[string][]tablebooking.Window `json:"service_hours"`
}

// fpError is a bilingual API error with an optional machine-readable payload.
type fpError struct {
	Status int
	Code   string
	En     string
	Bn     string
	Extra  map[string]interface{}
}

func (e *fpError) Error() string { return e.En }

func (e *fpError) write(w http.ResponseWriter) {
	detail := map[string]interface{}{"code": e.Code}
	for k, v := range e.Extra {
		detail[k] = v
	}
	response.Error(w, e.Status, merchantFixBi(e.En, e.Bn), detail)
}

func fpBad(code, en, bn string) *fpError {
	return &fpError{Status: http.StatusBadRequest, Code: code, En: en, Bn: bn}
}

// ── small helpers ──

// fpArr renders IDs/tokens as a Postgres array literal. Callers only pass UUIDs
// or tokens already validated against fpFeatureRe, so no quoting is needed.
func fpArr(items []string) string { return "{" + strings.Join(items, ",") + "}" }

func fpSplit(raw, sep string) []string {
	out := []string{}
	for _, p := range strings.Split(raw, sep) {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func fpIsUUID(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil
}

// fpFootprint is the table's rectangle on the grid after rotation.
func fpFootprint(x, y, w, h, rot int) (int, int, int, int) {
	if rot == 90 || rot == 270 {
		w, h = h, w
	}
	return x, y, w, h
}

func fpRectsOverlap(a, b [4]int) bool {
	return a[0] < b[0]+b[2] && b[0] < a[0]+a[2] && a[1] < b[1]+b[3] && b[1] < a[1]+a[3]
}

func fpDefaultSettings() fpSettings {
	day := []tablebooking.Window{{Open: "11:00", Close: "23:00"}}
	hours := make(map[string][]tablebooking.Window, 7)
	for _, k := range fpWeekdayKeys {
		hours[k] = day
	}
	return fpSettings{
		Enabled: true, Timezone: "Asia/Dhaka", SlotIntervalMin: 15,
		TurnTimes: map[string]int{"2": 60, "4": 75, "6": 90, "8": 105, "default": 120},
		BufferMin: 10, MinLeadMin: 30, MaxAdvanceDays: 30, HoldNoShowMin: 15, MaxPartySize: 20,
		ServiceHours: hours,
	}
}

func (s fpSettings) location() *time.Location {
	if loc, err := time.LoadLocation(s.Timezone); err == nil {
		return loc
	}
	loc, _ := time.LoadLocation("Asia/Dhaka")
	return loc
}

// ── validation ──

func fpValidateSettings(s *fpSettings) *fpError {
	if _, err := time.LoadLocation(strings.TrimSpace(s.Timezone)); err != nil || strings.TrimSpace(s.Timezone) == "" {
		return fpBad("invalid_timezone", "Unknown timezone", "অজানা টাইমজোন")
	}
	s.Timezone = strings.TrimSpace(s.Timezone)
	switch s.SlotIntervalMin {
	case 10, 15, 20, 30, 60:
	default:
		return fpBad("invalid_interval", "Slot interval must be 10, 15, 20, 30 or 60 minutes", "স্লটের ব্যবধান ১০, ১৫, ২০, ৩০ বা ৬০ মিনিট হতে হবে")
	}
	if s.BufferMin < 0 || s.BufferMin > 60 {
		return fpBad("invalid_buffer", "Cleaning buffer must be 0–60 minutes", "পরিষ্কারের সময় ০–৬০ মিনিট হতে হবে")
	}
	if s.MaxCoversPerSlot != nil && *s.MaxCoversPerSlot <= 0 {
		s.MaxCoversPerSlot = nil
	}
	if s.MinLeadMin < 0 || s.MinLeadMin > 1440 || s.MaxAdvanceDays < 1 || s.MaxAdvanceDays > 365 ||
		s.HoldNoShowMin < 0 || s.HoldNoShowMin > 120 || s.MaxPartySize < 1 || s.MaxPartySize > 80 {
		return fpBad("invalid_limits", "One of the booking limits is out of range", "বুকিংয়ের কোনো একটি সীমা সঠিক নয়")
	}
	if len(s.TurnTimes) == 0 {
		s.TurnTimes = fpDefaultSettings().TurnTimes
	}
	for k, v := range s.TurnTimes {
		if _, err := strconv.Atoi(k); err != nil && k != "default" {
			return fpBad("invalid_turn", "Turn-time keys must be party sizes or \"default\"", "টার্ন-টাইমের কী অবশ্যই অতিথির সংখ্যা বা \"default\" হতে হবে")
		}
		if v < 15 || v > 480 {
			return fpBad("invalid_turn", "Turn times must be 15–480 minutes", "টার্ন-টাইম ১৫–৪৮০ মিনিট হতে হবে")
		}
	}
	if s.ServiceHours == nil {
		s.ServiceHours = map[string][]tablebooking.Window{}
	}
	for k, wins := range s.ServiceHours {
		valid := false
		for _, d := range fpWeekdayKeys {
			if d == k {
				valid = true
			}
		}
		if !valid || len(wins) > 4 {
			return fpBad("invalid_hours", "Service hours must use mon…sun with at most 4 periods per day", "সার্ভিস সময় mon…sun দিয়ে এবং দিনে সর্বোচ্চ ৪টি ভাগে দিতে হবে")
		}
		for _, win := range wins {
			if !fpValidHM(win.Open) || !fpValidHM(win.Close) || win.Open == win.Close {
				return fpBad("invalid_hours", "Opening and closing times must be HH:MM and different", "খোলা ও বন্ধের সময় HH:MM আকারে এবং আলাদা হতে হবে")
			}
		}
	}
	return nil
}

func fpValidHM(s string) bool {
	parts := strings.Split(s, ":")
	if len(parts) != 2 || len(parts[0]) != 2 || len(parts[1]) != 2 {
		return false
	}
	h, e1 := strconv.Atoi(parts[0])
	m, e2 := strconv.Atoi(parts[1])
	return e1 == nil && e2 == nil && h >= 0 && m >= 0 && m < 60 && (h < 24 || (h == 24 && m == 0))
}

// fpNormalizeLayout validates an incoming layout in place: trims text, fills
// defaults, checks bounds/overlaps/unique codes, and gives every element a
// server-side ID (unknown client IDs are replaced; combos are remapped).
// existingAreas/existingTables are this merchant's current IDs.
func fpNormalizeLayout(in *fpLayout, existingAreas, existingTables map[string]bool) *fpError {
	if len(in.Areas) > fpMaxAreas {
		return fpBad("too_many_areas", fmt.Sprintf("At most %d areas", fpMaxAreas), fmt.Sprintf("সর্বোচ্চ %dটি এলাকা রাখা যাবে", fpMaxAreas))
	}
	tableIDMap := map[string]string{}
	codes := map[string]bool{}
	nTables, nObjects := 0, 0

	for ai := range in.Areas {
		a := &in.Areas[ai]
		a.Name = strings.TrimSpace(a.Name)
		a.NameBn = strings.TrimSpace(a.NameBn)
		if a.Name == "" || len([]rune(a.Name)) > 60 || len([]rune(a.NameBn)) > 60 {
			return fpBad("invalid_area_name", "Every area needs a name (max 60 characters)", "প্রতিটি এলাকার একটি নাম দিন (সর্বোচ্চ ৬০ অক্ষর)")
		}
		if a.GridCols == 0 {
			a.GridCols = 24
		}
		if a.GridRows == 0 {
			a.GridRows = 16
		}
		if a.GridCols < 6 || a.GridCols > 80 || a.GridRows < 6 || a.GridRows > 80 {
			return fpBad("invalid_grid", "Area grid must be between 6 and 80 cells each way", "এলাকার গ্রিড প্রতিদিকে ৬ থেকে ৮০ ঘরের মধ্যে হতে হবে")
		}
		a.SortOrder = ai
		if !existingAreas[a.ID] {
			a.ID = uuid.New().String()
		}

		rects := make([][4]int, 0, len(a.Tables))
		for ti := range a.Tables {
			t := &a.Tables[ti]
			nTables++
			t.Code = strings.TrimSpace(t.Code)
			if !fpCodeRe.MatchString(t.Code) {
				return fpBad("invalid_code", fmt.Sprintf("Table code %q is invalid (letters, numbers, - or _; max 20)", t.Code),
					fmt.Sprintf("টেবিল কোড %q সঠিক নয় (অক্ষর, সংখ্যা, - বা _; সর্বোচ্চ ২০)", t.Code))
			}
			key := strings.ToLower(t.Code)
			if codes[key] {
				return fpBad("duplicate_code", fmt.Sprintf("Table code %s is used twice", t.Code), fmt.Sprintf("টেবিল কোড %s দুইবার ব্যবহার হয়েছে", t.Code))
			}
			codes[key] = true
			t.Shape = strings.ToLower(strings.TrimSpace(t.Shape))
			if t.Shape == "" {
				t.Shape = "square"
			}
			if !fpShapes[t.Shape] {
				return fpBad("invalid_shape", "Unknown table shape", "অজানা টেবিলের আকৃতি")
			}
			if t.MinCapacity < 1 {
				t.MinCapacity = 1
			}
			if t.MaxCapacity < t.MinCapacity || t.MaxCapacity > 40 {
				return fpBad("invalid_capacity", fmt.Sprintf("Table %s: seats must be 1–40 and max ≥ min", t.Code),
					fmt.Sprintf("টেবিল %s: আসন ১–৪০ এবং সর্বোচ্চ ≥ সর্বনিম্ন হতে হবে", t.Code))
			}
			if !fpRotations[t.Rotation] {
				return fpBad("invalid_rotation", "Rotation must be 0, 90, 180 or 270", "ঘোরানো ০, ৯০, ১৮০ বা ২৭০ হতে হবে")
			}
			if t.W < 1 || t.W > 20 || t.H < 1 || t.H > 20 || t.X < 0 || t.Y < 0 {
				return fpBad("invalid_size", fmt.Sprintf("Table %s has an invalid size or position", t.Code), fmt.Sprintf("টেবিল %s-এর মাপ বা অবস্থান সঠিক নয়", t.Code))
			}
			x, y, w, h := fpFootprint(t.X, t.Y, t.W, t.H, t.Rotation)
			if x+w > a.GridCols || y+h > a.GridRows {
				return fpBad("out_of_bounds", fmt.Sprintf("Table %s is outside the %s floor", t.Code, a.Name),
					fmt.Sprintf("টেবিল %s, %s-এর ফ্লোরের বাইরে চলে গেছে", t.Code, a.Name))
			}
			r := [4]int{x, y, w, h}
			for _, o := range rects {
				if fpRectsOverlap(r, o) {
					return fpBad("tables_overlap", fmt.Sprintf("Table %s overlaps another table", t.Code), fmt.Sprintf("টেবিল %s অন্য টেবিলের উপর পড়েছে", t.Code))
				}
			}
			rects = append(rects, r)
			feats := make([]string, 0, len(t.Features))
			seen := map[string]bool{}
			for _, f := range t.Features {
				f = strings.ToLower(strings.TrimSpace(f))
				if fpFeatureRe.MatchString(f) && !seen[f] && len(feats) < 8 {
					seen[f] = true
					feats = append(feats, f)
				}
			}
			t.Features = feats
			old := t.ID
			if !existingTables[t.ID] {
				t.ID = uuid.New().String()
			}
			if old != "" {
				tableIDMap[old] = t.ID
			}
			tableIDMap[t.ID] = t.ID
			t.AreaID = a.ID
		}

		for oi := range a.Objects {
			o := &a.Objects[oi]
			nObjects++
			o.Kind = strings.ToLower(strings.TrimSpace(o.Kind))
			o.Label = strings.TrimSpace(o.Label)
			if !fpObjectKinds[o.Kind] || len([]rune(o.Label)) > 40 || !fpRotations[o.Rotation] {
				return fpBad("invalid_object", "A floor object is invalid", "একটি ফ্লোর অবজেক্ট সঠিক নয়")
			}
			if o.W < 1 || o.H < 1 || o.X < 0 || o.Y < 0 {
				return fpBad("invalid_object", "A floor object has an invalid size", "একটি ফ্লোর অবজেক্টের মাপ সঠিক নয়")
			}
			x, y, w, h := fpFootprint(o.X, o.Y, o.W, o.H, o.Rotation)
			if x+w > a.GridCols || y+h > a.GridRows {
				return fpBad("out_of_bounds", fmt.Sprintf("An object is outside the %s floor", a.Name), fmt.Sprintf("একটি অবজেক্ট %s-এর ফ্লোরের বাইরে", a.Name))
			}
			o.ID = uuid.New().String()
			o.AreaID = a.ID
		}
	}
	if nTables > fpMaxTables || nObjects > fpMaxObjects {
		return fpBad("too_many_items", fmt.Sprintf("At most %d tables and %d objects", fpMaxTables, fpMaxObjects),
			fmt.Sprintf("সর্বোচ্চ %dটি টেবিল ও %dটি অবজেক্ট রাখা যাবে", fpMaxTables, fpMaxObjects))
	}

	if len(in.Combinations) > fpMaxCombos {
		return fpBad("too_many_combos", fmt.Sprintf("At most %d table combinations", fpMaxCombos), fmt.Sprintf("সর্বোচ্চ %dটি টেবিল জোড়া রাখা যাবে", fpMaxCombos))
	}
	areaOf := map[string]string{}
	capOf := map[string]int{}
	for _, a := range in.Areas {
		for _, t := range a.Tables {
			areaOf[t.ID] = a.ID
			capOf[t.ID] = t.MaxCapacity
		}
	}
	combos := in.Combinations[:0]
	for _, c := range in.Combinations {
		ids := make([]string, 0, len(c.TableIDs))
		seen := map[string]bool{}
		sumCap := 0
		for _, raw := range c.TableIDs {
			id, ok := tableIDMap[raw]
			if !ok || seen[id] {
				continue
			}
			seen[id] = true
			ids = append(ids, id)
			sumCap += capOf[id]
		}
		if len(ids) < 2 {
			continue // a table in this combo was removed — drop the combo quietly
		}
		if len(ids) > 6 {
			return fpBad("invalid_combo", "A combination can join at most 6 tables", "একটি জোড়ায় সর্বোচ্চ ৬টি টেবিল থাকতে পারে")
		}
		for _, id := range ids[1:] {
			if areaOf[id] != areaOf[ids[0]] {
				return fpBad("invalid_combo", "Joined tables must be in the same area", "জোড়া দেওয়া টেবিলগুলো একই এলাকায় থাকতে হবে")
			}
		}
		sort.Strings(ids)
		if c.MaxCapacity <= 0 {
			c.MaxCapacity = sumCap
		}
		if c.MinCapacity < 1 {
			c.MinCapacity = 1
		}
		if c.MaxCapacity < c.MinCapacity || c.MaxCapacity > 80 {
			return fpBad("invalid_combo", "Combination seats must be valid (max ≥ min, ≤ 80)", "জোড়ার আসন সংখ্যা সঠিক নয় (সর্বোচ্চ ≥ সর্বনিম্ন, ≤ ৮০)")
		}
		c.TableIDs = ids
		c.ID = uuid.New().String()
		combos = append(combos, c)
	}
	in.Combinations = combos
	return nil
}

// ── persistence ──

type fpTableRow struct {
	ID                string     `gorm:"column:id"`
	AreaID            string     `gorm:"column:area_id"`
	Code              string     `gorm:"column:code"`
	Shape             string     `gorm:"column:shape"`
	MinCapacity       int        `gorm:"column:min_capacity"`
	MaxCapacity       int        `gorm:"column:max_capacity"`
	X                 int        `gorm:"column:x"`
	Y                 int        `gorm:"column:y"`
	W                 int        `gorm:"column:w"`
	H                 int        `gorm:"column:h"`
	Rotation          int        `gorm:"column:rotation"`
	FeaturesRaw       string     `gorm:"column:features_raw"`
	IsReservable      bool       `gorm:"column:is_reservable"`
	IsActive          bool       `gorm:"column:is_active"`
	LiveStatus        string     `gorm:"column:live_status"`
	LiveSince         *time.Time `gorm:"column:live_since"`
	LivePartySize     *int       `gorm:"column:live_party_size"`
	LiveReservationID *string    `gorm:"column:live_reservation_id"`
}

// fpLoadLayout returns the merchant's floor plan. activeOnly drops disabled
// areas/tables (customer and booking views).
func (h *Handler) fpLoadLayout(ctx context.Context, db *gorm.DB, mid uuid.UUID, activeOnly bool) (fpLayout, error) {
	out := fpLayout{Areas: []fpArea{}, Combinations: []fpCombo{}}
	active := ""
	if activeOnly {
		active = " AND is_active"
	}

	var areas []struct {
		ID           string `gorm:"column:id"`
		Name         string `gorm:"column:name"`
		NameBn       string `gorm:"column:name_bn"`
		SortOrder    int    `gorm:"column:sort_order"`
		GridCols     int    `gorm:"column:grid_cols"`
		GridRows     int    `gorm:"column:grid_rows"`
		IsReservable bool   `gorm:"column:is_reservable"`
		IsActive     bool   `gorm:"column:is_active"`
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT id::text AS id, name, COALESCE(name_bn, '') AS name_bn, sort_order, grid_cols, grid_rows, is_reservable, is_active
		FROM floor_areas WHERE merchant_id = ?`+active+` ORDER BY sort_order, created_at`, mid).Scan(&areas).Error; err != nil {
		return out, err
	}

	var tables []fpTableRow
	if err := db.WithContext(ctx).Raw(`
		SELECT id::text AS id, area_id::text AS area_id, code, shape, min_capacity, max_capacity,
		       x, y, w, h, rotation, array_to_string(features, '|') AS features_raw,
		       is_reservable, is_active, live_status, live_since, live_party_size,
		       live_reservation_id::text AS live_reservation_id
		FROM dining_tables WHERE merchant_id = ?`+active+`
		ORDER BY length(code), code`, mid).Scan(&tables).Error; err != nil {
		return out, err
	}

	var objects []struct {
		ID       string `gorm:"column:id"`
		AreaID   string `gorm:"column:area_id"`
		Kind     string `gorm:"column:kind"`
		Label    string `gorm:"column:label"`
		X        int    `gorm:"column:x"`
		Y        int    `gorm:"column:y"`
		W        int    `gorm:"column:w"`
		H        int    `gorm:"column:h"`
		Rotation int    `gorm:"column:rotation"`
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT id::text AS id, area_id::text AS area_id, kind, COALESCE(label, '') AS label, x, y, w, h, rotation
		FROM floor_objects WHERE merchant_id = ? ORDER BY created_at`, mid).Scan(&objects).Error; err != nil {
		return out, err
	}

	var combos []struct {
		ID          string `gorm:"column:id"`
		TableIDsRaw string `gorm:"column:table_ids_raw"`
		MinCapacity int    `gorm:"column:min_capacity"`
		MaxCapacity int    `gorm:"column:max_capacity"`
		IsActive    bool   `gorm:"column:is_active"`
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT id::text AS id, array_to_string(table_ids, ',') AS table_ids_raw, min_capacity, max_capacity, is_active
		FROM table_combinations WHERE merchant_id = ?`+active+` ORDER BY created_at`, mid).Scan(&combos).Error; err != nil {
		return out, err
	}

	idx := map[string]int{}
	for _, a := range areas {
		idx[a.ID] = len(out.Areas)
		out.Areas = append(out.Areas, fpArea{
			ID: a.ID, Name: a.Name, NameBn: a.NameBn, SortOrder: a.SortOrder, GridCols: a.GridCols, GridRows: a.GridRows,
			IsReservable: a.IsReservable, IsActive: a.IsActive, Tables: []fpTable{}, Objects: []fpObject{},
		})
	}
	present := map[string]bool{}
	for _, t := range tables {
		i, ok := idx[t.AreaID]
		if !ok {
			continue
		}
		present[t.ID] = true
		out.Areas[i].Tables = append(out.Areas[i].Tables, fpTable{
			ID: t.ID, AreaID: t.AreaID, Code: t.Code, Shape: t.Shape, MinCapacity: t.MinCapacity, MaxCapacity: t.MaxCapacity,
			X: t.X, Y: t.Y, W: t.W, H: t.H, Rotation: t.Rotation, Features: fpSplit(t.FeaturesRaw, "|"),
			IsReservable: t.IsReservable, IsActive: t.IsActive, LiveStatus: t.LiveStatus, LiveSince: t.LiveSince,
			LivePartySize: t.LivePartySize, LiveReservationID: t.LiveReservationID,
		})
	}
	for _, o := range objects {
		if i, ok := idx[o.AreaID]; ok {
			out.Areas[i].Objects = append(out.Areas[i].Objects, fpObject{
				ID: o.ID, AreaID: o.AreaID, Kind: o.Kind, Label: o.Label, X: o.X, Y: o.Y, W: o.W, H: o.H, Rotation: o.Rotation,
			})
		}
	}
	for _, c := range combos {
		ids := fpSplit(c.TableIDsRaw, ",")
		ok := len(ids) >= 2
		for _, id := range ids {
			ok = ok && present[id]
		}
		if ok {
			out.Combinations = append(out.Combinations, fpCombo{ID: c.ID, TableIDs: ids, MinCapacity: c.MinCapacity, MaxCapacity: c.MaxCapacity, IsActive: c.IsActive})
		}
	}
	return out, nil
}

func (h *Handler) fpLoadSettings(ctx context.Context, mid uuid.UUID) (fpSettings, error) {
	var rows []struct {
		Enabled          bool   `gorm:"column:enabled"`
		Timezone         string `gorm:"column:timezone"`
		SlotIntervalMin  int    `gorm:"column:slot_interval_min"`
		TurnTimesRaw     string `gorm:"column:turn_times_raw"`
		BufferMin        int    `gorm:"column:buffer_min"`
		MaxCoversPerSlot *int   `gorm:"column:max_covers_per_slot"`
		MinLeadMin       int    `gorm:"column:min_lead_min"`
		MaxAdvanceDays   int    `gorm:"column:max_advance_days"`
		HoldNoShowMin    int    `gorm:"column:hold_no_show_min"`
		MaxPartySize     int    `gorm:"column:max_party_size"`
		AllowTableChoice bool   `gorm:"column:allow_table_choice"`
		AutoConfirm      bool   `gorm:"column:auto_confirm"`
		ServiceHoursRaw  string `gorm:"column:service_hours_raw"`
	}
	if err := h.db.WithContext(ctx).Raw(`
		SELECT enabled, timezone, slot_interval_min, turn_times::text AS turn_times_raw, buffer_min, max_covers_per_slot,
		       min_lead_min, max_advance_days, hold_no_show_min, max_party_size, allow_table_choice, auto_confirm,
		       service_hours::text AS service_hours_raw
		FROM merchant_booking_settings WHERE merchant_id = ?`, mid).Scan(&rows).Error; err != nil {
		return fpDefaultSettings(), err
	}
	if len(rows) == 0 {
		return fpDefaultSettings(), nil
	}
	r := rows[0]
	s := fpSettings{
		Enabled: r.Enabled, Timezone: r.Timezone, SlotIntervalMin: r.SlotIntervalMin, BufferMin: r.BufferMin,
		MaxCoversPerSlot: r.MaxCoversPerSlot, MinLeadMin: r.MinLeadMin, MaxAdvanceDays: r.MaxAdvanceDays,
		HoldNoShowMin: r.HoldNoShowMin, MaxPartySize: r.MaxPartySize, AllowTableChoice: r.AllowTableChoice, AutoConfirm: r.AutoConfirm,
	}
	if json.Unmarshal([]byte(r.TurnTimesRaw), &s.TurnTimes) != nil || len(s.TurnTimes) == 0 {
		s.TurnTimes = fpDefaultSettings().TurnTimes
	}
	if json.Unmarshal([]byte(r.ServiceHoursRaw), &s.ServiceHours) != nil || s.ServiceHours == nil {
		s.ServiceHours = fpDefaultSettings().ServiceHours
	}
	return s, nil
}

func (h *Handler) fpSaveSettings(ctx context.Context, mid uuid.UUID, s fpSettings) error {
	turns, _ := json.Marshal(s.TurnTimes)
	hours, _ := json.Marshal(s.ServiceHours)
	return h.db.WithContext(ctx).Exec(`
		INSERT INTO merchant_booking_settings
			(merchant_id, enabled, timezone, slot_interval_min, turn_times, buffer_min, max_covers_per_slot, min_lead_min,
			 max_advance_days, hold_no_show_min, max_party_size, allow_table_choice, auto_confirm, service_hours, updated_at)
		VALUES (?, ?, ?, ?, ?::jsonb, ?, ?, ?, ?, ?, ?, ?, ?, ?::jsonb, now())
		ON CONFLICT (merchant_id) DO UPDATE SET
			enabled = EXCLUDED.enabled, timezone = EXCLUDED.timezone, slot_interval_min = EXCLUDED.slot_interval_min,
			turn_times = EXCLUDED.turn_times, buffer_min = EXCLUDED.buffer_min, max_covers_per_slot = EXCLUDED.max_covers_per_slot,
			min_lead_min = EXCLUDED.min_lead_min, max_advance_days = EXCLUDED.max_advance_days,
			hold_no_show_min = EXCLUDED.hold_no_show_min, max_party_size = EXCLUDED.max_party_size,
			allow_table_choice = EXCLUDED.allow_table_choice, auto_confirm = EXCLUDED.auto_confirm,
			service_hours = EXCLUDED.service_hours, updated_at = now()`,
		mid, s.Enabled, s.Timezone, s.SlotIntervalMin, string(turns), s.BufferMin, s.MaxCoversPerSlot, s.MinLeadMin,
		s.MaxAdvanceDays, s.HoldNoShowMin, s.MaxPartySize, s.AllowTableChoice, s.AutoConfirm, string(hours),
	).Error
}

func fpLock(tx *gorm.DB, mid uuid.UUID) error {
	return tx.Exec(`SELECT pg_advisory_xact_lock(hashtext(?))`, "dinein:"+mid.String()).Error
}

func (h *Handler) fpExistingIDs(ctx context.Context, tx *gorm.DB, mid uuid.UUID) (map[string]bool, map[string]bool, error) {
	var areaIDs, tableIDs []string
	if err := tx.WithContext(ctx).Raw(`SELECT id::text FROM floor_areas WHERE merchant_id = ?`, mid).Scan(&areaIDs).Error; err != nil {
		return nil, nil, err
	}
	if err := tx.WithContext(ctx).Raw(`SELECT id::text FROM dining_tables WHERE merchant_id = ?`, mid).Scan(&tableIDs).Error; err != nil {
		return nil, nil, err
	}
	a, t := map[string]bool{}, map[string]bool{}
	for _, id := range areaIDs {
		a[id] = true
	}
	for _, id := range tableIDs {
		t[id] = true
	}
	return a, t, nil
}

// fpSaveLayout replaces the merchant's whole floor plan with `in`.
// Tables that disappear but still hold upcoming reservations block the save
// (409 tables_in_use) unless force is set, in which case those reservations
// lose the table and need reassigning.
func (h *Handler) fpSaveLayout(ctx context.Context, mid uuid.UUID, in fpLayout, force bool) *fpError {
	var ferr *fpError
	err := h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := fpLock(tx, mid); err != nil {
			return err
		}
		existingAreas, existingTables, err := h.fpExistingIDs(ctx, tx, mid)
		if err != nil {
			return err
		}
		if ferr = fpNormalizeLayout(&in, existingAreas, existingTables); ferr != nil {
			return ferr
		}

		keptAreas, keptTables := []string{}, []string{}
		for _, a := range in.Areas {
			keptAreas = append(keptAreas, a.ID)
			for _, t := range a.Tables {
				keptTables = append(keptTables, t.ID)
			}
		}
		removed := []string{}
		keep := map[string]bool{}
		for _, id := range keptTables {
			keep[id] = true
		}
		for id := range existingTables {
			if !keep[id] {
				removed = append(removed, id)
			}
		}

		if len(removed) > 0 {
			var inUse []struct {
				GuestName       string    `gorm:"column:guest_name"`
				ReservationTime time.Time `gorm:"column:reservation_time"`
				TableCode       string    `gorm:"column:table_code"`
			}
			if err := tx.Raw(`
				SELECT guest_name, reservation_time, COALESCE(table_code, '') AS table_code FROM table_reservations
				WHERE merchant_id = ? AND status IN `+fpActiveResStat+` AND table_ids && ?::uuid[]
				  AND reservation_time + make_interval(mins => duration_min) > now()
				ORDER BY reservation_time LIMIT 20`, mid, fpArr(removed)).Scan(&inUse).Error; err != nil {
				return err
			}
			if len(inUse) > 0 && !force {
				list := make([]map[string]interface{}, 0, len(inUse))
				for _, r := range inUse {
					list = append(list, map[string]interface{}{"guest_name": r.GuestName, "time": r.ReservationTime, "table_code": r.TableCode})
				}
				ferr = &fpError{Status: http.StatusConflict, Code: "tables_in_use",
					En:    "Some removed tables still have upcoming reservations",
					Bn:    "মুছে ফেলা কিছু টেবিলে এখনো আসন্ন রিজার্ভেশন আছে",
					Extra: map[string]interface{}{"reservations": list}}
				return ferr
			}
			if err := tx.Exec(`
				UPDATE table_reservations
				SET table_ids = ARRAY(SELECT x FROM unnest(table_ids) AS x WHERE NOT (x = ANY(?::uuid[]))),
				    table_code = NULL, updated_at = now()
				WHERE merchant_id = ? AND table_ids && ?::uuid[]`, fpArr(removed), mid, fpArr(removed)).Error; err != nil {
				return err
			}
			if err := tx.Exec(`DELETE FROM dining_tables WHERE merchant_id = ? AND id = ANY(?::uuid[])`, mid, fpArr(removed)).Error; err != nil {
				return err
			}
		}

		if err := tx.Exec(`DELETE FROM floor_objects WHERE merchant_id = ?`, mid).Error; err != nil {
			return err
		}
		if err := tx.Exec(`DELETE FROM table_combinations WHERE merchant_id = ?`, mid).Error; err != nil {
			return err
		}

		for _, a := range in.Areas {
			if err := tx.Exec(`
				INSERT INTO floor_areas (id, merchant_id, name, name_bn, sort_order, grid_cols, grid_rows, is_reservable, is_active)
				VALUES (?::uuid, ?, ?, NULLIF(?, ''), ?, ?, ?, ?, ?)
				ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, name_bn = EXCLUDED.name_bn, sort_order = EXCLUDED.sort_order,
					grid_cols = EXCLUDED.grid_cols, grid_rows = EXCLUDED.grid_rows, is_reservable = EXCLUDED.is_reservable,
					is_active = EXCLUDED.is_active, updated_at = now()
				WHERE floor_areas.merchant_id = EXCLUDED.merchant_id`,
				a.ID, mid, a.Name, a.NameBn, a.SortOrder, a.GridCols, a.GridRows, a.IsReservable, a.IsActive).Error; err != nil {
				return err
			}
		}

		// Park existing codes on unique placeholders so tables can swap codes without
		// tripping the (merchant_id, lower(code)) unique index mid-transaction.
		if err := tx.Exec(`UPDATE dining_tables SET code = '~' || substr(md5(id::text), 1, 18) WHERE merchant_id = ?`, mid).Error; err != nil {
			return err
		}
		for _, a := range in.Areas {
			for _, t := range a.Tables {
				if err := tx.Exec(`
					INSERT INTO dining_tables (id, merchant_id, area_id, code, shape, min_capacity, max_capacity, x, y, w, h, rotation,
					                           features, is_reservable, is_active)
					VALUES (?::uuid, ?, ?::uuid, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?::text[], ?, ?)
					ON CONFLICT (id) DO UPDATE SET area_id = EXCLUDED.area_id, code = EXCLUDED.code, shape = EXCLUDED.shape,
						min_capacity = EXCLUDED.min_capacity, max_capacity = EXCLUDED.max_capacity, x = EXCLUDED.x, y = EXCLUDED.y,
						w = EXCLUDED.w, h = EXCLUDED.h, rotation = EXCLUDED.rotation, features = EXCLUDED.features,
						is_reservable = EXCLUDED.is_reservable, is_active = EXCLUDED.is_active, updated_at = now()
					WHERE dining_tables.merchant_id = EXCLUDED.merchant_id`,
					t.ID, mid, a.ID, t.Code, t.Shape, t.MinCapacity, t.MaxCapacity, t.X, t.Y, t.W, t.H, t.Rotation,
					fpArr(t.Features), t.IsReservable, t.IsActive).Error; err != nil {
					return err
				}
			}
			for _, o := range a.Objects {
				if err := tx.Exec(`
					INSERT INTO floor_objects (id, merchant_id, area_id, kind, label, x, y, w, h, rotation)
					VALUES (?::uuid, ?, ?::uuid, ?, NULLIF(?, ''), ?, ?, ?, ?, ?)`,
					o.ID, mid, a.ID, o.Kind, o.Label, o.X, o.Y, o.W, o.H, o.Rotation).Error; err != nil {
					return err
				}
			}
		}
		if err := tx.Exec(`DELETE FROM floor_areas WHERE merchant_id = ? AND NOT (id = ANY(?::uuid[]))`, mid, fpArr(keptAreas)).Error; err != nil {
			return err
		}
		for _, c := range in.Combinations {
			if err := tx.Exec(`
				INSERT INTO table_combinations (id, merchant_id, table_ids, min_capacity, max_capacity, is_active)
				VALUES (?::uuid, ?, ?::uuid[], ?, ?, ?)`, c.ID, mid, fpArr(c.TableIDs), c.MinCapacity, c.MaxCapacity, c.IsActive).Error; err != nil {
				return err
			}
		}
		// Keep reservation labels in sync with renamed tables.
		return tx.Exec(`
			UPDATE table_reservations tr SET table_code = sub.codes
			FROM (
				SELECT r.id, string_agg(dt.code, '+' ORDER BY dt.code) AS codes
				FROM table_reservations r JOIN dining_tables dt ON dt.id = ANY(r.table_ids)
				WHERE r.merchant_id = ? AND r.status IN `+fpActiveResStat+`
				GROUP BY r.id
			) sub
			WHERE tr.id = sub.id AND tr.table_code IS DISTINCT FROM sub.codes`, mid).Error
	})
	if ferr != nil {
		return ferr
	}
	if err != nil {
		merchantFixLog("floorplan.save", err)
		return &fpError{Status: http.StatusInternalServerError, Code: "internal",
			En: "Could not save the floor plan. Please try again.", Bn: "ফ্লোর প্ল্যান সেভ করা যায়নি। আবার চেষ্টা করুন।"}
	}
	return nil
}

// ── engine glue ──

func fpEngineTables(l fpLayout, onlineOnly bool) ([]tablebooking.Table, []tablebooking.Combination, map[string]bool, map[string]fpTable) {
	var tables []tablebooking.Table
	var combos []tablebooking.Combination
	reservableAreas := map[string]bool{}
	byID := map[string]fpTable{}
	for _, a := range l.Areas {
		if !a.IsActive {
			continue
		}
		if a.IsReservable || !onlineOnly {
			reservableAreas[a.ID] = true
		}
		for _, t := range a.Tables {
			if !t.IsActive {
				continue
			}
			byID[t.ID] = t
			tables = append(tables, tablebooking.Table{
				ID: t.ID, AreaID: a.ID, MinCap: t.MinCapacity, MaxCap: t.MaxCapacity, Features: t.Features,
				Reservable: t.IsReservable || !onlineOnly,
			})
		}
	}
	for _, c := range l.Combinations {
		if c.IsActive {
			combos = append(combos, tablebooking.Combination{ID: c.ID, TableIDs: c.TableIDs, MinCap: c.MinCapacity, MaxCap: c.MaxCapacity})
		}
	}
	return tables, combos, reservableAreas, byID
}

// fpLoadBookings returns active dine-in reservations overlapping [from,to).
func fpLoadBookings(ctx context.Context, db *gorm.DB, mid uuid.UUID, from, to time.Time, excludeID string) ([]tablebooking.Booking, error) {
	var rows []struct {
		TableIDsRaw     string    `gorm:"column:table_ids_raw"`
		ReservationTime time.Time `gorm:"column:reservation_time"`
		DurationMin     int       `gorm:"column:duration_min"`
		PartySize       int       `gorm:"column:party_size"`
	}
	q := `
		SELECT array_to_string(table_ids, ',') AS table_ids_raw, reservation_time, duration_min, party_size
		FROM table_reservations
		WHERE merchant_id = ? AND booking_type = 'dine_in' AND status IN ` + fpActiveResStat + `
		  AND reservation_time < ? AND reservation_time + make_interval(mins => duration_min) > ?
		  -- a guest who never arrived stops holding the table once the no-show hold has passed
		  AND NOT (status IN ('pending', 'confirmed') AND reservation_time + make_interval(mins => COALESCE(
		      (SELECT hold_no_show_min FROM merchant_booking_settings s WHERE s.merchant_id = table_reservations.merchant_id), 15)) < now())`
	args := []interface{}{mid, to, from}
	if fpIsUUID(excludeID) {
		q += ` AND id <> ?::uuid`
		args = append(args, excludeID)
	}
	if err := db.WithContext(ctx).Raw(q, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]tablebooking.Booking, 0, len(rows))
	for _, r := range rows {
		out = append(out, tablebooking.Booking{
			TableIDs: fpSplit(r.TableIDsRaw, ","), Start: r.ReservationTime,
			End: r.ReservationTime.Add(time.Duration(r.DurationMin) * time.Minute), PartySize: r.PartySize,
		})
	}
	return out, nil
}

func fpCodes(byID map[string]fpTable, ids []string) string {
	codes := make([]string, 0, len(ids))
	for _, id := range ids {
		if t, ok := byID[id]; ok {
			codes = append(codes, t.Code)
		}
	}
	sort.Strings(codes)
	return strings.Join(codes, "+")
}

// fpSlotsFor returns the bookable starts on the local date of `day`, including
// past-midnight windows that began the previous evening.
func fpSlotsFor(s fpSettings, loc *time.Location, day time.Time, duration time.Duration, earliest time.Time) []time.Time {
	interval := time.Duration(s.SlotIntervalMin) * time.Minute
	d := day.In(loc)
	start := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc)
	end := start.AddDate(0, 0, 1)
	var out []time.Time
	for _, ref := range []time.Time{start.AddDate(0, 0, -1), start} {
		key := fpWeekdayKeys[int(ref.Weekday())]
		for _, slot := range tablebooking.DaySlots(ref, loc, s.ServiceHours[key], interval, duration, earliest) {
			if !slot.Before(start) && slot.Before(end) {
				out = append(out, slot)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Before(out[j]) })
	return out
}
