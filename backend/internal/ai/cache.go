package ai

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// AICache handles Redis-backed caching for AI responses to save API tokens and reduce latency.
type AICache struct {
	rdb        *redis.Client
	defaultTTL time.Duration
	prefix     string
}

// NewAICache creates a new AICache instance. If rdb is nil, cache operations are gracefully no-ops.
func NewAICache(rdb *redis.Client, defaultTTL time.Duration) *AICache {
	if defaultTTL <= 0 {
		defaultTTL = 2 * time.Hour
	}
	return &AICache{
		rdb:        rdb,
		defaultTTL: defaultTTL,
		prefix:     "kazi:ai:cache:",
	}
}

// CacheKey generates a deterministic SHA-256 hash key for a prompt or message.
func (c *AICache) CacheKey(feature, prompt string) string {
	hasher := sha256.New()
	hasher.Write([]byte(prompt))
	hash := hex.EncodeToString(hasher.Sum(nil))
	return fmt.Sprintf("%s%s:%s", c.prefix, feature, hash[:16])
}

// Get retrieves a cached ChatResponse if present.
func (c *AICache) Get(ctx context.Context, feature, prompt string) (*ChatResponse, bool) {
	if c.rdb == nil {
		return nil, false
	}

	key := c.CacheKey(feature, prompt)
	val, err := c.rdb.Get(ctx, key).Result()
	if err != nil {
		return nil, false
	}

	var resp ChatResponse
	if err := json.Unmarshal([]byte(val), &resp); err != nil {
		return nil, false
	}

	resp.Cached = true
	return &resp, true
}

// Set stores a ChatResponse in Redis with the given or default TTL.
func (c *AICache) Set(ctx context.Context, feature, prompt string, resp *ChatResponse, ttl time.Duration) error {
	if c.rdb == nil || resp == nil {
		return nil
	}

	if ttl <= 0 {
		ttl = c.defaultTTL
	}

	key := c.CacheKey(feature, prompt)
	data, err := json.Marshal(resp)
	if err != nil {
		return err
	}

	return c.rdb.Set(ctx, key, data, ttl).Err()
}
