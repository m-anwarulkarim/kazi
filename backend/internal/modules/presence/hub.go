package presence

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"nhooyr.io/websocket"
)

const (
	entryTTLSeconds = int64(25)
	sweepInterval   = 5 * time.Second
)

// PresenceEntry represents one active Admin or Merchant team member's live location.
type PresenceEntry struct {
	UserID      uuid.UUID `json:"user_id"`
	Name        string    `json:"name"`
	Initials    string    `json:"initials"`
	AvatarURL   string    `json:"avatar_url,omitempty"`
	Role        string    `json:"role"`
	Scope       string    `json:"scope"`
	RouteKey    string    `json:"route_key"`
	SubTab      string    `json:"sub_tab,omitempty"`
	EntityID    string    `json:"entity_id,omitempty"`
	EntityLabel string    `json:"entity_label,omitempty"`
	UpdatedAt   int64     `json:"updated_at"`
}

type wsClient struct {
	userID    uuid.UUID
	scope     string
	name      string
	avatarURL string
	role      string
	conn      *websocket.Conn
}

type wsIncoming struct {
	Type        string `json:"type"`
	RouteKey    string `json:"route_key"`
	SubTab      string `json:"sub_tab"`
	EntityID    string `json:"entity_id"`
	EntityLabel string `json:"entity_label"`
}

type wsSnapshot struct {
	Type  string          `json:"type"`
	Scope string          `json:"scope"`
	Users []PresenceEntry `json:"users"`
}

// Hub manages real-time team presence per isolated scope ("admin" or "merchant:<uuid>").
type Hub struct {
	db        *gorm.DB
	rdb       *redis.Client
	jwtSecret string

	mu      sync.RWMutex
	rooms   map[string]map[*wsClient]bool
	entries map[string]map[uuid.UUID]PresenceEntry
	stopCh  chan struct{}
}

func NewHub(db *gorm.DB, rdb *redis.Client, jwtSecret string) *Hub {
	h := &Hub{
		db:        db,
		rdb:       rdb,
		jwtSecret: jwtSecret,
		rooms:     make(map[string]map[*wsClient]bool),
		entries:   make(map[string]map[uuid.UUID]PresenceEntry),
		stopCh:    make(chan struct{}),
	}
	go h.sweeperLoop()
	return h
}

func (h *Hub) Close() {
	select {
	case <-h.stopCh:
	default:
		close(h.stopCh)
	}
}

func (h *Hub) sweeperLoop() {
	ticker := time.NewTicker(sweepInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			h.sweepStale(time.Now().Unix())
		case <-h.stopCh:
			return
		}
	}
}

func (h *Hub) sweepStale(nowUnix int64) {
	var changedScopes []string

	h.mu.Lock()
	for scope, byUser := range h.entries {
		changed := false
		for uid, ent := range byUser {
			if nowUnix-ent.UpdatedAt > entryTTLSeconds {
				delete(byUser, uid)
				changed = true
				if h.rdb != nil {
					_ = h.rdb.HDel(context.Background(), "presence:"+scope, uid.String()).Err()
				}
			}
		}
		if len(byUser) == 0 {
			delete(h.entries, scope)
		}
		if changed {
			changedScopes = append(changedScopes, scope)
		}
	}
	h.mu.Unlock()

	for _, scope := range changedScopes {
		h.broadcastScope(scope)
	}
}

func computeInitials(name string) string {
	parts := strings.Fields(strings.TrimSpace(name))
	if len(parts) == 0 {
		return "U"
	}
	if len(parts) == 1 {
		runes := []rune(parts[0])
		if len(runes) >= 2 {
			return strings.ToUpper(string(runes[:2]))
		}
		return strings.ToUpper(string(runes[:1]))
	}
	r1 := []rune(parts[0])
	r2 := []rune(parts[len(parts)-1])
	return strings.ToUpper(string(r1[:1]) + string(r2[:1]))
}

