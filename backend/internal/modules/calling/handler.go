// handler.go manages LiveKit call session schema, route registration, call initiation, status polling, and incoming call queries.
package calling

import (
	"sync"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/push"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/storage"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var errLiveKitNotConfigured = errors.New("livekit calling service is not configured")

type Handler struct {
	db        *gorm.DB
	pusher    push.Sender
	s3        *storage.S3Client
	rdb       *redis.Client
	jwtSecret string
}

func NewHandler(db *gorm.DB, pusher push.Sender, s3 ...*storage.S3Client) *Handler {
	EnsureCallSessionsSchema(db)
	var s3c *storage.S3Client
	if len(s3) > 0 {
		s3c = s3[0]
	}
	return &Handler{db: db, pusher: pusher, s3: s3c}
}

func (h *Handler) SetSecurityDeps(rdb *redis.Client, jwtSecret string) {
	h.rdb = rdb
	h.jwtSecret = jwtSecret
}


var callSessionsSchemaOnce sync.Once

func EnsureCallSessionsSchema(db *gorm.DB) {
	if db == nil {
		return
	}
		callSessionsSchemaOnce.Do(func() {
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
			target_driver_id UUID,
			target_name VARCHAR(140) NOT NULL DEFAULT 'KAZI Support',
			order_id UUID,
			order_ref VARCHAR(64) NOT NULL DEFAULT '',
			context_json JSONB NOT NULL DEFAULT '{}'::jsonb,
			recording_url TEXT NOT NULL DEFAULT '',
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
		`ALTER TABLE call_sessions ADD COLUMN IF NOT EXISTS target_driver_id UUID`,
		`ALTER TABLE call_sessions ADD COLUMN IF NOT EXISTS target_name VARCHAR(140) NOT NULL DEFAULT 'KAZI Support'`,
		`ALTER TABLE call_sessions ADD COLUMN IF NOT EXISTS order_id UUID`,
		`ALTER TABLE call_sessions ADD COLUMN IF NOT EXISTS context_json JSONB NOT NULL DEFAULT '{}'::jsonb`,
		`ALTER TABLE call_sessions ADD COLUMN IF NOT EXISTS recording_url TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE merchants ADD COLUMN IF NOT EXISTS accepts_web_calls BOOLEAN NOT NULL DEFAULT true`,
		`CREATE TABLE IF NOT EXISTS call_participants (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			call_id UUID NOT NULL REFERENCES call_sessions(id) ON DELETE CASCADE,
			user_id UUID,
			merchant_id UUID,
			driver_id UUID,
			target_type VARCHAR(24) NOT NULL DEFAULT 'merchant',
			display_name VARCHAR(140) NOT NULL DEFAULT '',
			invited_by UUID,
			is_transfer BOOLEAN NOT NULL DEFAULT false,
			status VARCHAR(24) NOT NULL DEFAULT 'ringing',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			delivered_at TIMESTAMPTZ,
			joined_at TIMESTAMPTZ,
			left_at TIMESTAMPTZ
		)`,
		`CREATE INDEX IF NOT EXISTS idx_call_sessions_status ON call_sessions(status, started_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_call_sessions_target ON call_sessions(target_type, target_user_id, target_merchant_id, target_driver_id, status)`,
		`CREATE INDEX IF NOT EXISTS idx_call_sessions_order ON call_sessions(order_id)`,
		`CREATE INDEX IF NOT EXISTS idx_call_participants_call ON call_participants(call_id, status)`,
		`CREATE INDEX IF NOT EXISTS idx_call_participants_target ON call_participants(status, user_id, merchant_id, driver_id)`,
	}
	for _, s := range stmts {
		_ = db.Exec(s).Error
	}
	EnsureCallProSchema(db)
	EnsureCallGovernanceSchema(db)

	})
}


type OrderCallContext struct {
	OrderID      string  `json:"order_id,omitempty"`
	OrderNumber  string  `json:"order_number,omitempty"`
	OrderStatus  string  `json:"order_status,omitempty"`
	TotalAmount  float64 `json:"total_amount,omitempty"`
	MerchantID   string  `json:"merchant_id,omitempty"`
	MerchantName string  `json:"merchant_name,omitempty"`
	DriverID     string  `json:"driver_id,omitempty"`
	DriverName   string  `json:"driver_name,omitempty"`
	CustomerID   string  `json:"customer_id,omitempty"`
	CustomerName string  `json:"customer_name,omitempty"`
}

