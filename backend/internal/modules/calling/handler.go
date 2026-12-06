package calling

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/push"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

type Handler struct {
	db     *gorm.DB
	pusher push.Sender
}

func NewHandler(db *gorm.DB, pusher push.Sender) *Handler {
	EnsureCallSessionsSchema(db)
	return &Handler{db: db, pusher: pusher}
}

func EnsureCallSessionsSchema(db *gorm.DB) {
	if db == nil {
		return
	}
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS call_sessions (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			room_name VARCHAR(120) NOT NULL UNIQUE,
			caller_id UUID,
			caller_name VARCHAR(140) NOT NULL DEFAULT 'Guest',
			caller_phone VARCHAR(40) NOT NULL DEFAULT '',
			caller_role VARCHAR(32) NOT NULL DEFAULT 'customer',
			target_type VARCHAR(24) NOT NULL DEFAULT 'admin',
			target_user_id UUID,
			target_merchant_id UUID,
			target_name VARCHAR(140) NOT NULL DEFAULT 'KAZI Support',
			order_ref VARCHAR(64) NOT NULL DEFAULT '',
			topic VARCHAR(160) NOT NULL DEFAULT 'Support Call',
			status VARCHAR(24) NOT NULL DEFAULT 'ringing',
			answered_by UUID,
			answered_by_name VARCHAR(140) NOT NULL DEFAULT '',
			duration_sec INT NOT NULL DEFAULT 0,
			started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			delivered_at TIMESTAMPTZ,
			answered_at TIMESTAMPTZ,
			ended_at TIMESTAMPTZ
		)`,
		`ALTER TABLE call_sessions ADD COLUMN IF NOT EXISTS delivered_at TIMESTAMPTZ`,
		`ALTER TABLE call_sessions ADD COLUMN IF NOT EXISTS target_type VARCHAR(24) NOT NULL DEFAULT 'admin'`,
		`ALTER TABLE call_sessions ADD COLUMN IF NOT EXISTS target_user_id UUID`,
		`ALTER TABLE call_sessions ADD COLUMN IF NOT EXISTS target_merchant_id UUID`,
		`ALTER TABLE call_sessions ADD COLUMN IF NOT EXISTS target_name VARCHAR(140) NOT NULL DEFAULT 'KAZI Support'`,
		`ALTER TABLE merchants ADD COLUMN IF NOT EXISTS accepts_web_calls BOOLEAN NOT NULL DEFAULT true`,
		`CREATE INDEX IF NOT EXISTS idx_call_sessions_status ON call_sessions(status, started_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_call_sessions_target ON call_sessions(target_type, target_user_id, target_merchant_id, status)`,
	}
	for _, s := range stmts {
		_ = db.Exec(s).Error
	}
}

type CallSessionDTO struct {
	ID               uuid.UUID  `json:"id"`
	RoomName         string     `json:"room_name"`
	CallerID         *uuid.UUID `json:"caller_id,omitempty"`
	CallerName       string     `json:"caller_name"`
	CallerPhone      string     `json:"caller_phone"`
	CallerRole       string     `json:"caller_role"`
	TargetType       string     `json:"target_type"`
	TargetUserID     *uuid.UUID `json:"target_user_id,omitempty"`
	TargetMerchantID *uuid.UUID `json:"target_merchant_id,omitempty"`
	TargetName       string     `json:"target_name"`
	OrderRef         string     `json:"order_ref"`
	Topic            string     `json:"topic"`
	Status           string     `json:"status"`
	AnsweredBy       *uuid.UUID `json:"answered_by,omitempty"`
	AnsweredByName   string     `json:"answered_by_name"`
	DurationSec      int        `json:"duration_sec"`
	Delivered        bool       `json:"delivered"`
	StartedAt        time.Time  `json:"started_at"`
	DeliveredAt      *time.Time `json:"delivered_at,omitempty"`
	AnsweredAt       *time.Time `json:"answered_at,omitempty"`
	EndedAt          *time.Time `json:"ended_at,omitempty"`
}

func getLiveKitConfig() (url, apiKey, apiSecret string) {
	url = strings.TrimSpace(os.Getenv("LIVEKIT_URL"))
	if url == "" {
		url = "ws://187.124.209.138:7880"
	}
	apiKey = strings.TrimSpace(os.Getenv("LIVEKIT_API_KEY"))
	if apiKey == "" {
		apiKey = "kazi_lk_key"
	}
	apiSecret = strings.TrimSpace(os.Getenv("LIVEKIT_API_SECRET"))
	if apiSecret == "" {
		apiSecret = "kazi_lk_secret_2026_superapp_secure_key_32chars"
	}
	return url, apiKey, apiSecret
}

func mintLiveKitToken(roomName, identity, displayName string) (string, string, error) {
	lkURL, apiKey, apiSecret := getLiveKitConfig()
	now := time.Now()
	claims := jwt.MapClaims{
		"iss":  apiKey,
		"sub":  identity,
		"name": displayName,
		"iat":  now.Unix(),
		"nbf":  now.Unix(),
		"exp":  now.Add(2 * time.Hour).Unix(),
		"video": map[string]any{
			"room":           roomName,
			"roomJoin":       true,
			"canPublish":     true,
			"canSubscribe":   true,
			"canPublishData": true,
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString([]byte(apiSecret))
	if err != nil {
		return "", "", err
	}
	return lkURL, signed, nil
}

func (h *Handler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	// Caller endpoints (guests & logged-in users can call support or stores)
	r.Post("/calls/start", h.StartCall)
	r.Get("/calls/{id}/status", h.GetCallStatus)
	r.Post("/calls/{id}/end", h.EndCall)

	// Authenticated endpoints for Customers, Merchants, Riders & Admins
	r.Group(func(p chi.Router) {
		p.Use(authMiddleware)
		p.Get("/calls/my-incoming", h.ListMyIncomingCalls)
		p.Post("/calls/{id}/accept", h.AcceptCall)
		p.Post("/calls/{id}/reject", h.RejectCall)
		p.Get("/calls/merchant-availability", h.GetMerchantCallAvailability)
		p.Put("/calls/merchant-availability", h.SetMerchantCallAvailability)
	})

	// Admin / Support Call Center queue, outbound directory & logs
	r.Group(func(a chi.Router) {
		a.Use(authMiddleware, middleware.RequireRole("admin", "super_admin", "support"))
		a.Get("/calls/ringing", h.ListRingingCalls)
		a.Get("/calls/logs", h.GetCallLogs)
		a.Get("/calls/directory", h.GetCallDirectory)
	})
}

const callSelectCols = `
	id, room_name, caller_id, caller_name, caller_phone, caller_role,
	target_type, target_user_id, target_merchant_id, target_name,
	order_ref, topic, status, answered_by, answered_by_name, duration_sec,
	(delivered_at IS NOT NULL) AS delivered, started_at, delivered_at, answered_at, ended_at
`

func (h *Handler) StartCall(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CallerName       string `json:"caller_name"`
		CallerPhone      string `json:"caller_phone"`
		CallerRole       string `json:"caller_role"`        // customer | merchant | rider | admin
		TargetType       string `json:"target_type"`        // admin | merchant | customer
		TargetUserID     string `json:"target_user_id"`     // for calling specific customer/user
		TargetMerchantID string `json:"target_merchant_id"` // for calling specific store/merchant
		TargetName       string `json:"target_name"`
		OrderRef         string `json:"order_ref"`
		Topic            string `json:"topic"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	ctx := r.Context()
	var callerID *uuid.UUID
	if uid := middleware.GetUserID(r); uid != uuid.Nil {
		callerID = &uid
		var u struct {
			Name  string `gorm:"column:name"`
			Phone string `gorm:"column:phone"`
		}
		if err := h.db.WithContext(ctx).Raw(`
			SELECT COALESCE(NULLIF(TRIM(CONCAT(first_name, ' ', last_name)), ''), phone, 'User') AS name,
			       COALESCE(phone, '') AS phone
			FROM users WHERE id = ? LIMIT 1
		`, uid).Scan(&u).Error; err == nil {
			if strings.TrimSpace(req.CallerName) == "" {
				req.CallerName = u.Name
			}
			if strings.TrimSpace(req.CallerPhone) == "" {
				req.CallerPhone = u.Phone
			}
		}
	}

	name := strings.TrimSpace(req.CallerName)
	if name == "" {
		name = "KAZI Customer"
	}
	role := strings.ToLower(strings.TrimSpace(req.CallerRole))
	if role != "merchant" && role != "rider" && role != "admin" {
		role = "customer"
	}

	targetType := strings.ToLower(strings.TrimSpace(req.TargetType))
	if targetType != "merchant" && targetType != "customer" {
		targetType = "admin"
	}

	var targetUserID *uuid.UUID
	var targetMerchantID *uuid.UUID
	targetName := strings.TrimSpace(req.TargetName)

	switch targetType {
	case "merchant":
		mid, err := uuid.Parse(strings.TrimSpace(req.TargetMerchantID))
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Valid target_merchant_id is required")
			return
		}
		var m struct {
			ID              uuid.UUID  `gorm:"column:id"`
			OwnerID         *uuid.UUID `gorm:"column:owner_id"`
			BusinessName    string     `gorm:"column:business_name"`
			AcceptsWebCalls bool       `gorm:"column:accepts_web_calls"`
		}
		res := h.db.WithContext(ctx).Raw(`
			SELECT id, owner_id, business_name, COALESCE(accepts_web_calls, true) AS accepts_web_calls
			FROM merchants WHERE id = ? AND deleted_at IS NULL LIMIT 1
		`, mid).Scan(&m)
		if res.Error != nil || res.RowsAffected == 0 {
			response.Error(w, http.StatusNotFound, "Store not found")
			return
		}
		// Respect merchant call switch for customer calls (Admin can always reach merchant!)
		if role != "admin" && !m.AcceptsWebCalls {
			response.Error(w, http.StatusConflict, "এই স্টোরটি এখন কল রিসিভ করছে না")
			return
		}
		targetMerchantID = &m.ID
		targetUserID = m.OwnerID
		if targetName == "" {
			targetName = m.BusinessName
		}
	case "customer":
		uid, err := uuid.Parse(strings.TrimSpace(req.TargetUserID))
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Valid target_user_id is required")
			return
		}
		targetUserID = &uid
		if targetName == "" {
			var u struct {
				Name string `gorm:"column:name"`
			}
			_ = h.db.WithContext(ctx).Raw(`
				SELECT COALESCE(NULLIF(TRIM(CONCAT(first_name, ' ', last_name)), ''), phone, 'Customer') AS name
				FROM users WHERE id = ? LIMIT 1
			`, uid).Scan(&u).Error
			targetName = u.Name
		}
		if targetName == "" {
			targetName = "KAZI Customer"
		}
	default:
		if targetName == "" {
			targetName = "KAZI Support"
		}
	}

	topic := strings.TrimSpace(req.Topic)
	if topic == "" {
		if targetType == "merchant" {
			topic = "Store Inquiry Call"
		} else if targetType == "customer" {
			topic = "KAZI Admin Support Call"
		} else {
			topic = "Live Support Call"
		}
	}

	callID := uuid.New()
	roomName := fmt.Sprintf("kazi-call-%s", callID.String()[:8])

	var call CallSessionDTO
	if err := h.db.WithContext(ctx).Raw(`
		INSERT INTO call_sessions (
			id, room_name, caller_id, caller_name, caller_phone, caller_role,
			target_type, target_user_id, target_merchant_id, target_name,
			order_ref, topic, status
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'ringing')
		RETURNING `+callSelectCols,
		callID, roomName, callerID, name, strings.TrimSpace(req.CallerPhone), role,
		targetType, targetUserID, targetMerchantID, targetName,
		strings.TrimSpace(req.OrderRef), topic,
	).Scan(&call).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	identity := fmt.Sprintf("caller-%s", callID.String()[:8])
	lkURL, token, err := mintLiveKitToken(roomName, identity, name)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to mint LiveKit token")
		return
	}

	// Fire High-Priority FCM Device Push asynchronously so minimized/closed browsers & Android APK ring immediately
	go h.sendIncomingCallPush(call)

	response.Success(w, http.StatusCreated, "Call initiated", map[string]any{
		"call":        call,
		"livekit_url": lkURL,
		"token":       token,
		"room_name":   roomName,
	})
}