func normalizeRouteKey(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "/"
	}
	if idx := strings.IndexAny(s, "?#"); idx != -1 {
		s = s[:idx]
	}
	s = strings.TrimRight(s, "/")
	if s == "" {
		return "/"
	}
	return s
}

func (h *Hub) upsertEntry(ent PresenceEntry) {
	if ent.UpdatedAt == 0 {
		ent.UpdatedAt = time.Now().Unix()
	}
	if ent.Initials == "" {
		ent.Initials = computeInitials(ent.Name)
	}
	ent.RouteKey = normalizeRouteKey(ent.RouteKey)
	ent.SubTab = strings.TrimSpace(ent.SubTab)
	ent.EntityID = strings.TrimSpace(ent.EntityID)
	ent.EntityLabel = strings.TrimSpace(ent.EntityLabel)

	h.mu.Lock()
	if h.entries[ent.Scope] == nil {
		h.entries[ent.Scope] = make(map[uuid.UUID]PresenceEntry)
	}
	h.entries[ent.Scope][ent.UserID] = ent
	h.mu.Unlock()

	if h.rdb != nil {
		if b, err := json.Marshal(ent); err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			_ = h.rdb.HSet(ctx, "presence:"+ent.Scope, ent.UserID.String(), string(b)).Err()
			_ = h.rdb.Expire(ctx, "presence:"+ent.Scope, 60*time.Second).Err()
			cancel()
		}
	}
}

func (h *Hub) removeEntry(scope string, userID uuid.UUID) {
	h.mu.Lock()
	if byUser, ok := h.entries[scope]; ok {
		delete(byUser, userID)
		if len(byUser) == 0 {
			delete(h.entries, scope)
		}
	}
	h.mu.Unlock()

	if h.rdb != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = h.rdb.HDel(ctx, "presence:"+scope, userID.String()).Err()
		cancel()
	}
}

// ActiveUsers returns all non-expired presence entries for the given scope.
func (h *Hub) ActiveUsers(scope string) []PresenceEntry {
	now := time.Now().Unix()
	h.mu.RLock()
	byUser := h.entries[scope]
	out := make([]PresenceEntry, 0, len(byUser))
	for _, ent := range byUser {
		if now-ent.UpdatedAt <= entryTTLSeconds {
			out = append(out, ent)
		}
	}
	h.mu.RUnlock()

	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
		}
		return out[i].UserID.String() < out[j].UserID.String()
	})
	return out
}

func (h *Hub) registerClient(c *wsClient) {
	h.mu.Lock()
	if h.rooms[c.scope] == nil {
		h.rooms[c.scope] = make(map[*wsClient]bool)
	}
	h.rooms[c.scope][c] = true
	h.mu.Unlock()
}

// unregisterClient removes the client and evicts the user's presence entry ONLY if
// the user has no other active WebSocket tabs open in the same scope.
func (h *Hub) unregisterClient(c *wsClient) bool {
	h.mu.Lock()
	stillHasOtherTab := false
	if room, ok := h.rooms[c.scope]; ok {
		delete(room, c)
		for peer := range room {
			if peer.userID == c.userID {
				stillHasOtherTab = true
				break
			}
		}
		if len(room) == 0 {
			delete(h.rooms, c.scope)
		}
	}
	if !stillHasOtherTab {
		if byUser, ok := h.entries[c.scope]; ok {
			delete(byUser, c.userID)
			if len(byUser) == 0 {
				delete(h.entries, c.scope)
			}
		}
	}
	h.mu.Unlock()

	if !stillHasOtherTab && h.rdb != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = h.rdb.HDel(ctx, "presence:"+c.scope, c.userID.String()).Err()
		cancel()
	}
	return !stillHasOtherTab
}

