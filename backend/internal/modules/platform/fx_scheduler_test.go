package platform

import (
	"math"
	"testing"
	"time"
)

func TestComputeNextNASDAQSync_DSTAndWeekends(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatalf("failed to load America/New_York: %v", err)
	}

	// 1. Winter (EST = UTC-5): Tuesday Jan 14, 2025 at 09:00 ET -> same day 09:35 EST (14:35 UTC)
	winterBefore := time.Date(2025, 1, 14, 14, 0, 0, 0, time.UTC)
	nextWinter := ComputeNextNASDAQSync(winterBefore, "09:35", "")
	if nextWinter.In(ny).Hour() != 9 || nextWinter.In(ny).Minute() != 35 || nextWinter.UTC().Hour() != 14 {
		t.Errorf("winter EST mismatch: got NY=%v UTC=%v", nextWinter.In(ny), nextWinter.UTC())
	}

	// 2. Summer (EDT = UTC-4): Tuesday Jul 15, 2025 at 09:00 ET -> same day 09:35 EDT (13:35 UTC)
	summerBefore := time.Date(2025, 7, 15, 13, 0, 0, 0, time.UTC)
	nextSummer := ComputeNextNASDAQSync(summerBefore, "09:35", "")
	if nextSummer.In(ny).Hour() != 9 || nextSummer.In(ny).Minute() != 35 || nextSummer.UTC().Hour() != 13 {
		t.Errorf("summer EDT mismatch: got NY=%v UTC=%v", nextSummer.In(ny), nextSummer.UTC())
	}

	// 3. Weekend roll-forward: Friday after 09:35 ET (10:00 ET) -> rolls to Monday 09:35 ET
	fridayAfter := time.Date(2025, 1, 17, 15, 0, 0, 0, time.UTC) // Fri 10:00 EST
	nextMon := ComputeNextNASDAQSync(fridayAfter, "09:35", "2025-01-17")
	if nextMon.In(ny).Weekday() != time.Monday || nextMon.In(ny).Day() != 20 {
		t.Errorf("expected roll-forward to Monday Jan 20, got %v", nextMon.In(ny))
	}

	// 4. Saturday never triggers NASDAQ open sync
	saturday := time.Date(2025, 1, 18, 15, 0, 0, 0, time.UTC)
	if due, _ := ShouldTriggerNASDAQSync(saturday, "09:35", ""); due {
		t.Errorf("expected Saturday not to trigger NASDAQ sync")
	}

	// 5. Weekday at 09:36 ET triggers once, then idempotent when lastNasdaqDate == today
	tueAfter := time.Date(2025, 1, 14, 14, 36, 0, 0, time.UTC)
	due, nyDate := ShouldTriggerNASDAQSync(tueAfter, "09:35", "")
	if !due || nyDate != "2025-01-14" {
		t.Errorf("expected weekday trigger at 09:36 ET, got due=%v date=%s", due, nyDate)
	}
	if dueAgain, _ := ShouldTriggerNASDAQSync(tueAfter, "09:35", "2025-01-14"); dueAgain {
		t.Errorf("expected idempotent skip once today's NASDAQ date is recorded")
	}
}

func TestApplyVolatilityBuffer(t *testing.T) {
	// Same currency (GBP -> GBP): NEVER apply volatility buffer
	if got := ApplyVolatilityBuffer(1.0, 0.5, true); got != 1.0 {
		t.Errorf("same-currency must not apply buffer: got %.6f", got)
	}
	// Cross currency (USD -> BDT): applies +0.5%
	got := ApplyVolatilityBuffer(120.0, 0.5, false)
	if math.Abs(got-120.6) > 1e-6 {
		t.Errorf("expected 120.6, got %.6f", got)
	}
}

func TestEvaluateFXRateDrop(t *testing.T) {
	now := time.Date(2026, 12, 15, 15, 0, 0, 0, time.UTC)

	// 1. Unfavorable drop under protect_drop (125.00 -> 122.50 = 2% drop):
	//    keeps recorded_rate=125.00, activates drop alert + 24h protection window
	ev := EvaluateFXRateDrop("protect_drop", 125.0, 122.5, now, 24, nil)
	if ev.NewRecordedRate != 125.0 || !ev.DropAlertActive || ev.DropPct != 2.0 || ev.ProtectedUntil == nil {
		t.Fatalf("expected active drop protection, got %+v", ev)
	}

	// 2. Rate improves in merchant's favor (125.00 -> 126.50): auto-adopts 126.50 & clears alert
	evUp := EvaluateFXRateDrop("protect_drop", 125.0, 126.5, now, 24, ev.ProtectedUntil)
	if evUp.NewRecordedRate != 126.5 || evUp.DropAlertActive || evUp.DropPct != 0 || evUp.ProtectedUntil != nil {
		t.Fatalf("expected auto-adopt on favorable move, got %+v", evUp)
	}

	// 3. auto_sync policy adopts drops immediately without alert
	evAuto := EvaluateFXRateDrop("auto_sync", 125.0, 122.5, now, 24, nil)
	if evAuto.NewRecordedRate != 122.5 || evAuto.DropAlertActive {
		t.Fatalf("expected immediate adoption under auto_sync, got %+v", evAuto)
	}
}