func (h *Handler) GetCallStatus(w http.ResponseWriter, r *http.Request) {
	callID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid call ID")
		return
	}
	var call CallSessionDTO
	res := h.db.WithContext(r.Context()).Raw(`SELECT `+callSelectCols+` FROM call_sessions WHERE id = ? LIMIT 1`, callID).Scan(&call)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Call not found")
		return
	}
	response.Success(w, http.StatusOK, "Call status", call)
}

// ListRingingCalls is polled by online Admin agents (receives calls directed to target_type = 'admin').
func (h *Handler) ListRingingCalls(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_ = h.db.WithContext(ctx).Exec(`
		UPDATE call_sessions
		SET status = 'missed', ended_at = NOW()
		WHERE status = 'ringing' AND started_at < NOW() - INTERVAL '90 seconds'
	`).Error

	// Mark admin-targeted ringing calls as delivered now that an online Admin tab polled them
	_ = h.db.WithContext(ctx).Exec(`
		UPDATE call_sessions
		SET delivered_at = NOW()
		WHERE status = 'ringing' AND target_type = 'admin' AND delivered_at IS NULL
	`).Error

	ringing := make([]CallSessionDTO, 0)
	_ = h.db.WithContext(ctx).Raw(`
		SELECT `+callSelectCols+`
		FROM call_sessions
		WHERE status = 'ringing' AND target_type = 'admin'
		ORDER BY started_at ASC
		LIMIT 10
	`).Scan(&ringing).Error

	active := make([]CallSessionDTO, 0)
	_ = h.db.WithContext(ctx).Raw(`
		SELECT `+callSelectCols+`
		FROM call_sessions
		WHERE status = 'active'
		ORDER BY answered_at DESC
		LIMIT 10
	`).Scan(&active).Error

	response.Success(w, http.StatusOK, "Live calls", map[string]any{
		"ringing": ringing,
		"active":  active,
	})
}

