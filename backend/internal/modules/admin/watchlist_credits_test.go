package admin

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestNormalizeCreditCategory(t *testing.T) {
	valid := []string{"pending_docs_resolved", "defaulter_recovered", "complaint_resolved", "manual_bonus", " PENDING_DOCS_RESOLVED "}
	for _, in := range valid {
		if _, ok := NormalizeCreditCategory(in); !ok {
			t.Fatalf("expected valid category for %q", in)
		}
	}
	invalid := []string{"", "unknown", "admin_override", "drop table"}
	for _, in := range invalid {
		if _, ok := NormalizeCreditCategory(in); ok {
			t.Fatalf("expected invalid category for %q", in)
		}
	}
}

func TestDefaultCreditPoints(t *testing.T) {
	if got := DefaultCreditPoints("pending_docs_resolved"); got != 10 {
		t.Fatalf("pending_docs_resolved = %d, want 10", got)
	}
	if got := DefaultCreditPoints("defaulter_recovered"); got != 15 {
		t.Fatalf("defaulter_recovered = %d, want 15", got)
	}
	if got := DefaultCreditPoints("complaint_resolved"); got != 10 {
		t.Fatalf("complaint_resolved = %d, want 10", got)
	}
	if got := DefaultCreditPoints("manual_bonus"); got != 5 {
		t.Fatalf("manual_bonus = %d, want 5", got)
	}
}

func TestFormatFollowupNoteAppend(t *testing.T) {
	now := time.Date(2026, 12, 16, 14, 30, 0, 0, time.UTC)
	first := FormatFollowupNoteAppend("", "Sarah Admin", "Called owner, will upload trade license tomorrow", now)
	if !strings.Contains(first, "2026-12-16 14:30 UTC") || !strings.Contains(first, "Sarah Admin") {
		t.Fatalf("unexpected note format: %q", first)
	}
	second := FormatFollowupNoteAppend(first, "Alex", "", now.Add(time.Hour))
	if !strings.Contains(second, "Contacted merchant regarding pending KYC documents") || !strings.Contains(second, "Sarah Admin") {
		t.Fatalf("expected appended note preserving prior history: %q", second)
	}
}

func TestBuildCreditDedupKey(t *testing.T) {
	if got := BuildCreditDedupKey("pending_docs_resolved", "merchant", nil); got != nil {
		t.Fatalf("expected nil dedup key when entityID is nil, got %v", *got)
	}
	id := uuid.New()
	got := BuildCreditDedupKey("pending_docs_resolved", "merchant", &id)
	if got == nil || !strings.Contains(*got, id.String()) {
		t.Fatalf("expected dedup key containing entity UUID, got %v", got)
	}
}
