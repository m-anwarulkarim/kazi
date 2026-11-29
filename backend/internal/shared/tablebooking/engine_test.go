package tablebooking

import (
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 1, 19, 0, 0, 0, time.UTC)

func tables() []Table {
	return []Table{
		{ID: "T1", AreaID: "in", MinCap: 1, MaxCap: 2, Reservable: true},
		{ID: "T2", AreaID: "in", MinCap: 2, MaxCap: 4, Reservable: true, Features: []string{"window"}},
		{ID: "T3", AreaID: "in", MinCap: 2, MaxCap: 4, Reservable: true},
		{ID: "T4", AreaID: "in", MinCap: 4, MaxCap: 8, Reservable: true},
		{ID: "P1", AreaID: "out", MinCap: 2, MaxCap: 4, Reservable: true, Features: []string{"outdoor"}},
		{ID: "X1", AreaID: "in", MinCap: 1, MaxCap: 4, Reservable: false},
	}
}

func req(party int) Request {
	return Request{PartySize: party, Start: t0, Duration: 90 * time.Minute, Buffer: 10 * time.Minute}
}

func TestTightestFitWins(t *testing.T) {
	a, ok := BestAssignment(tables(), nil, nil, req(2))
	if !ok || a.TableIDs[0] != "T1" {
		t.Fatalf("party of 2 should get the 2-top T1, got %+v ok=%v", a, ok)
	}
}

func TestMinCapacityRespected(t *testing.T) {
	a, ok := BestAssignment(tables(), nil, nil, req(5))
	if !ok || a.TableIDs[0] != "T4" {
		t.Fatalf("party of 5 needs T4, got %+v", a)
	}
	// a party of 1 must never take the 8-top (min 4)
	for _, id := range FreeTableIDs(tables(), nil, req(1)) {
		if id == "T4" {
			t.Fatal("T4 offered to a party of 1")
		}
	}
}

func TestPreferenceBonus(t *testing.T) {
	r := req(3)
	r.Preference = "window"
	a, _ := BestAssignment(tables(), nil, nil, r)
	if a.TableIDs[0] != "T2" {
		t.Fatalf("window preference should pick T2, got %v", a.TableIDs)
	}
}

func TestNonReservableSkipped(t *testing.T) {
	r := req(1)
	r.OnlyTableIDs = []string{"X1"}
	if _, ok := BestAssignment(tables(), nil, nil, r); ok {
		t.Fatal("non-reservable table was assigned")
	}
}

func TestBusyTableSkippedWithBuffer(t *testing.T) {
	bookings := []Booking{{TableIDs: []string{"T1"}, Start: t0.Add(-90 * time.Minute), End: t0.Add(-5 * time.Minute), PartySize: 2}}
	// T1 frees at 18:55; with a 10 min buffer it is not ready for 19:00.
	a, ok := BestAssignment(tables(), nil, bookings, req(2))
	if !ok || a.TableIDs[0] == "T1" {
		t.Fatalf("T1 should still be cleaning, got %+v", a)
	}
	// ...but is fine 15 minutes later.
	r := req(2)
	r.Start = t0.Add(15 * time.Minute)
	a, _ = BestAssignment(tables(), nil, bookings, r)
	if a.TableIDs[0] != "T1" {
		t.Fatalf("T1 should be free at 19:15, got %v", a.TableIDs)
	}
}

func TestCombinationForLargeParty(t *testing.T) {
	combos := []Combination{{ID: "c1", TableIDs: []string{"T3", "T2"}, MinCap: 5, MaxCap: 8}}
	bookings := []Booking{{TableIDs: []string{"T4"}, Start: t0, End: t0.Add(time.Hour), PartySize: 6}}
	a, ok := BestAssignment(tables(), combos, bookings, req(7))
	if !ok || a.ComboID != "c1" || len(a.TableIDs) != 2 || a.TableIDs[0] != "T2" {
		t.Fatalf("expected combo T2+T3, got %+v ok=%v", a, ok)
	}
	// single table preferred over combo when both fit
	a, _ = BestAssignment(tables(), combos, nil, req(6))
	if a.ComboID != "" {
		t.Fatalf("single T4 should beat combo for 6, got %+v", a)
	}
}

func TestComboNeverCrossesAreas(t *testing.T) {
	combos := []Combination{{ID: "bad", TableIDs: []string{"T3", "P1"}, MinCap: 5, MaxCap: 8}}
	bookings := []Booking{{TableIDs: []string{"T4"}, Start: t0, End: t0.Add(time.Hour)}}
	if _, ok := BestAssignment(tables(), combos, bookings, req(7)); ok {
		t.Fatal("combo across areas must be rejected")
	}
}

func TestReservableAreas(t *testing.T) {
	r := req(3)
	r.ReservableAreas = map[string]bool{"out": true}
	a, ok := BestAssignment(tables(), nil, nil, r)
	if !ok || a.TableIDs[0] != "P1" {
		t.Fatalf("only outdoor area is online-bookable, got %+v", a)
	}
}

func TestTurnMinutes(t *testing.T) {
	turns := map[string]int{"2": 60, "4": 75, "6": 90, "default": 120}
	cases := map[int]int{1: 60, 2: 60, 3: 75, 6: 90, 7: 120, 20: 120}
	for p, want := range cases {
		if got := TurnMinutes(turns, p); got != want {
			t.Errorf("party %d: got %d want %d", p, got, want)
		}
	}
	if TurnMinutes(nil, 4) != 90 {
		t.Error("fallback should be 90")
	}
}