// ListMyIncomingCalls is polled by logged-in Merchants (for their store) & Customers (for direct Admin calls).
func (h *Handler) ListMyIncomingCalls(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	if uid == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	ctx := r.Context()

	_ = h.db.WithContext(ctx).Exec(`
		UPDATE call_sessions
		SET status = 'missed', ended_at = NOW()
		WHERE status = 'ringing' AND started_at < NOW() - INTERVAL '90 seconds'
	`).Error

	// Mark ringing calls targeted to this user or their merchant store(s) as delivered!
	_ = h.db.WithContext(ctx).Exec(`
		UPDATE call_sessions
		SET delivered_at = NOW()
		WHERE status = 'ringing'
		  AND delivered_at IS NULL
		  AND (
		    target_user_id = ?
		    OR target_merchant_id IN (SELECT id FROM merchants WHERE owner_id = ? AND deleted_at IS NULL)
		  )
	`, uid, uid).Error

	ringing := make([]CallSessionDTO, 0)
	_ = h.db.WithContext(ctx).Raw(`
		SELECT `+callSelectCols+`
		FROM call_sessions
		WHERE status = 'ringing'
		  AND (
		    target_user_id = ?
		    OR target_merchant_id IN (SELECT id FROM merchants WHERE owner_id = ? AND deleted_at IS NULL)
		  )
		ORDER BY started_at ASC
		LIMIT 5
	`, uid, uid).Scan(&ringing).Error

	active := make([]CallSessionDTO, 0)
	_ = h.db.WithContext(ctx).Raw(`
		SELECT `+callSelectCols+`
		FROM call_sessions
		WHERE status = 'active'
		  AND (
		    answered_by = ?
		    OR target_user_id = ?
		    OR target_merchant_id IN (SELECT id FROM merchants WHERE owner_id = ? AND deleted_at IS NULL)
		  )
		ORDER BY answered_at DESC
		LIMIT 5
	`, uid, uid, uid).Scan(&active).Error

	response.Success(w, http.StatusOK, "My incoming calls", map[string]any{
		"ringing": ringing,
		"active":  active,
	})
}

