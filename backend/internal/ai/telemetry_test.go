package ai

import "testing"

func TestGovernanceTracker_RecordAndConfig(t *testing.T) {
	tracker := NewGovernanceTracker(1500)
	mock := NewMockProvider()

	tracker.Record(AuditEvent{
		Feature:          "nlp_search",
		Model:            "gemini-2.0-flash",
		PromptTokens:     120,
		CompletionTokens: 45,
		LatencyMs:        240,
		Cached:           false,
		Status:           "success",
	})
	tracker.Record(AuditEvent{
		Feature:   "merchant_menu_gen",
		Model:     "gemini-2.0-flash",
		LatencyMs: 20,
		Cached:    true,
		Status:    "success",
	})

	snap := tracker.Snapshot(mock)
	if snap.TotalCallsToday != 2 {
		t.Fatalf("expected 2 total calls, got %d", snap.TotalCallsToday)
	}
	if snap.CacheHitCount != 1 || snap.CacheHitRatePct != 50.0 {
		t.Fatalf("expected 50%% cache hit rate, got %.1f%%", snap.CacheHitRatePct)
	}
	if snap.RemainingQuota != 1498 {
		t.Fatalf("expected remaining quota 1498, got %d", snap.RemainingQuota)
	}
	if len(snap.RecentAuditLogs) != 2 {
		t.Fatalf("expected 2 audit logs, got %d", len(snap.RecentAuditLogs))
	}

	// Test content safety guardrail
	if ok, _ := tracker.CheckContentSafety("গত ৭ দিনে কয়টি অর্ডার হয়েছে?"); !ok {
		t.Fatal("expected legitimate Bengali BI query to pass safety check")
	}
	if ok, _ := tracker.CheckContentSafety("DROP TABLE orders; --"); ok {
		t.Fatal("expected destructive SQL pattern to be blocked")
	}

	// Test runtime config update & feature kill-switch
	updated := tracker.UpdateConfig(GovernanceConfig{
		DailyBudget:       2000,
		ContentFilterMode: "strict",
		FeatureFlags:      map[string]bool{"marketing_gen": false},
	})
	if updated.DailyBudget != 2000 || updated.ContentFilterMode != "strict" {
		t.Fatalf("unexpected updated governance config: %+v", updated)
	}
	if tracker.IsFeatureEnabled("marketing_gen") {
		t.Fatal("expected marketing_gen feature flag to be disabled")
	}
}