type CallParticipantDTO struct {
	ID          uuid.UUID  `json:"id"`
	CallID      uuid.UUID  `json:"call_id"`
	UserID      *uuid.UUID `json:"user_id,omitempty"`
	MerchantID  *uuid.UUID `json:"merchant_id,omitempty"`
	DriverID    *uuid.UUID `json:"driver_id,omitempty"`
	TargetType  string     `json:"target_type"`
	DisplayName string     `json:"display_name"`
	IsTransfer  bool       `json:"is_transfer"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	JoinedAt    *time.Time `json:"joined_at,omitempty"`
}

type CallSessionDTO struct {
	ID               uuid.UUID            `json:"id"`
	RoomName         string               `json:"room_name"`
	CallerID         *uuid.UUID           `json:"caller_id,omitempty"`
	CallerName       string               `json:"caller_name"`
	CallerPhone      string               `json:"caller_phone"`
	CallerRole       string               `json:"caller_role"`
	TargetType       string               `json:"target_type"`
	TargetUserID     *uuid.UUID           `json:"target_user_id,omitempty"`
	TargetMerchantID *uuid.UUID           `json:"target_merchant_id,omitempty"`
	TargetDriverID   *uuid.UUID           `json:"target_driver_id,omitempty"`
	TargetName       string               `json:"target_name"`
	OrderID          *uuid.UUID           `json:"order_id,omitempty"`
	OrderRef         string               `json:"order_ref"`
	ContextRaw       string               `json:"-" gorm:"column:context_raw"`
	OrderContext     *OrderCallContext    `json:"order_context,omitempty" gorm:"-"`
	RecordingURL     string               `json:"recording_url"`
	Topic            string               `json:"topic"`
	Status           string               `json:"status"`
	AnsweredBy       *uuid.UUID           `json:"answered_by,omitempty"`
	AnsweredByName   string               `json:"answered_by_name"`
	DurationSec      int                  `json:"duration_sec"`
	Delivered        bool                 `json:"delivered"`
	IsOnHold         bool                 `json:"is_on_hold"`
	CallbackResolved bool                 `json:"callback_resolved"`
	QATag            string               `json:"qa_tag"`
	QANotes          string               `json:"qa_notes"`
	CustomerRating   int                  `json:"customer_rating"`
	Participants     []CallParticipantDTO `json:"participants,omitempty" gorm:"-"`
	StartedAt        time.Time            `json:"started_at"`
	DeliveredAt      *time.Time           `json:"delivered_at,omitempty"`
	AnsweredAt       *time.Time           `json:"answered_at,omitempty"`
	EndedAt          *time.Time           `json:"ended_at,omitempty"`
}

func maskPhone(phone string) string {
	p := strings.TrimSpace(phone)
	if p == "" {
		return ""
	}
	runes := []rune(p)
	n := len(runes)
	if n <= 5 {
		return "•••••"
	}
	prefixLen := 4
	if strings.HasPrefix(p, "+880") && n >= 11 {
		prefixLen = 6
	} else if strings.HasPrefix(p, "+") && n >= 9 {
		prefixLen = 5
	}
	suffixLen := 2
	if prefixLen+suffixLen >= n {
		prefixLen = 2
		suffixLen = 2
	}
	return string(runes[:prefixLen]) + "••••" + string(runes[n-suffixLen:])
}

func hydrateCallDTO(c *CallSessionDTO, viewerIsAdmin bool) {
	if c == nil {
		return
	}
	if raw := strings.TrimSpace(c.ContextRaw); raw != "" && raw != "{}" && raw != "null" {
		var oc OrderCallContext
		if err := json.Unmarshal([]byte(raw), &oc); err == nil && (oc.OrderID != "" || oc.OrderNumber != "") {
			c.OrderContext = &oc
		}
	}
	if !viewerIsAdmin && c.CallerPhone != "" {
		c.CallerPhone = maskPhone(c.CallerPhone)
	}
}

func getLiveKitConfig() (url, apiKey, apiSecret string) {
	url = strings.TrimSpace(os.Getenv("LIVEKIT_URL"))
	apiKey = strings.TrimSpace(os.Getenv("LIVEKIT_API_KEY"))
	apiSecret = strings.TrimSpace(os.Getenv("LIVEKIT_API_SECRET"))
	if !strings.EqualFold(os.Getenv("APP_ENV"), "production") {
		if url == "" {
			url = "ws://localhost:7880"
		}
		if apiKey == "" {
			apiKey = "devkey"
		}
		if apiSecret == "" {
			apiSecret = "devsecret_local_only_not_for_prod_32chars"
		}
	}
	return url, apiKey, apiSecret
}

// resolveLiveKitURL dynamically resolves wss://<domain>/livekit-rtc on production HTTPS
// so browsers never encounter Mixed-Content blocks, while keeping direct ws:// on localhost/LAN.
func resolveLiveKitURL(r *http.Request) string {
	if pub := strings.TrimSpace(os.Getenv("LIVEKIT_PUBLIC_URL")); pub != "" {
		return pub
	}
	defaultURL, _, _ := getLiveKitConfig()
	if r == nil {
		return defaultURL
	}
	proto := strings.ToLower(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")))
	if proto == "" && r.TLS != nil {
		proto = "https"
	}
	host := strings.TrimSpace(r.Header.Get("X-Forwarded-Host"))
	if host == "" {
		host = strings.TrimSpace(r.Host)
	}
	if idx := strings.Index(host, ","); idx != -1 {
		host = strings.TrimSpace(host[:idx])
	}
	isLocal := strings.HasPrefix(host, "localhost") || strings.HasPrefix(host, "127.0.0.1") || strings.HasPrefix(host, "[::1]")
	if proto == "https" && host != "" && !isLocal {
		return fmt.Sprintf("wss://%s/livekit-rtc", host)
	}
	if origin := strings.TrimSpace(r.Header.Get("Origin")); strings.HasPrefix(origin, "https://") {
		originHost := strings.TrimPrefix(origin, "https://")
		if slash := strings.Index(originHost, "/"); slash != -1 {
			originHost = originHost[:slash]
		}
		if originHost != "" && !strings.HasPrefix(originHost, "localhost") && !strings.HasPrefix(originHost, "127.0.0.1") {
			return fmt.Sprintf("wss://%s/livekit-rtc", originHost)
		}
	}
	return defaultURL
}

func mintLiveKitTokenForRequest(r *http.Request, roomName, identity, displayName string) (string, string, error) {
	_, apiKey, apiSecret := getLiveKitConfig()
	if apiKey == "" || apiSecret == "" {
		return "", "", errLiveKitNotConfigured
	}
	lkURL := resolveLiveKitURL(r)
	if lkURL == "" {
		return "", "", errLiveKitNotConfigured
	}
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

func (h *Handler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler, optionalAuth ...func(http.Handler) http.Handler) {
	var optMw func(http.Handler) http.Handler
	if len(optionalAuth) > 0 && optionalAuth[0] != nil {
		optMw = optionalAuth[0]
	}

	// Caller & shared session endpoints (optional auth populates caller_id & viewer role when logged in)
	r.Group(func(pub chi.Router) {
		if optMw != nil {
			pub.Use(optMw)
		}
		pub.Get("/calls/public-policy", h.GetPublicCallPolicy)
		pub.Post("/calls/bridge/ring", h.BridgeRingByPhone)
		pub.With(middleware.RateLimitMiddleware(h.rdb, "calls_start", 15, 10*time.Minute)).Post("/calls/start", h.StartCentralCall)
		pub.Get("/calls/central/{id}/{action}", h.CentralCallAction)
		pub.Post("/calls/central/{id}/{action}", h.CentralCallAction)
		pub.Get("/calls/{id}/status", h.GetCallStatus)
		pub.Post("/calls/{id}/end", h.EndCall)
		pub.Post("/calls/{id}/recording", h.UploadCallRecording)
		pub.Post("/calls/{id}/rating", h.SubmitCallRating)
	})

	// Authenticated endpoints for Customers, Merchants, Riders & Admins
	r.Group(func(p chi.Router) {
		p.Use(authMiddleware)
		p.Get("/calls/my-incoming", h.ListMyIncomingCalls)
		p.Post("/calls/{id}/accept", h.AcceptCall)
		p.Post("/calls/{id}/reject", h.RejectCall)
		p.Post("/calls/{id}/hold", h.ToggleCallHold)
		p.Post("/calls/{id}/invite", h.InviteParticipant)
		p.Post("/calls/{id}/transfer", h.TransferCall)
		p.Get("/calls/merchant-availability", h.GetMerchantCallAvailability)
		p.Put("/calls/merchant-availability", h.SetMerchantCallAvailability)
	})

	// Admin / Support Call Center queue, outbound directory & logs
	r.Group(func(a chi.Router) {
		a.Use(authMiddleware, middleware.RequireRole("admin", "super_admin", "support"))
		a.Get("/calls/ringing", h.ListRingingCalls)
		a.Get("/calls/logs", h.GetCallLogs)
		a.Get("/calls/directory", h.GetCallDirectory)
		a.Get("/calls/caller-lookup", h.LookupCallerProfile)
		a.Get("/calls/missed-queue", h.ListMissedCallbackQueue)
		a.Post("/calls/{id}/resolve-missed", h.ResolveMissedCall)
		a.Put("/calls/{id}/notes", h.UpdateCallQANotes)
		a.Get("/calls/sla-alerts", h.GetOrderSLAAlerts)
		a.Get("/calls/settings", h.AdminGetCallSettings)
		a.Put("/calls/settings", h.AdminUpdateCallSettings)
		a.Put("/calls/merchants/{id}/permissions", h.AdminUpdateMerchantCallPermissions)
		a.Post("/calls/users/{id}/block", h.AdminToggleUserCallBlock)
		a.Post("/calls/{id}/join-supervisor", h.AdminSupervisorJoin)
		a.Post("/calls/{id}/force-end", h.AdminForceEndCall)
	})
}

const callSelectCols = `
	id, room_name, caller_id, caller_name, caller_phone, caller_role,
	target_type, target_user_id, target_merchant_id, target_driver_id, target_name,
	order_id, order_ref, COALESCE(context_json::text, '{}') AS context_raw, COALESCE(recording_url, '') AS recording_url,
	topic, status, answered_by, answered_by_name, duration_sec,
	(delivered_at IS NOT NULL) AS delivered,
	COALESCE(is_on_hold, false) AS is_on_hold,
	COALESCE(callback_resolved, false) AS callback_resolved,
	COALESCE(qa_tag, '') AS qa_tag,
	COALESCE(qa_notes, '') AS qa_notes,
	COALESCE(customer_rating, 0) AS customer_rating,
	started_at, delivered_at, answered_at, ended_at
`

func (h *Handler) isUserAdmin(ctx context.Context, uid uuid.UUID) bool {
	if uid == uuid.Nil || h.db == nil {
		return false
	}
	var isAdmin bool
	_ = h.db.WithContext(ctx).Raw(`
		SELECT EXISTS(SELECT 1 FROM users WHERE id = ? AND role IN ('admin', 'super_admin', 'support'))
	`, uid).Scan(&isAdmin).Error
	return isAdmin
}

func (h *Handler) loadParticipantsMap(ctx context.Context, callIDs []uuid.UUID) map[uuid.UUID][]CallParticipantDTO {
	out := make(map[uuid.UUID][]CallParticipantDTO)
	if len(callIDs) == 0 || h.db == nil {
		return out
	}
	rows := make([]CallParticipantDTO, 0)
	_ = h.db.WithContext(ctx).Raw(`
		SELECT id, call_id, user_id, merchant_id, driver_id, target_type, display_name, is_transfer, status, created_at, joined_at
		FROM call_participants
		WHERE call_id IN ?
		ORDER BY created_at ASC
	`, callIDs).Scan(&rows).Error
	for _, p := range rows {
		out[p.CallID] = append(out[p.CallID], p)
	}
	return out
}

func (h *Handler) inspectOrderContext(ctx context.Context, orderID uuid.UUID) (*OrderCallContext, *uuid.UUID, *uuid.UUID, *uuid.UUID) {
	var row struct {
		ID           uuid.UUID  `gorm:"column:id"`
		OrderNumber  string     `gorm:"column:order_number"`
		Status       string     `gorm:"column:status"`
		TotalAmount  float64    `gorm:"column:total_amount"`
		CustomerID   *uuid.UUID `gorm:"column:user_id"`
		CustomerName string     `gorm:"column:customer_name"`
		MerchantID   *uuid.UUID `gorm:"column:merchant_id"`
		MerchantName string     `gorm:"column:merchant_name"`
		DriverID     *uuid.UUID `gorm:"column:driver_id"`
		DriverName   string     `gorm:"column:driver_name"`
	}
	res := h.db.WithContext(ctx).Raw(`
		SELECT o.id,
		       COALESCE(o.order_number, '') AS order_number,
		       COALESCE(o.status, '') AS status,
		       COALESCE(o.total_amount, 0) AS total_amount,
		       o.user_id,
		       COALESCE(NULLIF(TRIM(cu.full_name), ''), cu.phone, 'Customer') AS customer_name,
		       o.merchant_id,
		       COALESCE(m.business_name, '') AS merchant_name,
		       o.driver_id,
		       COALESCE(NULLIF(TRIM(du.full_name), ''), du.phone, '') AS driver_name
		FROM orders o
		LEFT JOIN users cu ON cu.id = o.user_id
		LEFT JOIN merchants m ON m.id = o.merchant_id
		LEFT JOIN drivers d ON d.id = o.driver_id
		LEFT JOIN users du ON du.id = d.user_id
		WHERE o.id = ?
		LIMIT 1
	`, orderID).Scan(&row)
	if res.Error != nil || res.RowsAffected == 0 {
		return nil, nil, nil, nil
	}
	oc := &OrderCallContext{
		OrderID:      row.ID.String(),
		OrderNumber:  row.OrderNumber,
		OrderStatus:  row.Status,
		TotalAmount:  row.TotalAmount,
		MerchantName: row.MerchantName,
		DriverName:   row.DriverName,
		CustomerName: row.CustomerName,
	}
	if row.MerchantID != nil {
		oc.MerchantID = row.MerchantID.String()
	}
	if row.DriverID != nil {
		oc.DriverID = row.DriverID.String()
	}
	if row.CustomerID != nil {
		oc.CustomerID = row.CustomerID.String()
	}
	return oc, row.CustomerID, row.MerchantID, row.DriverID
}

func (h *Handler) StartCall(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CallerName       string `json:"caller_name"`
		CallerPhone      string `json:"caller_phone"`
		CallerRole       string `json:"caller_role"`        // customer | merchant | rider | admin
		TargetType       string `json:"target_type"`        // admin | merchant | rider | customer
		TargetUserID     string `json:"target_user_id"`     // for calling specific customer/user
		TargetMerchantID string `json:"target_merchant_id"` // for calling specific store/merchant
		TargetDriverID   string `json:"target_driver_id"`   // for calling specific rider/driver
		TargetName       string `json:"target_name"`
		OrderID          string `json:"order_id"`
		RideID           string `json:"ride_id"`
		OrderRef         string `json:"order_ref"`
		Topic            string `json:"topic"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	ctx := r.Context()
	var callerID *uuid.UUID
	dbUserRole := ""
	if uid := middleware.GetUserID(r); uid != uuid.Nil {
		callerID = &uid
		var u struct {
			Name  string `gorm:"column:name"`
			Phone string `gorm:"column:phone"`
			Role  string `gorm:"column:role"`
		}
		if err := h.db.WithContext(ctx).Raw(`
			SELECT COALESCE(NULLIF(TRIM(full_name), ''), phone, 'User') AS name,
			       COALESCE(phone, '') AS phone,
			       COALESCE(role, 'customer') AS role
			FROM users WHERE id = ? LIMIT 1
		`, uid).Scan(&u).Error; err == nil {
			dbUserRole = strings.ToLower(strings.TrimSpace(u.Role))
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
	// Prevent non-admin users from spoofing caller_role="admin"
	if role == "admin" && dbUserRole != "admin" && dbUserRole != "super_admin" && dbUserRole != "support" {
		role = "customer"
	}

	targetType := strings.ToLower(strings.TrimSpace(req.TargetType))
	if targetType != "merchant" && targetType != "customer" && targetType != "rider" {
		targetType = "admin"
	}

	// Inspect Order Context if order_id is attached (Module 1)
	var orderUUID *uuid.UUID
	var orderCtx *OrderCallContext
	contextJSONStr := "{}"
	if rawOID := strings.TrimSpace(req.OrderID); rawOID != "" {
		if parsedOID, err := uuid.Parse(rawOID); err == nil {
			oc, ordCustID, ordMerchID, ordDrvID := h.inspectOrderContext(ctx, parsedOID)
			if oc != nil {
				orderUUID = &parsedOID
				orderCtx = oc
				if strings.TrimSpace(req.OrderRef) == "" && oc.OrderNumber != "" {
					req.OrderRef = oc.OrderNumber
				}
				if b, err := json.Marshal(oc); err == nil {
					contextJSONStr = string(b)
				}
				if targetType == "merchant" && strings.TrimSpace(req.TargetMerchantID) == "" && ordMerchID != nil {
					req.TargetMerchantID = ordMerchID.String()
				}
				if targetType == "rider" && strings.TrimSpace(req.TargetDriverID) == "" && ordDrvID != nil {
					req.TargetDriverID = ordDrvID.String()
				}
				if targetType == "customer" && strings.TrimSpace(req.TargetUserID) == "" && ordCustID != nil {
					req.TargetUserID = ordCustID.String()
				}
			}
		}
	}

	// Auto-resolve Passenger/Driver from RideID when calling from Ride Hailing console
	if rawRID := strings.TrimSpace(req.RideID); rawRID != "" {
		if parsedRID, err := uuid.Parse(rawRID); err == nil {
			var rt struct {
				RiderID  uuid.UUID  `gorm:"column:rider_id"`
				DriverID *uuid.UUID `gorm:"column:driver_id"`
			}
			if res := h.db.WithContext(ctx).Raw(`SELECT rider_id, driver_id FROM ride_trips WHERE id = ? LIMIT 1`, parsedRID).Scan(&rt); res.Error == nil && res.RowsAffected > 0 {
				if targetType == "rider" && strings.TrimSpace(req.TargetDriverID) == "" && rt.DriverID != nil {
					req.TargetDriverID = rt.DriverID.String()
				}
				if targetType == "customer" && strings.TrimSpace(req.TargetUserID) == "" && rt.RiderID != uuid.Nil {
					req.TargetUserID = rt.RiderID.String()
				}
				if strings.TrimSpace(req.OrderRef) == "" {
					req.OrderRef = "RIDE-" + parsedRID.String()[:6]
				}
			}
		}
	}

	var targetUserID *uuid.UUID
	var targetMerchantID *uuid.UUID
	var targetDriverID *uuid.UUID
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
			OwnerID         *uuid.UUID `gorm:"column:user_id"`
			BusinessName    string     `gorm:"column:business_name"`
			AcceptsWebCalls bool       `gorm:"column:accepts_web_calls"`
		}
		res := h.db.WithContext(ctx).Raw(`
			SELECT id, user_id, business_name, COALESCE(accepts_web_calls, true) AS accepts_web_calls
			FROM merchants WHERE id = ? AND deleted_at IS NULL LIMIT 1
		`, mid).Scan(&m)
		if res.Error != nil || res.RowsAffected == 0 {
			response.Error(w, http.StatusNotFound, "Store not found")
			return
		}
		targetMerchantID = &m.ID
		targetUserID = m.OwnerID
		if targetName == "" {
			targetName = m.BusinessName
		}

	case "rider":
		rawDID := strings.TrimSpace(req.TargetDriverID)
		if rawDID == "" {
			rawDID = strings.TrimSpace(req.TargetUserID)
		}
		did, err := uuid.Parse(rawDID)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Valid target_driver_id is required")
			return
		}
		var drv struct {
			DriverID uuid.UUID `gorm:"column:id"`
			UserID   uuid.UUID `gorm:"column:user_id"`
			Name     string    `gorm:"column:name"`
		}
		res := h.db.WithContext(ctx).Raw(`
			SELECT d.id, d.user_id,
			       COALESCE(NULLIF(TRIM(u.full_name), ''), u.phone, 'KAZI Rider') AS name
			FROM drivers d
			JOIN users u ON u.id = d.user_id
			WHERE d.id = ? OR d.user_id = ?
			LIMIT 1
		`, did, did).Scan(&drv)
		if res.Error != nil || res.RowsAffected == 0 {
			response.Error(w, http.StatusNotFound, "Rider not found")
			return
		}
		targetDriverID = &drv.DriverID
		targetUserID = &drv.UserID
		if targetName == "" {
			targetName = drv.Name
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
				SELECT COALESCE(NULLIF(TRIM(full_name), ''), phone, 'Customer') AS name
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

	// Enforce Admin Master Call Governance Policy (10 Role-Pair Matrix, Per-Merchant Overrides, Blocks & Rate Limits)
	callCfg := h.loadCallSettings(ctx)
	if govCode, govMsg := h.validateCallGovernance(ctx, callCfg, callerID, role, targetType, targetUserID, targetMerchantID, targetDriverID, orderUUID); govCode != http.StatusOK {
		response.Error(w, govCode, govMsg)
		return
	}

	topic := strings.TrimSpace(req.Topic)
	if topic == "" {
		switch targetType {
		case "merchant":
			topic = "Store Inquiry Call"
		case "rider":
			topic = "Active Delivery Call"
		case "customer":
			if role == "rider" {
				topic = "Rider Delivery Call"
			} else {
				topic = "KAZI Support Call"
			}
		default:
			topic = "Live Support Call"
		}
		if orderCtx != nil && orderCtx.OrderNumber != "" {
			topic = fmt.Sprintf("Order #%s · %s", orderCtx.OrderNumber, topic)
		}
	}

	callID := uuid.New()
	roomName := fmt.Sprintf("kazi-call-%s", callID.String()[:8])

	var call CallSessionDTO
	if err := h.db.WithContext(ctx).Raw(`
		INSERT INTO call_sessions (
			id, room_name, caller_id, caller_name, caller_phone, caller_role,
			target_type, target_user_id, target_merchant_id, target_driver_id, target_name,
			order_id, order_ref, context_json, topic, status
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?::jsonb, ?, 'ringing')
		RETURNING `+callSelectCols,
		callID, roomName, callerID, name, strings.TrimSpace(req.CallerPhone), role,
		targetType, targetUserID, targetMerchantID, targetDriverID, targetName,
		orderUUID, strings.TrimSpace(req.OrderRef), contextJSONStr, topic,
	).Scan(&call).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	// If Admin initiates outbound callback to a customer, auto-resolve their pending missed calls!
	if role == "admin" && targetType == "customer" && targetUserID != nil {
		_ = h.db.WithContext(ctx).Exec(`
			UPDATE call_sessions
			SET callback_resolved = true
			WHERE caller_id = ? AND target_type = 'admin' AND status IN ('missed', 'rejected') AND callback_resolved = false
		`, *targetUserID).Error
	}

	// Keep unmasked copy for admin push, mask DTO for non-admin HTTP response
	pushCopy := call
	hydrateCallDTO(&pushCopy, targetType == "admin")
	hydrateCallDTO(&call, role == "admin")

	identity := fmt.Sprintf("caller-%s", callID.String()[:8])
	lkURL, token, err := mintLiveKitTokenForRequest(r, roomName, identity, name)
	if err != nil {
		if errors.Is(err, errLiveKitNotConfigured) {
			response.Error(w, http.StatusServiceUnavailable, "Voice calling service is temporarily unavailable")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to mint LiveKit token")
		return
	}

	go h.sendIncomingCallPush(pushCopy)

	respPayload := map[string]any{
		"call":        call,
		"livekit_url": lkURL,
		"token":       token,
		"room_name":   roomName,
	}
	if gt := h.mintGuestCallToken(callID); gt != "" {
		respPayload["guest_token"] = gt
	}
	response.Success(w, http.StatusCreated, "Call initiated", respPayload)
}

func (h *Handler) callTokenSecret() string {
	if h.jwtSecret != "" {
		return h.jwtSecret
	}
	return strings.TrimSpace(os.Getenv("JWT_ACCESS_SECRET"))
}

func (h *Handler) mintGuestCallToken(callID uuid.UUID) string {
	secret := h.callTokenSecret()
	if secret == "" {
		return ""
	}
	exp := time.Now().Add(2 * time.Hour).Unix()
	payload := fmt.Sprintf("%s:%d", callID.String(), exp)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("kazi:call:" + payload))
	return fmt.Sprintf("%d.%s", exp, hex.EncodeToString(mac.Sum(nil)))
}

func (h *Handler) verifyGuestCallToken(callID uuid.UUID, tok string) bool {
	secret := h.callTokenSecret()
	tok = strings.TrimSpace(tok)
	if secret == "" || tok == "" {
		return false
	}
	parts := strings.SplitN(tok, ".", 2)
	if len(parts) != 2 {
		return false
	}
	exp, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return false
	}
	payload := fmt.Sprintf("%s:%d", callID.String(), exp)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("kazi:call:" + payload))
	expected := mac.Sum(nil)
	got, err := hex.DecodeString(parts[1])
	if err != nil || len(got) != len(expected) {
		return false
	}
	return hmac.Equal(got, expected)
}