func (h *Handler) canAnswerOrReject(r *http.Request, call CallSessionDTO, uid uuid.UUID) bool {
	if call.TargetType == "admin" {
		// Check if user has admin/super_admin/support role
		var isAdmin bool
		_ = h.db.WithContext(r.Context()).Raw(`
			SELECT EXISTS(
				SELECT 1 FROM users WHERE id = ? AND role IN ('admin', 'super_admin', 'support')
			)
		`, uid).Scan(&isAdmin).Error
		return isAdmin
	}
	if call.TargetUserID != nil && *call.TargetUserID == uid {
		return true
	}
	if call.TargetMerchantID != nil {
		var owns bool
		_ = h.db.WithContext(r.Context()).Raw(`
			SELECT EXISTS(SELECT 1 FROM merchants WHERE id = ? AND owner_id = ? AND deleted_at IS NULL)
		`, *call.TargetMerchantID, uid).Scan(&owns).Error
		return owns
	}
	return false
}

func (h *Handler) AcceptCall(w http.ResponseWriter, r *http.Request) {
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

	var existing CallSessionDTO
	resCheck := h.db.WithContext(ctx).Raw(`SELECT `+callSelectCols+` FROM call_sessions WHERE id = ? LIMIT 1`, callID).Scan(&existing)
	if resCheck.Error != nil || resCheck.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Call not found")
		return
	}
	if !h.canAnswerOrReject(r, existing, uid) {
		response.Error(w, http.StatusForbidden, "Not authorized to answer this call")
		return
	}

	answerName := existing.TargetName
	var u struct {
		Name string `gorm:"column:name"`
	}
	if err := h.db.WithContext(ctx).Raw(`
		SELECT COALESCE(NULLIF(TRIM(CONCAT(first_name, ' ', last_name)), ''), email, 'User') AS name
		FROM users WHERE id = ? LIMIT 1
	`, uid).Scan(&u).Error; err == nil && u.Name != "" {
		if existing.TargetType == "admin" {
			answerName = u.Name
		} else if answerName == "" {
			answerName = u.Name
		}
	}

	var call CallSessionDTO
	res := h.db.WithContext(ctx).Raw(`
		UPDATE call_sessions
		SET status = 'active', answered_by = ?, answered_by_name = ?, answered_at = NOW(), delivered_at = COALESCE(delivered_at, NOW())
		WHERE id = ? AND status IN ('ringing', 'active')
		RETURNING `+callSelectCols,
		uid, answerName, callID,
	).Scan(&call)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusConflict, "Call is no longer ringing")
		return
	}

	identity := fmt.Sprintf("callee-%s", uid.String()[:8])
	lkURL, token, err := mintLiveKitToken(call.RoomName, identity, answerName)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to mint LiveKit token")
		return
	}

	response.Success(w, http.StatusOK, "Call accepted", map[string]any{
		"call":        call,
		"livekit_url": lkURL,
		"token":       token,
		"room_name":   call.RoomName,
	})
}

