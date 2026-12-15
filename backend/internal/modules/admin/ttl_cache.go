package admin

import (
	"context"
	"sync"
	"time"
)

// ttlCache is a tiny per-process read-through cache for expensive dashboard aggregates.
// Concurrent callers for the same key wait on one load instead of stampeding the database,
// and a failed refresh serves the last good value rather than an error page.
type ttlCache struct {
	mu      sync.Mutex
	entries map[string]*ttlEntry
}

type ttlEntry struct {
	mu  sync.Mutex
	val any
	exp time.Time
}

func newTTLCache() *ttlCache { return &ttlCache{entries: make(map[string]*ttlEntry)} }

// dashboardCache keys are bounded (country id, visitor range), so entries never need eviction.
var dashboardCache = newTTLCache()

const (
	dashboardLoadTimeout   = 25 * time.Second
	overviewCacheTTL       = 20 * time.Second
	securityStatsCacheTTL  = 30 * time.Second
	visitorStatsCacheTTL   = 20 * time.Second
	visitorLiveCountTTL    = 10 * time.Second
	anomalyAlertsCacheTTL  = 10 * time.Second
)

func (c *ttlCache) get(ctx context.Context, key string, ttl time.Duration, load func(context.Context) (any, error)) (any, error) {
	c.mu.Lock()
	e, ok := c.entries[key]
	if !ok {
		e = &ttlEntry{}
		c.entries[key] = e
	}
	c.mu.Unlock()

	e.mu.Lock()
	defer e.mu.Unlock()
	if e.val != nil && time.Now().Before(e.exp) {
		return e.val, nil
	}

	// Detach from the caller's cancellation: one client hanging up must not fail the shared load.
	loadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), dashboardLoadTimeout)
	defer cancel()
	v, err := load(loadCtx)
	if err != nil {
		if e.val != nil {
			return e.val, nil
		}
		return nil, err
	}
	e.val, e.exp = v, time.Now().Add(ttl)
	return v, nil
}
