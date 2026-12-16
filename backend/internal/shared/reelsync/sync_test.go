package reelsync

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestSyncProductReelNoOpWhenShouldSyncFalse(t *testing.T) {
	rid := uuid.New()
	res, err := SyncProductReel(context.Background(), nil, Params{
		ProductID:  uuid.New(),
		MerchantID: uuid.New(),
		VideoURL:   " https://cdn.example.com/reel.mp4 ",
		ReelID:     &rid,
		ShouldSync: false,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.VideoURL != "https://cdn.example.com/reel.mp4" {
		t.Fatalf("expected trimmed VideoURL, got %q", res.VideoURL)
	}
	if res.ReelID == nil || *res.ReelID != rid {
		t.Fatalf("expected ReelID %s preserved, got %v", rid, res.ReelID)
	}
}