func (h *Handler) canAccessCall(ctx context.Context, r *http.Request, call *CallSessionDTO) bool {
	if call == nil || call.ID == uuid.Nil {
		return false
	}
	// 1. Check signed guest call token (header or query)
	callTok := r.Header.Get("X-Call-Token")
	if callTok == "" {
		callTok = r.URL.Query().Get("call_token")
	}
	if h.verifyGuestCallToken(call.ID, callTok) {
		return true
	}
	// 2. Check authenticated user / admin / participant match
	uid := middleware.GetUserID(r)
	if uid == uuid.Nil {
		return false
	}
	if h.isUserAdmin(ctx, uid) {
		return true
	}
	if (call.CallerID != nil && *call.CallerID == uid) ||
		(call.TargetUserID != nil && *call.TargetUserID == uid) ||
		(call.AnsweredBy != nil && *call.AnsweredBy == uid) {
		return true
	}
	if call.TargetMerchantID != nil {
		var ownsMerchant bool
		_ = h.db.WithContext(ctx).Raw(`
			SELECT EXISTS(
				SELECT 1 FROM merchants WHERE id = ? AND user_id = ?
				UNION ALL
				SELECT 1 FROM merchant_staff WHERE merchant_id = ? AND user_id = ? AND is_active = true
			)
		`, *call.TargetMerchantID, uid, *call.TargetMerchantID, uid).Scan(&ownsMerchant).Error
		if ownsMerchant {
			return true
		}
	}
	if call.TargetDriverID != nil {
		var ownsDriver bool
		_ = h.db.WithContext(ctx).Raw(`SELECT EXISTS(SELECT 1 FROM drivers WHERE id = ? AND user_id = ?)`, *call.TargetDriverID, uid).Scan(&ownsDriver).Error
		if ownsDriver {
			return true
		}
	}
	var isParticipant bool
	_ = h.db.WithContext(ctx).Raw(`SELECT EXISTS(SELECT 1 FROM call_participants WHERE call_id = ? AND user_id = ?)`, call.ID, uid).Scan(&isParticipant).Error
	return isParticipant
}

