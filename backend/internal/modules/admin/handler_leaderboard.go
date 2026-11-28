package admin

import (
	"net/http"
	"time"

	"github.com/kazi/delivery-platform/internal/shared/response"
)

// GetLeaderboard returns admin/moderator ranking by order confirmations.
// GET /admin/leaderboard?period=today|week|month|lifetime
func (h *AdminHandler) GetLeaderboard(w http.ResponseWriter, r *http.Request) {
	period := r.URL.Query().Get("period")
	if period == "" {
		period = "today"
	}

	var since *time.Time
	now := time.Now()

	switch period {
	case "today":
		bod := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		since = &bod
	case "week":
		weekAgo := now.AddDate(0, 0, -7)
		since = &weekAgo
	case "month":
		monthAgo := now.AddDate(0, -1, 0)
		since = &monthAgo
	case "lifetime":
		since = nil
	default:
		period = "today"
		bod := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		since = &bod
	}

	query := `
		SELECT
			u.id::text          AS user_id,
			u.full_name,
			u.avatar_url,
			u.role,
			COALESCE(SUM(CASE WHEN h.status = 'confirmed'  THEN 1 ELSE 0 END), 0) AS confirmed,
			COALESCE(SUM(CASE WHEN h.status = 'delivered'   THEN 1 ELSE 0 END), 0) AS delivered,
			COALESCE(SUM(CASE WHEN h.status = 'cancelled'   THEN 1 ELSE 0 END), 0) AS cancelled
		FROM order_status_history h
		JOIN users u ON u.id = h.changed_by
		WHERE h.changed_by IS NOT NULL
			AND u.role IN ('admin', 'moderator', 'super_admin')
			AND h.status IN ('confirmed', 'delivered', 'cancelled')
	`
	args := []interface{}{}
	if since != nil {
		query += " AND h.created_at >= ?"
		args = append(args, *since)
	}

	query += `
		GROUP BY u.id, u.full_name, u.avatar_url, u.role
		ORDER BY confirmed DESC, delivered DESC
		LIMIT 50
	`

	var entries []LeaderboardEntry
	if err := h.service.GetDB().Raw(query, args...).Scan(&entries).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch leaderboard", err.Error())
		return
	}

	// Calculate return rate for each entry
	for i := range entries {
		total := entries[i].Confirmed + entries[i].Delivered + entries[i].Cancelled
		if total > 0 {
			entries[i].ReturnRate = float64(entries[i].Cancelled) / float64(total) * 100
		}
	}

	if entries == nil {
		entries = []LeaderboardEntry{}
	}

	response.Success(w, http.StatusOK, "Leaderboard", LeaderboardResponse{
		Entries: entries,
		Period:  period,
	})
}