func (h *Handler) RejectCall(w http.ResponseWriter, r *http.Request) {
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
	var existing CallSessionDTO
	if res := h.db.WithContext(r.Context()).Raw(`SELECT `+callSelectCols+` FROM call_sessions WHERE id = ? LIMIT 1`, callID).Scan(&existing); res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Call not found")
		return
	}
	if !h.canAnswerOrReject(r, existing, uid) {
		response.Error(w, http.StatusForbidden, "Not authorized to decline this call")
		return
	}
	_ = h.db.WithContext(r.Context()).Exec(`
		UPDATE call_sessions SET status = 'rejected', ended_at = NOW()
		WHERE id = ? AND status = 'ringing'
	`, callID).Error
	go h.sendCallCancelledPush(existing)
	response.Success(w, http.StatusOK, "Call rejected", nil)
}

func (h *Handler) EndCall(w http.ResponseWriter, r *http.Request) {
	callID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid call ID")
		return
	}
	var prev CallSessionDTO
	_ = h.db.WithContext(r.Context()).Raw(`SELECT `+callSelectCols+` FROM call_sessions WHERE id = ? LIMIT 1`, callID).Scan(&prev).Error

	_ = h.db.WithContext(r.Context()).Exec(`
		UPDATE call_sessions
		SET status = CASE WHEN status = 'ringing' THEN 'cancelled' ELSE 'ended' END,
		    ended_at = NOW(),
		    duration_sec = CASE WHEN answered_at IS NOT NULL THEN GREATEST(0, EXTRACT(EPOCH FROM (NOW() - answered_at))::int) ELSE 0 END
		WHERE id = ? AND status IN ('ringing', 'active')
	`, callID).Error
	if prev.ID != uuid.Nil && prev.Status == "ringing" {
		go h.sendCallCancelledPush(prev)
	}
	response.Success(w, http.StatusOK, "Call ended", nil)
}