func (h *Handler) GetCallStatus(w http.ResponseWriter, r *http.Request) {
	callID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid call ID")
		return
	}
	ctx := r.Context()
	var call CallSessionDTO
	res := h.db.WithContext(ctx).Raw(`SELECT `+callSelectCols+` FROM call_sessions WHERE id = ? LIMIT 1`, callID).Scan(&call)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Call not found")
		return
	}
	if !h.canAccessCall(ctx, r, &call) {
		response.Error(w, http.StatusForbidden, "Not authorized to view this call")
		return
	}
	viewerIsAdmin := h.isUserAdmin(ctx, middleware.GetUserID(r))
	hydrateCallDTO(&call, viewerIsAdmin)
	pm := h.loadParticipantsMap(ctx, []uuid.UUID{call.ID})
	call.Participants = pm[call.ID]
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
	_ = h.db.WithContext(ctx).Exec(`
		UPDATE call_participants
		SET status = 'missed', left_at = NOW()
		WHERE status = 'ringing' AND created_at < NOW() - INTERVAL '90 seconds'
	`).Error

	_ = h.db.WithContext(ctx).Exec(`
		UPDATE call_sessions
		SET delivered_at = NOW()
		WHERE status = 'ringing' AND target_type = 'admin' AND delivered_at IS NULL
	`).Error

	ringing := make([]CallSessionDTO, 0)
	_ = h.db.WithContext(ctx).Raw(`
		SELECT ` + callSelectCols + `
		FROM call_sessions
		WHERE status = 'ringing' AND target_type = 'admin'
		ORDER BY started_at ASC
		LIMIT 10
	`).Scan(&ringing).Error

	active := make([]CallSessionDTO, 0)
	_ = h.db.WithContext(ctx).Raw(`
		SELECT ` + callSelectCols + `
		FROM call_sessions
		WHERE status = 'active'
		ORDER BY answered_at DESC
		LIMIT 10
	`).Scan(&active).Error

	ids := make([]uuid.UUID, 0, len(ringing)+len(active))
	for i := range ringing {
		hydrateCallDTO(&ringing[i], true)
		ids = append(ids, ringing[i].ID)
	}
	for i := range active {
		hydrateCallDTO(&active[i], true)
		ids = append(ids, active[i].ID)
	}
	pm := h.loadParticipantsMap(ctx, ids)
	for i := range ringing {
		ringing[i].Participants = pm[ringing[i].ID]
	}
	for i := range active {
		active[i].Participants = pm[active[i].ID]
	}

	response.Success(w, http.StatusOK, "Live calls", map[string]any{
		"ringing": ringing,
		"active":  active,
	})
}

