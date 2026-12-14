package calling

import (
	"sync"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)


var callProSchemaOnce sync.Once

func EnsureCallProSchema(db *gorm.DB) {
	if db == nil {
		return
	}
		callProSchemaOnce.Do(func() {
stmts := []string{
		`ALTER TABLE call_sessions ADD COLUMN IF NOT EXISTS is_on_hold BOOLEAN NOT NULL DEFAULT false`,
		`ALTER TABLE call_sessions ADD COLUMN IF NOT EXISTS callback_resolved BOOLEAN NOT NULL DEFAULT false`,
		`ALTER TABLE call_sessions ADD COLUMN IF NOT EXISTS qa_tag VARCHAR(48) NOT NULL DEFAULT ''`,
		`ALTER TABLE call_sessions ADD COLUMN IF NOT EXISTS qa_notes TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE call_sessions ADD COLUMN IF NOT EXISTS customer_rating SMALLINT NOT NULL DEFAULT 0`,
		`CREATE INDEX IF NOT EXISTS idx_call_sessions_missed_queue ON call_sessions(status, target_type, callback_resolved, started_at DESC)`,
	}
	for _, s := range stmts {
		_ = db.Exec(s).Error
	}

	})
}


// ToggleCallHold puts an active call on/off hold so the customer hears soothing hold music while the agent checks an order.
func (h *Handler) ToggleCallHold(w http.ResponseWriter, r *http.Request) {
	callID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid call ID")
		return
	}
	uid := middleware.GetUserID(r)
	if uid == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	ctx := r.Context()

	var call CallSessionDTO
	if res := h.db.WithContext(ctx).Raw(`SELECT `+callSelectCols+` FROM call_sessions WHERE id = ? LIMIT 1`, callID).Scan(&call); res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Call not found")
		return
	}
	if !h.isUserAdmin(ctx, uid) && (call.AnsweredBy == nil || *call.AnsweredBy != uid) {
		response.Error(w, http.StatusForbidden, "Only the answering agent or admin can toggle hold")
		return
	}

	var req struct {
		OnHold *bool `json:"on_hold"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	nextHold := !call.IsOnHold
	if req.OnHold != nil {
		nextHold = *req.OnHold
	}

	_ = h.db.WithContext(ctx).Exec(`
		UPDATE call_sessions SET is_on_hold = ? WHERE id = ? AND status = 'active'
	`, nextHold, callID).Error

	response.Success(w, http.StatusOK, "Call hold updated", map[string]any{
		"call_id":    callID,
		"is_on_hold": nextHold,
	})
}

// SubmitCallRating saves a 1-5 star rating after a call ends.
func (h *Handler) SubmitCallRating(w http.ResponseWriter, r *http.Request) {
	callID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid call ID")
		return
	}
	var req struct {
		Rating int `json:"rating"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Rating < 1 || req.Rating > 5 {
		response.Error(w, http.StatusBadRequest, "Rating must be between 1 and 5")
		return
	}
	_ = h.db.WithContext(r.Context()).Exec(`
		UPDATE call_sessions SET customer_rating = ? WHERE id = ?
	`, req.Rating, callID).Error

	response.Success(w, http.StatusOK, "Thank you! Your rating has been saved", map[string]any{
		"rating": req.Rating,
	})
}