func (h *Handler) GetMerchantCallAvailability(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	if uid == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var row struct {
		MerchantID      uuid.UUID `json:"merchant_id" gorm:"column:id"`
		BusinessName    string    `json:"business_name" gorm:"column:business_name"`
		AcceptsWebCalls bool      `json:"accepts_web_calls" gorm:"column:accepts_web_calls"`
	}
	res := h.db.WithContext(r.Context()).Raw(`
		SELECT id, business_name, COALESCE(accepts_web_calls, true) AS accepts_web_calls
		FROM merchants WHERE owner_id = ? AND deleted_at IS NULL ORDER BY created_at ASC LIMIT 1
	`, uid).Scan(&row)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Success(w, http.StatusOK, "No merchant", map[string]any{"accepts_web_calls": true})
		return
	}
	response.Success(w, http.StatusOK, "Merchant call availability", row)
}

func (h *Handler) SetMerchantCallAvailability(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	if uid == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req struct {
		AcceptsWebCalls bool `json:"accepts_web_calls"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}
	_ = h.db.WithContext(r.Context()).Exec(`
		UPDATE merchants SET accepts_web_calls = ? WHERE owner_id = ? AND deleted_at IS NULL
	`, req.AcceptsWebCalls, uid).Error
	response.Success(w, http.StatusOK, "Merchant call availability updated", map[string]any{
		"accepts_web_calls": req.AcceptsWebCalls,
	})
}

func (h *Handler) GetCallLogs(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logs := make([]CallSessionDTO, 0)
	_ = h.db.WithContext(ctx).Raw(`
		SELECT `+callSelectCols+`
		FROM call_sessions
		ORDER BY started_at DESC
		LIMIT 50
	`).Scan(&logs).Error

	var kpi struct {
		ActiveCalls    int64 `json:"active_calls"`
		RingingCalls   int64 `json:"ringing_calls"`
		TotalToday     int64 `json:"total_today"`
		AvgDurationSec int64 `json:"avg_duration_sec"`
	}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) FILTER (WHERE status = 'active') AS active_calls,
			COUNT(*) FILTER (WHERE status = 'ringing') AS ringing_calls,
			COUNT(*) FILTER (WHERE started_at >= CURRENT_DATE) AS total_today,
			COALESCE(ROUND(AVG(duration_sec) FILTER (WHERE duration_sec > 0))::bigint, 0) AS avg_duration_sec
		FROM call_sessions
	`).Scan(&kpi).Error

	response.Success(w, http.StatusOK, "Call logs", map[string]any{
		"kpi":  kpi,
		"logs": logs,
	})
}

func (h *Handler) GetCallDirectory(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	like := "%" + q + "%"

	merchants := make([]struct {
		ID              uuid.UUID `json:"id"`
		BusinessName    string    `json:"business_name"`
		Phone           string    `json:"phone"`
		AcceptsWebCalls bool      `json:"accepts_web_calls"`
	}, 0)
	if q != "" {
		_ = h.db.WithContext(ctx).Raw(`
			SELECT id, business_name, COALESCE(phone, '') AS phone, COALESCE(accepts_web_calls, true) AS accepts_web_calls
			FROM merchants
			WHERE deleted_at IS NULL AND (business_name ILIKE ? OR phone ILIKE ?)
			ORDER BY business_name ASC LIMIT 30
		`, like, like).Scan(&merchants).Error
	} else {
		_ = h.db.WithContext(ctx).Raw(`
			SELECT id, business_name, COALESCE(phone, '') AS phone, COALESCE(accepts_web_calls, true) AS accepts_web_calls
			FROM merchants
			WHERE deleted_at IS NULL
			ORDER BY business_name ASC LIMIT 30
		`).Scan(&merchants).Error
	}

	customers := make([]struct {
		ID    uuid.UUID `json:"id"`
		Name  string    `json:"name"`
		Phone string    `json:"phone"`
		Email string    `json:"email"`
	}, 0)
	if q != "" {
		_ = h.db.WithContext(ctx).Raw(`
			SELECT id,
			       COALESCE(NULLIF(TRIM(CONCAT(first_name, ' ', last_name)), ''), phone, email, 'Customer') AS name,
			       COALESCE(phone, '') AS phone,
			       COALESCE(email, '') AS email
			FROM users
			WHERE deleted_at IS NULL AND role = 'customer'
			  AND (first_name ILIKE ? OR last_name ILIKE ? OR phone ILIKE ? OR email ILIKE ?)
			ORDER BY created_at DESC LIMIT 30
		`, like, like, like, like).Scan(&customers).Error
	} else {
		_ = h.db.WithContext(ctx).Raw(`
			SELECT id,
			       COALESCE(NULLIF(TRIM(CONCAT(first_name, ' ', last_name)), ''), phone, email, 'Customer') AS name,
			       COALESCE(phone, '') AS phone,
			       COALESCE(email, '') AS email
			FROM users
			WHERE deleted_at IS NULL AND role = 'customer'
			ORDER BY created_at DESC LIMIT 30
		`).Scan(&customers).Error
	}

	response.Success(w, http.StatusOK, "Call directory", map[string]any{
		"merchants": merchants,
		"customers": customers,
	})
}

