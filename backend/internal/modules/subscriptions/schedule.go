// Package subscriptions runs subscription boxes and replenishment rules autonomously from the worker.
package subscriptions

import (
	"encoding/json"
	"strings"
	"time"
)

// MaxAttempts is how many consecutive failures pause a box.
const MaxAttempts = 3

// NextDelivery returns the next delivery time after from for a frequency.
func NextDelivery(from time.Time, freq string) time.Time {
	from = from.UTC()
	switch strings.ToLower(strings.TrimSpace(freq)) {
	case "weekly":
		return from.AddDate(0, 0, 7)
	case "biweekly":
		return from.AddDate(0, 0, 14)
	case "monthly":
		return from.AddDate(0, 1, 0)
	default:
		return from.AddDate(0, 0, 1)
	}
}

// Backoff is the retry delay after the n-th consecutive failure (1-based): 30m, 2h, 6h.
func Backoff(attempt int) time.Duration {
	switch {
	case attempt <= 1:
		return 30 * time.Minute
	case attempt == 2:
		return 2 * time.Hour
	default:
		return 6 * time.Hour
	}
}

// IsSkipped reports whether t falls on a date the customer skipped (YYYY-MM-DD, in loc).
func IsSkipped(skippedJSON []byte, t time.Time, loc *time.Location) bool {
	if len(skippedJSON) == 0 {
		return false
	}
	var dates []string
	if err := json.Unmarshal(skippedJSON, &dates); err != nil {
		return false
	}
	if loc == nil {
		loc = time.UTC
	}
	day := t.In(loc).Format("2006-01-02")
	for _, d := range dates {
		if strings.TrimSpace(d) == day {
			return true
		}
	}
	return false
}

// Conflicts returns allergens present in both lists (normalised).
func Conflicts(productTags, userTags []string) []string {
	have := map[string]struct{}{}
	for _, t := range userTags {
		if n := strings.ToLower(strings.TrimSpace(t)); n != "" {
			have[n] = struct{}{}
		}
	}
	seen := map[string]struct{}{}
	var out []string
	for _, t := range productTags {
		n := strings.ToLower(strings.TrimSpace(t))
		if _, ok := have[n]; ok {
			if _, dup := seen[n]; !dup {
				seen[n] = struct{}{}
				out = append(out, n)
			}
		}
	}
	return out
}