func (h *Hub) broadcastScope(scope string) {
	users := h.ActiveUsers(scope)
	payload, err := json.Marshal(wsSnapshot{
		Type:  "presence_snapshot",
		Scope: scope,
		Users: users,
	})
	if err != nil {
		return
	}

	h.mu.RLock()
	room := h.rooms[scope]
	clients := make([]*wsClient, 0, len(room))
	for c := range room {
		clients = append(clients, c)
	}
	h.mu.RUnlock()

	for _, c := range clients {
		go func(cl *wsClient) {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_ = cl.conn.Write(ctx, websocket.MessageText, payload)
		}(c)
	}
}

func (h *Hub) parseToken(tokenStr string) (uuid.UUID, string, error) {
	tokenStr = strings.TrimSpace(tokenStr)
	if tokenStr == "" {
		return uuid.Nil, "", errors.New("missing token")
	}
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrTokenSignatureInvalid
		}
		return []byte(h.jwtSecret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || !token.Valid {
		return uuid.Nil, "", errors.New("invalid token")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return uuid.Nil, "", errors.New("invalid claims")
	}
	rawUID, _ := claims["user_id"].(string)
	if rawUID == "" {
		rawUID, _ = claims["sub"].(string)
	}
	uid, err := uuid.Parse(rawUID)
	if err != nil || uid == uuid.Nil {
		return uuid.Nil, "", errors.New("invalid user_id")
	}
	role, _ := claims["role"].(string)
	return uid, strings.ToLower(strings.TrimSpace(role)), nil
}

func (h *Hub) resolveUserProfile(ctx context.Context, uid uuid.UUID, fallbackRole string) (string, string, string) {
	name := "Team Member"
	role := fallbackRole
	avatarURL := ""
	if h.db == nil {
		return name, role, avatarURL
	}
	var row struct {
		FullName  string `gorm:"column:full_name"`
		Email     string `gorm:"column:email"`
		Role      string `gorm:"column:role"`
		AvatarURL string `gorm:"column:avatar_url"`
	}
	if err := h.db.WithContext(ctx).Raw(`
		SELECT COALESCE(NULLIF(TRIM(full_name), ''), email, 'Team Member') AS full_name,
		       COALESCE(email, '') AS email,
		       COALESCE(role, '') AS role,
		       COALESCE(avatar_url, '') AS avatar_url
		FROM users WHERE id = ? LIMIT 1
	`, uid).Scan(&row).Error; err == nil {
		if strings.TrimSpace(row.FullName) != "" {
			name = strings.TrimSpace(row.FullName)
		}
		if role == "" && row.Role != "" {
			role = strings.ToLower(strings.TrimSpace(row.Role))
		}
		avatarURL = strings.TrimSpace(row.AvatarURL)
	}
	return name, role, avatarURL
}

