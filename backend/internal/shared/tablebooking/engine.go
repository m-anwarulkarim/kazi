// Package tablebooking holds the pure, dependency-free logic behind dine-in
// table reservations: which table (or table combination) best fits a party,
// which time slots are bookable, how long a party occupies a table, and how to
// auto-arrange a quick-setup floor plan. Keeping it free of DB/HTTP code means
// it is fully unit-tested and reused by both the merchant and customer APIs.
package tablebooking

import (
	"sort"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // merchants pick an IANA timezone; embed the db so Windows/alpine builds work
)

// Table is a single bookable table.
type Table struct {
	ID         string
	AreaID     string
	MinCap     int
	MaxCap     int
	Features   []string
	Reservable bool
}

// Combination is a set of tables that can be pushed together for a larger party.
type Combination struct {
	ID       string
	TableIDs []string
	MinCap   int
	MaxCap   int
}

// Booking is an existing reservation that occupies one or more tables.
type Booking struct {
	TableIDs  []string
	Start     time.Time
	End       time.Time
	PartySize int
}

// Request describes the reservation we are trying to place.
type Request struct {
	PartySize  int
	Start      time.Time
	Duration   time.Duration
	Buffer     time.Duration // cleaning time kept free after every booking
	AreaID     string        // optional: only seat in this area
	Preference string        // optional table feature, e.g. "window", "outdoor"
	// ReservableAreas limits seating to areas open for online booking. nil = all areas.
	ReservableAreas map[string]bool
	// OnlyTableIDs, when set, restricts the search to these tables (customer picked a table).
	OnlyTableIDs []string
}

// Assignment is the engine's answer.
type Assignment struct {
	TableIDs []string
	Capacity int
	ComboID  string
	Score    int
}

// Overlaps reports whether a booking [bStart,bEnd) blocks a new booking [start,end)
// once a cleaning buffer is kept after each of them.
func Overlaps(bStart, bEnd, start, end time.Time, buffer time.Duration) bool {
	return start.Before(bEnd.Add(buffer)) && bStart.Before(end.Add(buffer))
}

// BusyTables returns the IDs of tables already taken during [start,end).
func BusyTables(bookings []Booking, start, end time.Time, buffer time.Duration) map[string]bool {
	busy := make(map[string]bool)
	for _, b := range bookings {
		if Overlaps(b.Start, b.End, start, end, buffer) {
			for _, id := range b.TableIDs {
				busy[id] = true
			}
		}
	}
	return busy
}

func hasFeature(features []string, want string) bool {
	if want == "" {
		return false
	}
	for _, f := range features {
		if strings.EqualFold(f, want) {
			return true
		}
	}
	return false
}

func areaAllowed(t Table, req Request) bool {
	if req.AreaID != "" && t.AreaID != req.AreaID {
		return false
	}
	if req.ReservableAreas != nil && !req.ReservableAreas[t.AreaID] {
		return false
	}
	return true
}

// score rewards the tightest fit (fewest empty seats) and a matching preference.
// Single tables beat combinations so tables are only joined when necessary.
func score(capacity, party int, single, prefMatch bool, tablesUsed int) int {
	s := 1000 - (capacity-party)*10
	if single {
		s += 200
	} else {
		s -= tablesUsed * 5
	}
	if prefMatch {
		s += 50
	}
	return s
}

