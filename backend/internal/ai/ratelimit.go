package ai

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// AIRateLimiter manages per-user daily AI quota enforcement.
type AIRateLimiter struct {
	rdb              *redis.Client
	defaultLimit     int
	premiumLimit     int
	prefix           string
}

// NewAIRateLimiter initializes a rate limiter for AI queries.
func NewAIRateLimiter(rdb *redis.Client, defaultLimit int) *AIRateLimiter {
	if defaultLimit <= 0 {
		defaultLimit = 20
	}
	return &AIRateLimiter{
		rdb:          rdb,
		defaultLimit: defaultLimit,
		premiumLimit: defaultLimit * 5,
		prefix:       "kazi:ai:ratelimit:",
	}
}

// Allow checks if the given user is within their daily AI limit and increments the counter.
func (l *AIRateLimiter) Allow(ctx context.Context, userID uuid.UUID, isPremium bool) (allowed bool, remaining int, err error) {
	if l.rdb == nil {
		// If Redis is not available, fail open to avoid blocking user workflows
		return true, l.defaultLimit, nil
	}

	limit := l.defaultLimit
	if isPremium {
		limit = l.premiumLimit
	}

	dateKey := time.Now().UTC().Format("2006-01-02")
	key := fmt.Sprintf("%s%s:%s", l.prefix, userID.String(), dateKey)

	pipe := l.rdb.Pipeline()
	incr := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, 25*time.Hour) // Keep for just over 24 hours
	_, err = pipe.Exec(ctx)
	if err != nil {
		return true, limit, err
	}

	count := int(incr.Val())
	if count > limit {
		return false, 0, nil
	}

	return true, limit - count, nil
}

// GetUsage returns the current day's AI usage count for the user.
func (l *AIRateLimiter) GetUsage(ctx context.Context, userID uuid.UUID) (used int, err error) {
	if l.rdb == nil {
		return 0, nil
	}
	dateKey := time.Now().UTC().Format("2006-01-02")
	key := fmt.Sprintf("%s%s:%s", l.prefix, userID.String(), dateKey)
	val, err := l.rdb.Get(ctx, key).Int()
	if err != nil {
		if err == redis.Nil {
			return 0, nil
		}
		return 0, err
	}
	return val, nil
}
