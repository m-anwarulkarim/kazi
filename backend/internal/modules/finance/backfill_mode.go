package finance

import (
	"context"
	"time"
)

type backfillKey struct{}

// WithBackfill marks ctx as settling HISTORICAL work: journal entries are dated at, tagged
// metadata.backfill=true, and legacy cash counters (already tracked before the engine) are not bumped again.
func WithBackfill(ctx context.Context, at time.Time) context.Context {
	return context.WithValue(ctx, backfillKey{}, at)
}

func backfillAt(ctx context.Context) (time.Time, bool) {
	t, ok := ctx.Value(backfillKey{}).(time.Time)
	return t, ok
}

func isBackfill(ctx context.Context) bool {
	_, ok := backfillAt(ctx)
	return ok
}

// eventTime is when the settled work happened: the original time in backfill mode, otherwise now.
func eventTime(ctx context.Context) time.Time {
	if t, ok := backfillAt(ctx); ok && !t.IsZero() {
		return t
	}
	return time.Now()
}