// resolveScope enforces strict server-side scope isolation:
// - "admin": only admin / super_admin JWT roles
// - "merchant": resolves merchant_id from merchants.user_id OR active merchant_staff.user_id
func (h *Hub) resolveScope(ctx context.Context, uid uuid.UUID, role, requestedScope, requestedMerchantID string) (string, string, error) {
	reqScope := strings.ToLower(strings.TrimSpace(requestedScope))
	if reqScope == "admin" {
		if role != "admin" && role != "super_admin" {
			return "", "", errors.New("admin access required")
		}
		return "admin", role, nil
	}
	if reqScope != "merchant" {
		return "", "", errors.New("scope must be 'admin' or 'merchant'")
	}
	if managedID, ok := middleware.GetManagedMerchantID(ctx); ok {
		return "merchant:" + managedID.String(), "admin", nil
	}
	if h.db == nil {
		return "", "", errors.New("merchant membership check unavailable")
	}

	var explicitMID uuid.UUID
	if strings.TrimSpace(requestedMerchantID) != "" {
		if parsed, err := uuid.Parse(strings.TrimSpace(requestedMerchantID)); err == nil {
			explicitMID = parsed
		}
	}

	// 1. Check direct merchant ownership
	var owned struct {
		ID uuid.UUID `gorm:"column:id"`
	}
	if explicitMID != uuid.Nil {
		_ = h.db.WithContext(ctx).Raw(
			`SELECT id FROM merchants WHERE id = ? AND user_id = ? AND deleted_at IS NULL LIMIT 1`,
			explicitMID, uid,
		).Scan(&owned).Error
	} else {
		_ = h.db.WithContext(ctx).Raw(
			`SELECT id FROM merchants WHERE user_id = ? AND deleted_at IS NULL ORDER BY created_at ASC LIMIT 1`,
			uid,
		).Scan(&owned).Error
	}
	if owned.ID != uuid.Nil {
		return "merchant:" + owned.ID.String(), "owner", nil
	}

	// 2. Check active merchant_staff membership
	var staff struct {
		MerchantID uuid.UUID `gorm:"column:merchant_id"`
		Role       string    `gorm:"column:role"`
	}
	if explicitMID != uuid.Nil {
		_ = h.db.WithContext(ctx).Raw(`
			SELECT merchant_id, COALESCE(role, 'staff') AS role
			FROM merchant_staff
			WHERE merchant_id = ? AND user_id = ? AND is_active = true
			LIMIT 1
		`, explicitMID, uid).Scan(&staff).Error
	} else {
		_ = h.db.WithContext(ctx).Raw(`
			SELECT merchant_id, COALESCE(role, 'staff') AS role
			FROM merchant_staff
			WHERE user_id = ? AND is_active = true
			ORDER BY created_at ASC LIMIT 1
		`, uid).Scan(&staff).Error
	}
	if staff.MerchantID != uuid.Nil {
		return "merchant:" + staff.MerchantID.String(), strings.ToLower(strings.TrimSpace(staff.Role)), nil
	}

	return "", "", errors.New("no active merchant membership")
}

// RegisterRoutes mounts /api/v1/presence endpoints.
func (h *Hub) RegisterRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	r.Get("/ws", h.HandleWS)
	r.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Post("/heartbeat", h.HandleHeartbeat)
		p.Post("/leave", h.HandleLeave)
		p.Get("/active", h.HandleActive)
	})
}

func (h *Hub) HandleWS(w http.ResponseWriter, r *http.Request) {
	tokenStr := strings.TrimSpace(r.URL.Query().Get("token"))
	if tokenStr == "" {
		authHdr := strings.TrimSpace(r.Header.Get("Authorization"))
		if strings.HasPrefix(strings.ToLower(authHdr), "bearer ") {
			tokenStr = strings.TrimSpace(authHdr[7:])
		}
	}
	uid, role, err := h.parseToken(tokenStr)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	reqScope := r.URL.Query().Get("scope")
	reqMID := r.URL.Query().Get("merchant_id")
	if reqMID == "" {
		reqMID = r.Header.Get("X-Merchant-ID")
	}

	scope, effectiveRole, err := h.resolveScope(r.Context(), uid, role, reqScope, reqMID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	name, _, avatarURL := h.resolveUserProfile(r.Context(), uid, effectiveRole)
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true,
	})
	if err != nil {
		return
	}
	defer conn.Close(websocket.StatusNormalClosure, "closed")

	client := &wsClient{
		userID:    uid,
		scope:     scope,
		name:      name,
		avatarURL: avatarURL,
		role:      effectiveRole,
		conn:      conn,
	}
	h.registerClient(client)
	defer func() {
		if removed := h.unregisterClient(client); removed {
			h.broadcastScope(scope)
		}
	}()

	// Initial presence entry + immediate snapshot broadcast
	h.upsertEntry(PresenceEntry{
		UserID:    uid,
		Name:      name,
		Initials:  computeInitials(name),
		AvatarURL: avatarURL,
		Role:      effectiveRole,
		Scope:     scope,
		RouteKey:  normalizeRouteKey(r.URL.Query().Get("route_key")),
		UpdatedAt: time.Now().Unix(),
	})
	h.broadcastScope(scope)

	for {
		_, data, err := conn.Read(r.Context())
		if err != nil {
			return
		}
		var msg wsIncoming
		if json.Unmarshal(data, &msg) != nil {
			continue
		}
		switch msg.Type {
		case "presence_update", "heartbeat":
			h.upsertEntry(PresenceEntry{
				UserID:      uid,
				Name:        name,
				Initials:    computeInitials(name),
				AvatarURL:   avatarURL,
				Role:        effectiveRole,
				Scope:       scope,
				RouteKey:    msg.RouteKey,
				SubTab:      msg.SubTab,
				EntityID:    msg.EntityID,
				EntityLabel: msg.EntityLabel,
				UpdatedAt:   time.Now().Unix(),
			})
			h.broadcastScope(scope)
		case "leave":
			h.removeEntry(scope, uid)
			h.broadcastScope(scope)
			return
		}
	}
}

