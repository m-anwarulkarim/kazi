package admin

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WatchlistPendingDocStore struct {
	ID                    uuid.UUID  `json:"id"`
	UserID                uuid.UUID  `json:"user_id"`
	BusinessName          string     `json:"business_name"`
	BusinessType          string     `json:"business_type"`
	Phone                 string     `json:"phone"`
	CountryCode           string     `json:"country_code"`
	Status                string     `json:"status"`
	FollowupClaimedBy     *uuid.UUID `json:"followup_claimed_by,omitempty"`
	FollowupClaimedByName string     `json:"followup_claimed_by_name,omitempty"`
	FollowupClaimedAt     *time.Time `json:"followup_claimed_at,omitempty"`
	FollowupLastContacted *time.Time `json:"followup_last_contacted_at,omitempty"`
	FollowupNotes         string     `json:"followup_notes"`
	CreatedAt             time.Time  `json:"created_at"`
}

type WatchlistDefaulterItem struct {
	ID        string     `json:"id"`
	Source    string     `json:"source"`
	Title     string     `json:"title"`
	Subtitle  string     `json:"subtitle"`
	Amount    float64    `json:"amount"`
	Currency  string     `json:"currency"`
	Status    string     `json:"status"`
	Phone     string     `json:"phone,omitempty"`
	EntityID  string     `json:"entity_id,omitempty"`
	LinkURL   string     `json:"link_url"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
}

type WatchlistComplaintItem struct {
	ID        string     `json:"id"`
	Source    string     `json:"source"`
	Title     string     `json:"title"`
	Subtitle  string     `json:"subtitle"`
	Priority  string     `json:"priority"`
	Status    string     `json:"status"`
	Phone     string     `json:"phone,omitempty"`
	LinkURL   string     `json:"link_url"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
}

type StaffCreditLeaderboardRow struct {
	StaffUserID      uuid.UUID  `json:"staff_user_id"`
	StaffName        string     `json:"staff_name"`
	TotalPoints      int        `json:"total_points"`
	TotalActions     int        `json:"total_actions"`
	PendingDocsCount int        `json:"pending_docs_count"`
	DefaulterCount   int        `json:"defaulter_count"`
	ComplaintCount   int        `json:"complaint_count"`
	LastAwardedAt    *time.Time `json:"last_awarded_at,omitempty"`
}

type StaffCreditLedgerRow struct {
	ID          uuid.UUID  `json:"id"`
	StaffUserID uuid.UUID  `json:"staff_user_id"`
	StaffName   string     `json:"staff_name"`
	Category    string     `json:"category"`
	Points      int        `json:"points"`
	EntityType  string     `json:"entity_type"`
	EntityID    *uuid.UUID `json:"entity_id,omitempty"`
	Summary     string     `json:"summary"`
	CreatedAt   time.Time  `json:"created_at"`
}

func NormalizeCreditCategory(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "pending_docs_resolved", "defaulter_recovered", "complaint_resolved", "manual_bonus":
		return strings.ToLower(strings.TrimSpace(raw)), true
	default:
		return "", false
	}
}

func DefaultCreditPoints(category string) int {
	switch category {
	case "defaulter_recovered":
		return 15
	case "pending_docs_resolved", "complaint_resolved":
		return 10
	default:
		return 5
	}
}

func BuildCreditDedupKey(category, entityType string, entityID *uuid.UUID) *string {
	if entityID == nil || *entityID == uuid.Nil {
		return nil
	}
	k := fmt.Sprintf("%s:%s:%s", category, strings.TrimSpace(entityType), entityID.String())
	return &k
}

func FormatFollowupNoteAppend(existing, staffName, note string, now time.Time) string {
	clean := strings.TrimSpace(note)
	if clean == "" {
		clean = "Contacted merchant regarding pending KYC documents"
	}
	if len(clean) > 400 {
		clean = clean[:400]
	}
	who := strings.TrimSpace(staffName)
	if who == "" {
		who = "Admin"
	}
	entry := fmt.Sprintf("[%s | %s] %s", now.UTC().Format("2006-01-02 15:04 UTC"), who, clean)
	if strings.TrimSpace(existing) == "" {
		return entry
	}
	combined := entry + "\n" + strings.TrimSpace(existing)
	if len(combined) > 3000 {
		combined = combined[:3000]
	}
	return combined
}

func loadCreditPointWeight(ctx context.Context, db *gorm.DB, category string) int {
	pts := DefaultCreditPoints(category)
	if db == nil {
		return pts
	}
	key := ""
	switch category {
	case "pending_docs_resolved":
		key = "watchlist.credit_pending_docs"
	case "defaulter_recovered":
		key = "watchlist.credit_defaulter"
	case "complaint_resolved":
		key = "watchlist.credit_complaint"
	default:
		return pts
	}
	var val string
	if err := db.WithContext(ctx).Raw(`SELECT value FROM system_settings WHERE key = ? LIMIT 1`, key).Scan(&val).Error; err == nil {
		if parsed, err := strconv.Atoi(strings.TrimSpace(val)); err == nil && parsed > 0 && parsed <= 500 {
			return parsed
		}
	}
	return pts
}

func resolveStaffDisplayName(ctx context.Context, db *gorm.DB, userID uuid.UUID) string {
	if db == nil || userID == uuid.Nil {
		return "Admin"
	}
	var name string
	_ = db.WithContext(ctx).Raw(`SELECT COALESCE(NULLIF(full_name,''), NULLIF(email,''), 'Admin') FROM users WHERE id = ? LIMIT 1`, userID).Scan(&name).Error
	if strings.TrimSpace(name) == "" {
		return "Admin"
	}
	return strings.TrimSpace(name)
}

func awardStaffCreditIdempotent(ctx context.Context, db *gorm.DB, staffID uuid.UUID, category string, points int, entityType string, entityID *uuid.UUID, summary string, awardedBy uuid.UUID) bool {
	if db == nil || staffID == uuid.Nil {
		return false
	}
	if points <= 0 {
		points = loadCreditPointWeight(ctx, db, category)
	}
	staffName := resolveStaffDisplayName(ctx, db, staffID)
	dedupKey := BuildCreditDedupKey(category, entityType, entityID)
	res := db.WithContext(ctx).Exec(`
		INSERT INTO admin_staff_credits (
			id, staff_user_id, staff_name, category, points, entity_type, entity_id, dedup_key, summary, awarded_by
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (dedup_key) DO NOTHING
	`, uuid.New(), staffID, staffName, category, points, entityType, entityID, dedupKey, strings.TrimSpace(summary), awardedBy)
	return res.Error == nil && res.RowsAffected > 0
}
