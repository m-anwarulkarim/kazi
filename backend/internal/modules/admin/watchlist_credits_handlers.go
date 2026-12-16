package admin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

func (h *AdminHandler) GetAdminWatchlist(w http.ResponseWriter, r *http.Request) {
	db := h.db().WithContext(r.Context())
	cc := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("country_code")))

	var pendingDocs []WatchlistPendingDocStore
	pendingSQL := `
		SELECT m.id, m.user_id, m.business_name, COALESCE(m.business_type, '') AS business_type,
		       COALESCE(m.phone, u.phone, '') AS phone,
		       COALESCE(c.code, '') AS country_code,
		       COALESCE(m.status, 'active') AS status,
		       m.followup_claimed_by,
		       COALESCE(cu.full_name, cu.email, '') AS followup_claimed_by_name,
		       m.followup_claimed_at,
		       m.followup_last_contacted_at,
		       COALESCE(m.followup_notes, '') AS followup_notes,
		       m.created_at
		FROM merchants m
		LEFT JOIN users u ON u.id = m.user_id
		LEFT JOIN users cu ON cu.id = m.followup_claimed_by
		LEFT JOIN countries c ON c.id = m.country_id
		WHERE m.pending_docs_followup = true AND m.deleted_at IS NULL`
	var pArgs []interface{}
	if cc != "" && cc != "ALL" {
		pendingSQL += ` AND UPPER(COALESCE(c.code, '')) = ?`
		pArgs = append(pArgs, cc)
	}
	pendingSQL += ` ORDER BY (m.followup_claimed_by IS NULL) DESC, m.created_at DESC LIMIT 80`
	_ = db.Raw(pendingSQL, pArgs...).Scan(&pendingDocs).Error
	if pendingDocs == nil {
		pendingDocs = []WatchlistPendingDocStore{}
	}

	var defaulters []WatchlistDefaulterItem
	_ = db.Raw(`
		SELECT id::text AS id, 'invoice' AS source,
		       COALESCE(NULLIF(invoice_number,''), 'Overdue Invoice') AS title,
		       COALESCE(entity_type, 'account') || ' · ' || COALESCE(type, 'invoice') AS subtitle,
		       COALESCE(total_amount, 0)::float8 AS amount, COALESCE(currency, 'BDT') AS currency,
		       COALESCE(status, 'overdue') AS status, '' AS phone, COALESCE(entity_id::text,'') AS entity_id,
		       '/admin/finance' AS link_url, created_at
		FROM invoices
		WHERE status IN ('overdue','unpaid','past_due') OR (due_at IS NOT NULL AND due_at < now() AND paid_at IS NULL AND status != 'paid')
		UNION ALL
		SELECT ci.id::text, 'corporate_invoice',
		       'Corporate Bill ' || COALESCE(ci.billing_month, ''),
		       'Corporate Account Arrears',
		       COALESCE(ci.total_amount, 0)::float8, 'BDT',
		       COALESCE(ci.status, 'overdue'), '', COALESCE(ci.corporate_id::text,''),
		       '/admin/finance', ci.created_at
		FROM corporate_invoices ci
		WHERE ci.status IN ('overdue','unpaid','past_due') OR (ci.due_date IS NOT NULL AND ci.due_date < CURRENT_DATE AND ci.status != 'paid')
		UNION ALL
		SELECT ms.id::text, 'settlement',
		       COALESCE(m.business_name, 'Merchant Settlement'),
		       'Settlement ' || COALESCE(ms.status, 'overdue'),
		       COALESCE(ms.net_amount, ms.amount, 0)::float8, COALESCE(m.currency, 'BDT'),
		       COALESCE(ms.status, 'overdue'), COALESCE(m.phone, ''), ms.merchant_id::text,
		       '/admin/stores/' || ms.merchant_id::text || '/edit', ms.created_at
		FROM merchant_settlements ms
		LEFT JOIN merchants m ON m.id = ms.merchant_id
		WHERE ms.status IN ('overdue','failed','disputed')
		UNION ALL
		SELECT w.id::text, 'negative_wallet',
		       COALESCE(NULLIF(u.full_name,''), u.phone, 'Negative Wallet'),
		       'Negative Wallet Balance',
		       ABS(COALESCE(w.balance, 0))::float8, COALESCE(w.currency, 'BDT'),
		       'negative_balance', COALESCE(u.phone, ''), w.user_id::text,
		       '/admin/finance', w.updated_at
		FROM wallets w
		LEFT JOIN users u ON u.id = w.user_id
		WHERE w.balance < 0
		ORDER BY created_at DESC NULLS LAST
		LIMIT 60
	`).Scan(&defaulters).Error
	if defaulters == nil {
		defaulters = []WatchlistDefaulterItem{}
	}

	var complaints []WatchlistComplaintItem
	_ = db.Raw(`
		SELECT st.id::text AS id, 'support_ticket' AS source,
		       COALESCE(NULLIF(st.subject,''), st.ticket_number, 'Support Ticket') AS title,
		       COALESCE(st.category, 'general') || ' · #' || COALESCE(st.ticket_number, '') AS subtitle,
		       COALESCE(st.priority, 'medium') AS priority,
		       COALESCE(st.status, 'open') AS status,
		       COALESCE(u.phone, '') AS phone,
		       '/admin/support-tickets' AS link_url,
		       st.created_at
		FROM support_tickets st
		LEFT JOIN users u ON u.id = st.user_id
		WHERE st.status IN ('open','pending','in_progress','escalated')
		UNION ALL
		SELECT ur.id::text, 'user_report',
		       COALESCE(NULLIF(ur.reason,''), 'User Report'),
		       LEFT(COALESCE(ur.description, ''), 90),
		       'high', COALESCE(ur.status, 'open'), COALESCE(u.phone, ''),
		       '/admin/support-tickets', ur.created_at
		FROM user_reports ur
		LEFT JOIN users u ON u.id = ur.reporter_id
		WHERE ur.status IN ('open','pending','under_review')
		UNION ALL
		SELECT aa.id::text, 'anomaly_alert',
		       COALESCE(NULLIF(aa.title,''), aa.alert_type, 'Anomaly Alert'),
		       LEFT(COALESCE(aa.description, ''), 90),
		       COALESCE(aa.severity, 'high'), COALESCE(aa.status, 'open'), '',
		       '/admin/analytics/ai-insights', aa.created_at
		FROM anomaly_alerts aa
		WHERE aa.status IN ('open','active','unresolved','pending') OR aa.is_acknowledged = false
		ORDER BY created_at DESC NULLS LAST
		LIMIT 60
	`).Scan(&complaints).Error
	if complaints == nil {
		complaints = []WatchlistComplaintItem{}
	}

	response.Success(w, http.StatusOK, "", map[string]interface{}{
		"pending_docs": pendingDocs,
		"defaulters":   defaulters,
		"complaints":   complaints,
		"counts": map[string]int{
			"pending_docs": len(pendingDocs),
			"defaulters":   len(defaulters),
			"complaints":   len(complaints),
			"total":        len(pendingDocs) + len(defaulters) + len(complaints),
		},
	})
}

