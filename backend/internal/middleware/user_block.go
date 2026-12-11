package middleware

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// blockedUserTTL outlives any access token so a block holds until the token expires.
const blockedUserTTL = 7 * 24 * time.Hour

func blockedUserKey(userID string) string  { return "user:blocked:" + userID }
func revokedBeforeKey(userID string) string { return "user:revoked_before:" + userID }

// RevokeUserTokensBefore invalidates all access/refresh tokens for userID issued before now.
func RevokeUserTokensBefore(ctx context.Context, rdb *redis.Client, userID uuid.UUID) error {
	if rdb == nil || userID == uuid.Nil {
		return nil
	}
	return rdb.Set(ctx, revokedBeforeKey(userID.String()), time.Now().UTC().Unix(), blockedUserTTL).Err()
}

// BlockUser flags a suspended/banned/deleted user so RequireAuth rejects their tokens immediately.
func BlockUser(ctx context.Context, rdb *redis.Client, userID uuid.UUID) error {
	if rdb == nil {
		return nil
	}
	return rdb.Set(ctx, blockedUserKey(userID.String()), "1", blockedUserTTL).Err()
}

// UnblockUser clears the flag when an account is reinstated.
func UnblockUser(ctx context.Context, rdb *redis.Client, userID uuid.UUID) error {
	if rdb == nil {
		return nil
	}
	return rdb.Del(ctx, blockedUserKey(userID.String())).Err()
}

// tokenState checks token revocation, per-user revoked_before cutoff, and user block in one Redis round trip.
// Redis errors fail open so a cache outage never locks everyone out.
func tokenState(ctx context.Context, rdb *redis.Client, token, userID string, issuedAt ...int64) (revoked, blocked bool) {
	if rdb == nil {
		return false, false
	}
	pipe := rdb.Pipeline()
	rev := pipe.Exists(ctx, "jwt:blacklist:"+token)
	var blk *redis.IntCmd
	var revBefore *redis.StringCmd
	if userID != "" {
		blk = pipe.Exists(ctx, blockedUserKey(userID))
		if len(issuedAt) > 0 && issuedAt[0] > 0 {
			revBefore = pipe.Get(ctx, revokedBeforeKey(userID))
		}
	}
	_, _ = pipe.Exec(ctx)
	if n, err := rev.Result(); err == nil && n > 0 {
		revoked = true
	}
	if revBefore != nil {
		if ts, err := revBefore.Int64(); err == nil && ts > 0 && issuedAt[0] < ts {
			revoked = true
		}
	}
	if blk != nil {
		if n, err := blk.Result(); err == nil && n > 0 {
			blocked = true
		}
	}
	return revoked, blocked
}