func (h *Hub) HandleHeartbeat(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	role := strings.ToLower(strings.TrimSpace(middleware.GetUserRole(r)))
	if uid == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req struct {
		Scope       string `json:"scope"`
		MerchantID  string `json:"merchant_id"`
		RouteKey    string `json:"route_key"`
		SubTab      string `json:"sub_tab"`
		EntityID    string `json:"entity_id"`
		EntityLabel string `json:"entity_label"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	if req.MerchantID == "" {
		req.MerchantID = r.Header.Get("X-Merchant-ID")
	}
	scope, effectiveRole, err := h.resolveScope(r.Context(), uid, role, req.Scope, req.MerchantID)
	if err != nil {
		response.Error(w, http.StatusForbidden, err.Error())
		return
	}
	name, _, avatarURL := h.resolveUserProfile(r.Context(), uid, effectiveRole)
	h.upsertEntry(PresenceEntry{
		UserID:      uid,
		Name:        name,
		Initials:    computeInitials(name),
		AvatarURL:   avatarURL,
		Role:        effectiveRole,
		Scope:       scope,
		RouteKey:    req.RouteKey,
		SubTab:      req.SubTab,
		EntityID:    req.EntityID,
		EntityLabel: req.EntityLabel,
		UpdatedAt:   time.Now().Unix(),
	})
	h.broadcastScope(scope)
	response.Success(w, http.StatusOK, "Presence updated", map[string]any{
		"scope": scope,
		"users": h.ActiveUsers(scope),
	})
}

func (h *Hub) HandleLeave(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	role := strings.ToLower(strings.TrimSpace(middleware.GetUserRole(r)))
	if uid == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req struct {
		Scope      string `json:"scope"`
		MerchantID string `json:"merchant_id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Scope == "" {
		req.Scope = r.URL.Query().Get("scope")
	}
	if req.MerchantID == "" {
		req.MerchantID = r.Header.Get("X-Merchant-ID")
	}
	scope, _, err := h.resolveScope(r.Context(), uid, role, req.Scope, req.MerchantID)
	if err != nil {
		response.Success(w, http.StatusOK, "Left", nil)
		return
	}
	h.removeEntry(scope, uid)
	h.broadcastScope(scope)
	response.Success(w, http.StatusOK, "Presence cleared", nil)
}

func (h *Hub) HandleActive(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	role := strings.ToLower(strings.TrimSpace(middleware.GetUserRole(r)))
	if uid == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	reqScope := r.URL.Query().Get("scope")
	reqMID := r.URL.Query().Get("merchant_id")
	if reqMID == "" {
		reqMID = r.Header.Get("X-Merchant-ID")
	}
	scope, _, err := h.resolveScope(r.Context(), uid, role, reqScope, reqMID)
	if err != nil {
		response.Error(w, http.StatusForbidden, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Active team presence", map[string]any{
		"scope": scope,
		"users": h.ActiveUsers(scope),
	})
}
