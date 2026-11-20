package auth

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// profileCacheTTL bounds how long out-of-band changes (e.g. an admin suspending a user) can stay invisible on /auth/me.
const profileCacheTTL = 30 * time.Second

type profileCache interface {
	Get(ctx context.Context, userID uuid.UUID) (*UserPublicResponse, bool)
	Set(ctx context.Context, userID uuid.UUID, p *UserPublicResponse)
	Del(ctx context.Context, userID uuid.UUID)
}

type redisProfileCache struct{ rdb *redis.Client }

func profileCacheKey(id uuid.UUID) string { return "auth:profile:" + id.String() }

func (c redisProfileCache) Get(ctx context.Context, id uuid.UUID) (*UserPublicResponse, bool) {
	cctx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()
	raw, err := c.rdb.Get(cctx, profileCacheKey(id)).Bytes()
	if err != nil || len(raw) == 0 {
		return nil, false
	}
	var p UserPublicResponse
	if json.Unmarshal(raw, &p) != nil {
		return nil, false
	}
	return &p, true
}

func (c redisProfileCache) Set(ctx context.Context, id uuid.UUID, p *UserPublicResponse) {
	raw, err := json.Marshal(p)
	if err != nil {
		return
	}
	cctx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()
	_ = c.rdb.Set(cctx, profileCacheKey(id), raw, profileCacheTTL).Err()
}

func (c redisProfileCache) Del(ctx context.Context, id uuid.UUID) {
	cctx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()
	_ = c.rdb.Del(cctx, profileCacheKey(id)).Err()
}