// BestAssignment finds the best free table or combination for req.
// ok is false when nothing fits.
func BestAssignment(tables []Table, combos []Combination, bookings []Booking, req Request) (Assignment, bool) {
	if req.PartySize < 1 {
		return Assignment{}, false
	}
	end := req.Start.Add(req.Duration)
	busy := BusyTables(bookings, req.Start, end, req.Buffer)

	var only map[string]bool
	if len(req.OnlyTableIDs) > 0 {
		only = make(map[string]bool, len(req.OnlyTableIDs))
		for _, id := range req.OnlyTableIDs {
			only[id] = true
		}
	}

	byID := make(map[string]Table, len(tables))
	for _, t := range tables {
		byID[t.ID] = t
	}

	var cands []Assignment
	for _, t := range tables {
		if !t.Reservable || busy[t.ID] || !areaAllowed(t, req) {
			continue
		}
		if only != nil && !only[t.ID] {
			continue
		}
		if req.PartySize < t.MinCap || req.PartySize > t.MaxCap {
			continue
		}
		cands = append(cands, Assignment{
			TableIDs: []string{t.ID},
			Capacity: t.MaxCap,
			Score:    score(t.MaxCap, req.PartySize, true, hasFeature(t.Features, req.Preference), 1),
		})
	}

	for _, c := range combos {
		if len(c.TableIDs) < 2 || req.PartySize < c.MinCap || req.PartySize > c.MaxCap {
			continue
		}
		valid, pref, area := true, false, ""
		for i, id := range c.TableIDs {
			t, found := byID[id]
			if !found || !t.Reservable || busy[id] || !areaAllowed(t, req) {
				valid = false
				break
			}
			if only != nil && !only[id] {
				valid = false
				break
			}
			if i == 0 {
				area = t.AreaID
			} else if t.AreaID != area { // never join tables across areas
				valid = false
				break
			}
			if hasFeature(t.Features, req.Preference) {
				pref = true
			}
		}
		if !valid {
			continue
		}
		ids := append([]string(nil), c.TableIDs...)
		sort.Strings(ids)
		cands = append(cands, Assignment{
			TableIDs: ids,
			Capacity: c.MaxCap,
			ComboID:  c.ID,
			Score:    score(c.MaxCap, req.PartySize, false, pref, len(ids)),
		})
	}

	if len(cands) == 0 {
		return Assignment{}, false
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].Score != cands[j].Score {
			return cands[i].Score > cands[j].Score
		}
		return strings.Join(cands[i].TableIDs, ",") < strings.Join(cands[j].TableIDs, ",")
	})
	return cands[0], true
}

// AssignExact books exactly the tables a customer selected themselves on the
// floor map — not a merchant-predefined Combination. A big party can tap, say,
// two unrelated free 4-tops and sit them as one group even though the merchant
// never wired those two tables together in the floor-plan editor. Every table
// in req.OnlyTableIDs must be free, reservable, and in the same area; their
// combined capacity must fit the party. ok is false when any of that fails.
func AssignExact(tables []Table, bookings []Booking, req Request) (Assignment, bool) {
	if req.PartySize < 1 || len(req.OnlyTableIDs) < 2 {
		return Assignment{}, false
	}
	end := req.Start.Add(req.Duration)
	busy := BusyTables(bookings, req.Start, end, req.Buffer)

	byID := make(map[string]Table, len(tables))
	for _, t := range tables {
		byID[t.ID] = t
	}

	// A table id can appear at most once — a duplicate would double-count capacity.
	seen := make(map[string]bool, len(req.OnlyTableIDs))
	ids := make([]string, 0, len(req.OnlyTableIDs))
	for _, id := range req.OnlyTableIDs {
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) < 2 {
		return Assignment{}, false
	}

	total, area := 0, ""
	for i, id := range ids {
		t, found := byID[id]
		if !found || !t.Reservable || busy[id] || !areaAllowed(t, req) {
			return Assignment{}, false
		}
		if i == 0 {
			area = t.AreaID
		} else if t.AreaID != area { // never join tables across areas
			return Assignment{}, false
		}
		total += t.MaxCap
	}
	// Sanity floor: a party smaller than the table count has no reason to hold
	// this many tables (stops accidental or abusive over-booking).
	if req.PartySize > total || req.PartySize < len(ids) {
		return Assignment{}, false
	}

	sort.Strings(ids)
	return Assignment{TableIDs: ids, Capacity: total, Score: score(total, req.PartySize, false, false, len(ids))}, true
}