// ListMyIncomingCalls is polled by logged-in Merchants, Riders & Customers (including 3-way conference invites).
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
	_ = h.db.WithContext(ctx).Exec(`
		UPDATE call_participants
		SET status = 'missed', left_at = NOW()
		WHERE status = 'ringing' AND created_at < NOW() - INTERVAL '90 seconds'
	`).Error

	// Mark direct ringing calls targeted to this user, their merchant store(s), or their driver profile as delivered
	_ = h.db.WithContext(ctx).Exec(`
		UPDATE call_sessions
		SET delivered_at = NOW()
		WHERE status = 'ringing'
		  AND delivered_at IS NULL
		  AND (
		    target_user_id = ?
		    OR target_merchant_id IN (SELECT id FROM merchants WHERE user_id = ? AND deleted_at IS NULL)
		    OR target_driver_id IN (SELECT id FROM drivers WHERE user_id = ?)
		  )
	`, uid, uid, uid).Error

	// Mark ringing 3-way / transfer participant invites as delivered
	_ = h.db.WithContext(ctx).Exec(`
		UPDATE call_participants
		SET delivered_at = NOW()
		WHERE status = 'ringing'
		  AND delivered_at IS NULL
		  AND (
		    user_id = ?
		    OR merchant_id IN (SELECT id FROM merchants WHERE user_id = ? AND deleted_at IS NULL)
		    OR driver_id IN (SELECT id FROM drivers WHERE user_id = ?)
		  )
	`, uid, uid, uid).Error

	ringing := make([]CallSessionDTO, 0)
	_ = h.db.WithContext(ctx).Raw(`
		SELECT `+callSelectCols+`
		FROM call_sessions cs
		WHERE (
			cs.status = 'ringing'
			AND (
				cs.target_user_id = ?
				OR cs.target_merchant_id IN (SELECT id FROM merchants WHERE user_id = ? AND deleted_at IS NULL)
				OR cs.target_driver_id IN (SELECT id FROM drivers WHERE user_id = ?)
			)
		) OR (
			cs.status IN ('ringing', 'active')
			AND EXISTS (
				SELECT 1 FROM call_participants cp
				WHERE cp.call_id = cs.id
				  AND cp.status = 'ringing'
				  AND (
				    cp.user_id = ?
				    OR cp.merchant_id IN (SELECT id FROM merchants WHERE user_id = ? AND deleted_at IS NULL)
				    OR cp.driver_id IN (SELECT id FROM drivers WHERE user_id = ?)
				  )
			)
		)
		ORDER BY cs.started_at ASC
		LIMIT 5
	`, uid, uid, uid, uid, uid, uid).Scan(&ringing).Error

	active := make([]CallSessionDTO, 0)
	_ = h.db.WithContext(ctx).Raw(`
		SELECT `+callSelectCols+`
		FROM call_sessions cs
		WHERE cs.status = 'active'
		  AND (
		    cs.answered_by = ?
		    OR cs.target_user_id = ?
		    OR cs.target_merchant_id IN (SELECT id FROM merchants WHERE user_id = ? AND deleted_at IS NULL)
		    OR cs.target_driver_id IN (SELECT id FROM drivers WHERE user_id = ?)
		    OR EXISTS (
		      SELECT 1 FROM call_participants cp
		      WHERE cp.call_id = cs.id AND cp.status = 'joined'
		        AND (
		          cp.user_id = ?
		          OR cp.merchant_id IN (SELECT id FROM merchants WHERE user_id = ? AND deleted_at IS NULL)
		          OR cp.driver_id IN (SELECT id FROM drivers WHERE user_id = ?)
		        )
		    )
		  )
		ORDER BY cs.answered_at DESC
		LIMIT 5
	`, uid, uid, uid, uid, uid, uid, uid).Scan(&active).Error

	viewerIsAdmin := h.isUserAdmin(ctx, uid)
	for i := range ringing {
		hydrateCallDTO(&ringing[i], viewerIsAdmin)
	}
	for i := range active {
		hydrateCallDTO(&active[i], viewerIsAdmin)
	}

	response.Success(w, http.StatusOK, "My incoming calls", map[string]any{
		"ringing": ringing,
		"active":  active,
	})
}

