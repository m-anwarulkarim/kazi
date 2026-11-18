package ai

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestAIRateLimiter_NilSafety(t *testing.T) {
	limiter := NewAIRateLimiter(nil, 20)
	userID := uuid.New()
	ctx := context.Background()

	allowed, remaining, err := limiter.Allow(ctx, userID, false)
	if err != nil {
		t.Fatalf("expected nil error on nil redis: %v", err)
	}
	if !allowed {
		t.Fatal("expected allow to succeed on nil redis fail-open")
	}
	if remaining != 20 {
		t.Fatalf("expected remaining to be 20, got %d", remaining)
	}

	used, err := limiter.GetUsage(ctx, userID)
	if err != nil {
		t.Fatalf("expected nil error on get usage: %v", err)
	}
	if used != 0 {
		t.Fatalf("expected used to be 0 on nil redis, got %d", used)
	}
}