// UpdateCallQANotes saves QA disposition tag & notes on a call session in Admin Call Center.
func (h *Handler) UpdateCallQANotes(w http.ResponseWriter, r *http.Request) {
	callID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid call ID")
		return
	}
	var req struct {
		QATag   string `json:"qa_tag"`
		QANotes string `json:"qa_notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid payload")
		return
	}
	tag := strings.TrimSpace(req.QATag)
	if len(tag) > 48 {
		tag = tag[:48]
	}
	notes := strings.TrimSpace(req.QANotes)
	if len([]rune(notes)) > 1000 {
		notes = string([]rune(notes)[:1000])
	}

	_ = h.db.WithContext(r.Context()).Exec(`
		UPDATE call_sessions SET qa_tag = ?, qa_notes = ? WHERE id = ?
	`, tag, notes, callID).Error

	response.Success(w, http.StatusOK, "Call notes saved", map[string]any{
		"qa_tag":   tag,
		"qa_notes": notes,
	})
}

// ListMissedCallbackQueue returns unresolved missed support calls so no customer call is ever lost.
func (h *Handler) ListMissedCallbackQueue(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	items := make([]CallSessionDTO, 0)
	_ = h.db.WithContext(ctx).Raw(`
		SELECT ` + callSelectCols + `
		FROM call_sessions
		WHERE status IN ('missed', 'rejected')
		  AND target_type = 'admin'
		  AND COALESCE(callback_resolved, false) = false
		ORDER BY started_at DESC
		LIMIT 25
	`).Scan(&items).Error

	for i := range items {
		hydrateCallDTO(&items[i], true)
	}
	response.Success(w, http.StatusOK, "Missed call callback queue", items)
}

// ResolveMissedCall marks a missed call as resolved in the callback queue.
func (h *Handler) ResolveMissedCall(w http.ResponseWriter, r *http.Request) {
	callID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid call ID")
		return
	}
	_ = h.db.WithContext(r.Context()).Exec(`
		UPDATE call_sessions SET callback_resolved = true WHERE id = ?
	`, callID).Error
	response.Success(w, http.StatusOK, "Callback resolved", nil)
}

type OrderSLAAlertDTO struct {
	OrderID       uuid.UUID  `json:"order_id"`
	OrderNumber   string     `json:"order_number"`
	Status        string     `json:"status"`
	AlertKind     string     `json:"alert_kind"` // store_unaccepted | rider_unassigned
	WaitMinutes   int        `json:"wait_minutes"`
	TotalAmount   float64    `json:"total_amount"`
	MerchantID    *uuid.UUID `json:"merchant_id,omitempty"`
	MerchantName  string     `json:"merchant_name"`
	MerchantPhone string     `json:"merchant_phone"`
	CustomerID    *uuid.UUID `json:"customer_id,omitempty"`
	CustomerName  string     `json:"customer_name"`
	CreatedAt     time.Time  `json:"created_at"`
}

// GetOrderSLAAlerts (Step 3) surfaces orders stuck >5m waiting for store acceptance or >8m waiting for rider assignment
// so Admin Call Center agents can proactively call the Store or Customer in 1 click before complaints happen.
func (h *Handler) GetOrderSLAAlerts(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	alerts := make([]OrderSLAAlertDTO, 0)
	_ = h.db.WithContext(ctx).Raw(`
		SELECT
			o.id AS order_id,
			COALESCE(o.order_number, '') AS order_number,
			COALESCE(o.status, '') AS status,
			CASE
				WHEN LOWER(o.status) IN ('pending', 'placed') THEN 'store_unaccepted'
				ELSE 'rider_unassigned'
			END AS alert_kind,
			GREATEST(1, EXTRACT(EPOCH FROM (NOW() - o.created_at))::int / 60) AS wait_minutes,
			COALESCE(o.total_amount, 0) AS total_amount,
			o.merchant_id,
			COALESCE(m.business_name, 'Store') AS merchant_name,
			COALESCE(m.phone, '') AS merchant_phone,
			o.user_id AS customer_id,
			COALESCE(NULLIF(TRIM(u.full_name), ''), u.phone, 'Customer') AS customer_name,
			o.created_at
		FROM orders o
		LEFT JOIN merchants m ON m.id = o.merchant_id
		LEFT JOIN users u ON u.id = o.user_id
		WHERE o.created_at > NOW() - INTERVAL '12 hours'
		  AND (
		    (LOWER(o.status) IN ('pending', 'placed') AND o.created_at < NOW() - INTERVAL '5 minutes')
		    OR
		    (LOWER(o.status) IN ('confirmed', 'accepted_by_restaurant', 'preparing', 'ready')
		      AND o.driver_id IS NULL
		      AND COALESCE(LOWER(o.order_type), 'delivery') <> 'pickup'
		      AND o.created_at < NOW() - INTERVAL '8 minutes')
		  )
		ORDER BY o.created_at ASC
		LIMIT 20
	`).Scan(&alerts).Error

	response.Success(w, http.StatusOK, "Live order SLA alerts", alerts)
}