func (h *AdminHandler) ClaimPendingDocsStore(w http.ResponseWriter, r *http.Request) {
	mid, err := uuid.Parse(chi.URLParam(r, "merchantId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid merchant id")
		return
	}
	uid := middleware.GetUserID(r)
	staffName := resolveStaffDisplayName(r.Context(), h.db(), uid)
	_ = h.db().WithContext(r.Context()).Exec(`
		UPDATE merchants
		SET followup_claimed_by = ?, followup_claimed_at = now(), updated_at = now()
		WHERE id = ? AND deleted_at IS NULL
	`, uid, mid).Error
	response.Success(w, http.StatusOK, "Follow-up task claimed", map[string]interface{}{
		"merchant_id":              mid,
		"followup_claimed_by":      uid,
		"followup_claimed_by_name": staffName,
	})
}

func (h *AdminHandler) LogPendingDocsCall(w http.ResponseWriter, r *http.Request) {
	mid, err := uuid.Parse(chi.URLParam(r, "merchantId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid merchant id")
		return
	}
	var req struct {
		Note string `json:"note"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	uid := middleware.GetUserID(r)
	staffName := resolveStaffDisplayName(r.Context(), h.db(), uid)
	var existing string
	_ = h.db().WithContext(r.Context()).Raw(`SELECT COALESCE(followup_notes,'') FROM merchants WHERE id = ? LIMIT 1`, mid).Scan(&existing).Error
	updated := FormatFollowupNoteAppend(existing, staffName, req.Note, time.Now().UTC())
	_ = h.db().WithContext(r.Context()).Exec(`
		UPDATE merchants
		SET followup_claimed_by = COALESCE(followup_claimed_by, ?),
		    followup_claimed_at = COALESCE(followup_claimed_at, now()),
		    followup_last_contacted_at = now(),
		    followup_notes = ?,
		    updated_at = now()
		WHERE id = ? AND deleted_at IS NULL
	`, uid, updated, mid).Error
	response.Success(w, http.StatusOK, "Follow-up logged", map[string]interface{}{
		"merchant_id":    mid,
		"followup_notes": updated,
	})
}

func (h *AdminHandler) ResolvePendingDocsStore(w http.ResponseWriter, r *http.Request) {
	mid, err := uuid.Parse(chi.URLParam(r, "merchantId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid merchant id")
		return
	}
	uid := middleware.GetUserID(r)
	var storeInfo struct {
		BusinessName string     `gorm:"column:business_name"`
		ClaimedBy    *uuid.UUID `gorm:"column:followup_claimed_by"`
	}
	_ = h.db().WithContext(r.Context()).Raw(`SELECT business_name, followup_claimed_by FROM merchants WHERE id = ? LIMIT 1`, mid).Scan(&storeInfo).Error
	_ = h.db().WithContext(r.Context()).Exec(`
		UPDATE merchants
		SET pending_docs_followup = false,
		    followup_resolved_at = now(),
		    followup_resolved_by = ?,
		    updated_at = now()
		WHERE id = ? AND deleted_at IS NULL
	`, uid, mid).Error
	creditUserID := uid
	if storeInfo.ClaimedBy != nil && *storeInfo.ClaimedBy != uuid.Nil {
		creditUserID = *storeInfo.ClaimedBy
	}
	pts := loadCreditPointWeight(r.Context(), h.db(), "pending_docs_resolved")
	awarded := awardStaffCreditIdempotent(r.Context(), h.db(), creditUserID, "pending_docs_resolved", pts,
		"merchant", &mid, fmt.Sprintf("Completed pending KYC follow-up for %s", storeInfo.BusinessName), uid)
	response.Success(w, http.StatusOK, "Pending docs follow-up marked complete", map[string]interface{}{
		"merchant_id":    mid,
		"credit_awarded": awarded,
		"points":         pts,
	})
}

func (h *AdminHandler) GetStaffCreditsLeaderboard(w http.ResponseWriter, r *http.Request) {
	db := h.db().WithContext(r.Context())
	var board []StaffCreditLeaderboardRow
	_ = db.Raw(`
		SELECT c.staff_user_id,
		       COALESCE(NULLIF(MAX(u.full_name),''), MAX(c.staff_name), 'Admin') AS staff_name,
		       COALESCE(SUM(c.points), 0)::int AS total_points,
		       COUNT(*)::int AS total_actions,
		       COUNT(*) FILTER (WHERE c.category = 'pending_docs_resolved')::int AS pending_docs_count,
		       COUNT(*) FILTER (WHERE c.category = 'defaulter_recovered')::int AS defaulter_count,
		       COUNT(*) FILTER (WHERE c.category = 'complaint_resolved')::int AS complaint_count,
		       MAX(c.created_at) AS last_awarded_at
		FROM admin_staff_credits c
		LEFT JOIN users u ON u.id = c.staff_user_id
		GROUP BY c.staff_user_id
		ORDER BY total_points DESC, last_awarded_at DESC
		LIMIT 50
	`).Scan(&board).Error
	if board == nil {
		board = []StaffCreditLeaderboardRow{}
	}
	var recent []StaffCreditLedgerRow
	_ = db.Raw(`
		SELECT id, staff_user_id, staff_name, category, points, entity_type, entity_id, summary, created_at
		FROM admin_staff_credits
		ORDER BY created_at DESC
		LIMIT 40
	`).Scan(&recent).Error
	if recent == nil {
		recent = []StaffCreditLedgerRow{}
	}
	response.Success(w, http.StatusOK, "", map[string]interface{}{
		"leaderboard":   board,
		"recent_ledger": recent,
		"weights": map[string]int{
			"pending_docs_resolved": loadCreditPointWeight(r.Context(), h.db(), "pending_docs_resolved"),
			"defaulter_recovered":   loadCreditPointWeight(r.Context(), h.db(), "defaulter_recovered"),
			"complaint_resolved":    loadCreditPointWeight(r.Context(), h.db(), "complaint_resolved"),
		},
	})
}

func (h *AdminHandler) AwardManualStaffCredit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		StaffUserID string `json:"staff_user_id"`
		Category    string `json:"category"`
		Points      int    `json:"points"`
		EntityType  string `json:"entity_type"`
		EntityID    string `json:"entity_id"`
		Summary     string `json:"summary"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	cat, ok := NormalizeCreditCategory(req.Category)
	if !ok {
		response.Error(w, http.StatusBadRequest, "invalid credit category")
		return
	}
	actorID := middleware.GetUserID(r)
	staffID := actorID
	if parsed, err := uuid.Parse(strings.TrimSpace(req.StaffUserID)); err == nil && parsed != uuid.Nil {
		staffID = parsed
	}
	var entID *uuid.UUID
	if parsed, err := uuid.Parse(strings.TrimSpace(req.EntityID)); err == nil && parsed != uuid.Nil {
		entID = &parsed
	}
	pts := req.Points
	if pts <= 0 {
		pts = loadCreditPointWeight(r.Context(), h.db(), cat)
	}
	awarded := awardStaffCreditIdempotent(r.Context(), h.db(), staffID, cat, pts, req.EntityType, entID, req.Summary, actorID)
	response.Success(w, http.StatusCreated, "Staff promotion credit recorded", map[string]interface{}{
		"awarded": awarded,
		"points":  pts,
	})
}