// FreeTableIDs lists tables that could seat req on their own (used to colour a
// customer-facing "pick your table" map).
func FreeTableIDs(tables []Table, bookings []Booking, req Request) []string {
	end := req.Start.Add(req.Duration)
	busy := BusyTables(bookings, req.Start, end, req.Buffer)
	out := make([]string, 0)
	for _, t := range tables {
		if t.Reservable && !busy[t.ID] && areaAllowed(t, req) &&
			req.PartySize >= t.MinCap && req.PartySize <= t.MaxCap {
			out = append(out, t.ID)
		}
	}
	sort.Strings(out)
	return out
}

// TurnMinutes returns how long a party of the given size typically stays.
// turns maps a party-size ceiling ("2","4","6"...) to minutes plus an optional
// "default" for anything larger. Falls back to 90 minutes.
func TurnMinutes(turns map[string]int, party int) int {
	best, bestKey := 0, 1<<30
	for k, v := range turns {
		n, err := strconv.Atoi(k)
		if err != nil || v <= 0 {
			continue
		}
		if n >= party && n < bestKey {
			bestKey, best = n, v
		}
	}
	if best > 0 {
		return best
	}
	if v, ok := turns["default"]; ok && v > 0 {
		return v
	}
	return 90
}

// Window is one opening period for a day, "HH:MM" in the merchant's timezone.
// Close may be earlier than Open (service runs past midnight) or "24:00".
type Window struct {
	Open  string `json:"open"`
	Close string `json:"close"`
}

func parseHM(s string) (int, bool) {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) != 2 {
		return 0, false
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || h < 0 || h > 24 || m < 0 || m > 59 || (h == 24 && m != 0) {
		return 0, false
	}
	return h*60 + m, true
}

// DaySlots lists every bookable start time on day (any time on that date in loc).
// A slot is offered when the whole stay fits before closing and it starts no
// earlier than `earliest` (now + minimum lead time).
func DaySlots(day time.Time, loc *time.Location, windows []Window, interval, duration time.Duration, earliest time.Time) []time.Time {
	if interval <= 0 {
		interval = 15 * time.Minute
	}
	d := day.In(loc)
	midnight := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc)
	seen := make(map[int64]bool)
	var out []time.Time
	for _, w := range windows {
		o, ok1 := parseHM(w.Open)
		c, ok2 := parseHM(w.Close)
		if !ok1 || !ok2 {
			continue
		}
		if c <= o {
			c += 24 * 60
		}
		open := midnight.Add(time.Duration(o) * time.Minute)
		lastStart := midnight.Add(time.Duration(c) * time.Minute).Add(-duration)
		for s := open; !s.After(lastStart); s = s.Add(interval) {
			if s.Before(earliest) || seen[s.Unix()] {
				continue
			}
			seen[s.Unix()] = true
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Before(out[j]) })
	return out
}

// CoversStarting sums the guests whose reservation starts in [from,to) — used
// for pacing so the kitchen is not hit by too many arrivals at once.
func CoversStarting(bookings []Booking, from, to time.Time) int {
	total := 0
	for _, b := range bookings {
		if !b.Start.Before(from) && b.Start.Before(to) {
			total += b.PartySize
		}
	}
	return total
}

// Size and Pos are grid-unit footprints used by AutoArrange.
type Size struct{ W, H int }
type Pos struct{ X, Y int }

// AutoArrange lays tables out left-to-right, top-to-bottom on a grid `cols`
// wide, keeping a one-cell aisle around each table. It returns each table's
// position and how many rows the layout needs.
func AutoArrange(sizes []Size, cols int) ([]Pos, int) {
	if cols < 4 {
		cols = 4
	}
	pos := make([]Pos, len(sizes))
	x, y, rowH := 1, 1, 0
	for i, s := range sizes {
		w, h := s.W, s.H
		if w < 1 {
			w = 1
		}
		if h < 1 {
			h = 1
		}
		if x+w > cols-1 && x > 1 {
			x = 1
			y += rowH + 1
			rowH = 0
		}
		pos[i] = Pos{X: x, Y: y}
		x += w + 1
		if h > rowH {
			rowH = h
		}
	}
	rows := y + rowH + 1
	if len(sizes) == 0 {
		rows = 0
	}
	return pos, rows
}