func (h *Handler) collectTargetPushTokens(ctx context.Context, call CallSessionDTO) []string {
	if h.db == nil {
		return nil
	}
	tokens := make([]string, 0)
	switch call.TargetType {
	case "admin":
		_ = h.db.WithContext(ctx).Raw(`
			SELECT DISTINCT pt.token
			FROM push_tokens pt
			JOIN users u ON u.id = pt.user_id
			WHERE pt.is_active = true AND u.role IN ('admin', 'super_admin', 'support')
			LIMIT 50
		`).Scan(&tokens).Error
	case "merchant":
		if call.TargetMerchantID != nil {
			_ = h.db.WithContext(ctx).Raw(`
				SELECT DISTINCT pt.token
				FROM push_tokens pt
				JOIN merchants m ON m.owner_id = pt.user_id
				WHERE pt.is_active = true AND m.id = ?
				LIMIT 20
			`, *call.TargetMerchantID).Scan(&tokens).Error
		}
		if len(tokens) == 0 && call.TargetUserID != nil {
			_ = h.db.WithContext(ctx).Raw(`
				SELECT DISTINCT token FROM push_tokens WHERE is_active = true AND user_id = ? LIMIT 20
			`, *call.TargetUserID).Scan(&tokens).Error
		}
	case "customer":
		if call.TargetUserID != nil {
			_ = h.db.WithContext(ctx).Raw(`
				SELECT DISTINCT token FROM push_tokens WHERE is_active = true AND user_id = ? LIMIT 20
			`, *call.TargetUserID).Scan(&tokens).Error
		}
	}
	return tokens
}

func acceptLinkForCall(call CallSessionDTO) string {
	switch call.TargetType {
	case "admin":
		return fmt.Sprintf("/admin/call-center?accept_call=%s", call.ID.String())
	case "merchant":
		return fmt.Sprintf("/merchant?accept_call=%s", call.ID.String())
	default:
		return fmt.Sprintf("/?accept_call=%s", call.ID.String())
	}
}

func (h *Handler) sendIncomingCallPush(call CallSessionDTO) {
	if h.pusher == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()

	tokens := h.collectTargetPushTokens(ctx, call)
	if len(tokens) == 0 {
		return
	}
	title := fmt.Sprintf("📞 Incoming Call: %s", call.CallerName)
	body := call.Topic
	if call.CallerPhone != "" {
		body = fmt.Sprintf("%s · %s", call.CallerPhone, call.Topic)
	}
	data := map[string]string{
		"type":         "INCOMING_CALL",
		"call_id":      call.ID.String(),
		"caller_name":  call.CallerName,
		"caller_phone": call.CallerPhone,
		"caller_role":  call.CallerRole,
		"target_type":  call.TargetType,
		"room_name":    call.RoomName,
		"link_url":     acceptLinkForCall(call),
		"click_url":    acceptLinkForCall(call),
	}
	_ = h.pusher.SendMulti(ctx, tokens, title, body, data)
}

func (h *Handler) sendCallCancelledPush(call CallSessionDTO) {
	if h.pusher == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tokens := h.collectTargetPushTokens(ctx, call)
	if len(tokens) == 0 {
		return
	}
	data := map[string]string{
		"type":    "CALL_CANCELLED",
		"call_id": call.ID.String(),
	}
	_ = h.pusher.SendMulti(ctx, tokens, "Call Ended", "The incoming call has ended", data)
}