func (h *Handler) findMatchingParticipantInvite(ctx context.Context, callID, uid uuid.UUID) *CallParticipantDTO {
	var p CallParticipantDTO
	res := h.db.WithContext(ctx).Raw(`
		SELECT id, call_id, user_id, merchant_id, driver_id, target_type, display_name, is_transfer, status, created_at, joined_at
		FROM call_participants
		WHERE call_id = ?
		  AND status IN ('ringing', 'joined')
		  AND (
		    user_id = ?
		    OR merchant_id IN (SELECT id FROM merchants WHERE user_id = ? AND deleted_at IS NULL)
		    OR driver_id IN (SELECT id FROM drivers WHERE user_id = ?)
		  )
		ORDER BY created_at DESC
		LIMIT 1
	`, callID, uid, uid, uid).Scan(&p)
	if res.Error != nil || res.RowsAffected == 0 {
		return nil
	}
	return &p
}

func (h *Handler) canAnswerOrReject(r *http.Request, call CallSessionDTO, uid uuid.UUID) bool {
	ctx := r.Context()
	if h.isUserAdmin(ctx, uid) {
		return true
	}
	if call.TargetUserID != nil && *call.TargetUserID == uid {
		return true
	}
	if call.TargetMerchantID != nil {
		var owns bool
		_ = h.db.WithContext(ctx).Raw(`
			SELECT EXISTS(SELECT 1 FROM merchants WHERE id = ? AND user_id = ? AND deleted_at IS NULL)
		`, *call.TargetMerchantID, uid).Scan(&owns).Error
		if owns {
			return true
		}
	}
	if call.TargetDriverID != nil {
		var isDrv bool
		_ = h.db.WithContext(ctx).Raw(`
			SELECT EXISTS(SELECT 1 FROM drivers WHERE id = ? AND user_id = ?)
		`, *call.TargetDriverID, uid).Scan(&isDrv).Error
		if isDrv {
			return true
		}
	}
	if h.findMatchingParticipantInvite(ctx, call.ID, uid) != nil {
		return true
	}
	return false
}
