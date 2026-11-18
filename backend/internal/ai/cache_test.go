package ai

import (
	"context"
	"testing"
	"time"
)

func TestAICache_KeyGenerationAndNilSafety(t *testing.T) {
	cache := NewAICache(nil, 1*time.Hour)

	key1 := cache.CacheKey("chat", "কাচ্চি বিরিয়ানি কোথায় পাবো?")
	key2 := cache.CacheKey("chat", "কাচ্চি বিরিয়ানি কোথায় পাবো?")
	key3 := cache.CacheKey("chat", "অন্য কোনো খাবার?")

	if key1 != key2 {
		t.Fatalf("expected identical keys for identical prompts, got %s != %s", key1, key2)
	}

	if key1 == key3 {
		t.Fatalf("expected different keys for different prompts, got %s == %s", key1, key3)
	}

	ctx := context.Background()
	// Nil client safety
	_, hit := cache.Get(ctx, "chat", "test prompt")
	if hit {
		t.Fatal("expected cache miss on nil client")
	}

	err := cache.Set(ctx, "chat", "test prompt", &ChatResponse{Content: "test"}, 1*time.Hour)
	if err != nil {
		t.Fatalf("expected nil error on nil client set, got %v", err)
	}
}