func TestDaySlots(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Dhaka")
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, loc)
	slots := DaySlots(day, loc, []Window{{Open: "12:00", Close: "15:00"}, {Open: "19:00", Close: "23:00"}},
		30*time.Minute, 90*time.Minute, day)
	// lunch 12:00..13:30 (4) + dinner 19:00..21:30 (6)
	if len(slots) != 10 {
		t.Fatalf("got %d slots: %v", len(slots), slots)
	}
	if h, m, _ := slots[len(slots)-1].Clock(); h != 21 || m != 30 {
		t.Fatalf("last dinner seating should be 21:30, got %v", slots[len(slots)-1])
	}
	// minimum lead time hides earlier slots
	late := DaySlots(day, loc, []Window{{Open: "12:00", Close: "15:00"}}, 30*time.Minute, 90*time.Minute,
		time.Date(2026, 12, 1, 12, 40, 0, 0, loc))
	if len(late) != 2 {
		t.Fatalf("expected 13:00 and 13:30, got %v", late)
	}
	// past-midnight window
	night := DaySlots(day, loc, []Window{{Open: "22:00", Close: "02:00"}}, 60*time.Minute, 60*time.Minute, day)
	if len(night) != 4 {
		t.Fatalf("expected 22,23,00,01 got %v", night)
	}
}

func TestCoversStarting(t *testing.T) {
	b := []Booking{{Start: t0, PartySize: 4}, {Start: t0.Add(10 * time.Minute), PartySize: 2}, {Start: t0.Add(15 * time.Minute), PartySize: 6}}
	if got := CoversStarting(b, t0, t0.Add(15*time.Minute)); got != 6 {
		t.Fatalf("got %d", got)
	}
}

func TestAssignExactJoinsUnrelatedFreeTables(t *testing.T) {
	r := req(8)
	r.OnlyTableIDs = []string{"T2", "T3"} // two ordinary 2-4 tops, never linked as a Combination
	a, ok := AssignExact(tables(), nil, r)
	if !ok {
		t.Fatal("expected T2+T3 to combine for a party of 8")
	}
	if len(a.TableIDs) != 2 || a.TableIDs[0] != "T2" || a.TableIDs[1] != "T3" || a.Capacity != 8 {
		t.Fatalf("unexpected assignment %+v", a)
	}
}

func TestAssignExactRejectsCrossArea(t *testing.T) {
	r := req(6)
	r.OnlyTableIDs = []string{"T2", "P1"} // "in" + "out"
	if _, ok := AssignExact(tables(), nil, r); ok {
		t.Fatal("tables from different areas must not be joined")
	}
}

func TestAssignExactRejectsNonReservable(t *testing.T) {
	r := req(5)
	r.OnlyTableIDs = []string{"T2", "X1"}
	if _, ok := AssignExact(tables(), nil, r); ok {
		t.Fatal("a non-reservable table must not be joined")
	}
}

func TestAssignExactRejectsOversizedParty(t *testing.T) {
	r := req(9) // T2(4) + T3(4) = 8 max, 9 guests don't fit
	r.OnlyTableIDs = []string{"T2", "T3"}
	if _, ok := AssignExact(tables(), nil, r); ok {
		t.Fatal("party larger than combined capacity must be rejected")
	}
}

func TestAssignExactRejectsTooFewGuestsForTableCount(t *testing.T) {
	r := req(1) // 1 guest holding 2 tables makes no sense
	r.OnlyTableIDs = []string{"T2", "T3"}
	if _, ok := AssignExact(tables(), nil, r); ok {
		t.Fatal("a party smaller than the table count must be rejected")
	}
}

func TestAssignExactRejectsBusyTable(t *testing.T) {
	bookings := []Booking{{TableIDs: []string{"T3"}, Start: t0, End: t0.Add(90 * time.Minute), PartySize: 3}}
	r := req(8)
	r.OnlyTableIDs = []string{"T2", "T3"}
	if _, ok := AssignExact(tables(), bookings, r); ok {
		t.Fatal("a busy table in the selection must be rejected")
	}
}

func TestAssignExactRequiresAtLeastTwoDistinctTables(t *testing.T) {
	r := req(2)
	r.OnlyTableIDs = []string{"T2"}
	if _, ok := AssignExact(tables(), nil, r); ok {
		t.Fatal("a single table id should not be handled by AssignExact")
	}
	r.OnlyTableIDs = []string{"T2", "T2"} // duplicate collapses to one table
	if _, ok := AssignExact(tables(), nil, r); ok {
		t.Fatal("a duplicated table id should not count as two tables")
	}
}

func TestAutoArrange(t *testing.T) {
	sizes := []Size{{2, 2}, {2, 2}, {2, 2}, {3, 2}, {2, 2}}
	pos, rows := AutoArrange(sizes, 12)
	// cols 12: x=1,4,7 fit (7+2=9<=11), next 3-wide at x=10 -> 13>11 so wraps
	if pos[0] != (Pos{1, 1}) || pos[2] != (Pos{7, 1}) || pos[3] != (Pos{1, 4}) || pos[4] != (Pos{5, 4}) {
		t.Fatalf("unexpected layout %v", pos)
	}
	if rows != 7 {
		t.Fatalf("rows %d", rows)
	}
}
