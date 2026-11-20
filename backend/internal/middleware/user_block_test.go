package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const testSecret = "test-secret"

func signToken(t *testing.T, uid uuid.UUID) string {
	t.Helper()
	claims := JWTClaims{
		UserID: uid.String(),
		Role:   "customer",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func call(rdb *redis.Client, token string) int {
	h := RequireAuth(testSecret, rdb)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func TestRequireAuthBlocksSuspendedUserImmediately(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	uid := uuid.New()
	tok := signToken(t, uid)

	if got := call(rdb, tok); got != http.StatusOK {
		t.Fatalf("active user: want 200, got %d", got)
	}
	if err := BlockUser(context.Background(), rdb, uid); err != nil {
		t.Fatal(err)
	}
	if got := call(rdb, tok); got != http.StatusForbidden {
		t.Fatalf("blocked user: want 403, got %d", got)
	}
	if err := UnblockUser(context.Background(), rdb, uid); err != nil {
		t.Fatal(err)
	}
	if got := call(rdb, tok); got != http.StatusOK {
		t.Fatalf("reinstated user: want 200, got %d", got)
	}
}

func TestRequireAuthRevokedTokenStill401(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	tok := signToken(t, uuid.New())
	mr.Set("jwt:blacklist:"+tok, "1")
	if got := call(rdb, tok); got != http.StatusUnauthorized {
		t.Fatalf("revoked token: want 401, got %d", got)
	}
}

func TestRequireAuthFailsOpenWhenRedisDown(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	tok := signToken(t, uuid.New())
	mr.Close()
	if got := call(rdb, tok); got != http.StatusOK {
		t.Fatalf("redis down: want 200 (fail open), got %d", got)
	}
}
