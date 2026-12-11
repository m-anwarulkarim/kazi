package notification

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"nhooyr.io/websocket"
)

type NotifClient struct {
	UserID uuid.UUID
	// Role comes from the connection's token and decides which role broadcasts it receives.
	Role string
	Conn *websocket.Conn
}

// roleReceives reports whether a connection with clientRole may get a broadcast meant for target.
// An empty target reaches nobody.
func roleReceives(target, clientRole string) bool {
	switch target {
	case "":
		return false
	case "admin":
		return clientRole == "admin" || clientRole == "super_admin"
	default:
		return clientRole == target
	}
}

// usersWithRole lists the connected users who may receive a broadcast for target.
func (h *NotificationHub) usersWithRole(target string) []uuid.UUID {
	h.mutex.RLock()
	defer h.mutex.RUnlock()
	var out []uuid.UUID
	for userID, clients := range h.userRooms {
		for c := range clients {
			if roleReceives(target, c.Role) {
				out = append(out, userID)
				break
			}
		}
	}
	return out
}

// HasRole reports whether anyone who may receive target's broadcasts is connected here.
func (h *NotificationHub) HasRole(target string) bool {
	return len(h.usersWithRole(target)) > 0
}

// SendToRole delivers data only to the connections whose own token carries the role.
func (h *NotificationHub) SendToRole(target string, data []byte) {
	for _, userID := range h.usersWithRole(target) {
		h.send(userID, data, func(c *NotifClient) bool { return roleReceives(target, c.Role) })
	}
}

type NotifWSMessage struct {
	Type      string          `json:"type"`
	ID        string          `json:"id"`
	NotifType string          `json:"notif_type"`
	Title     string          `json:"title"`
	Body      string          `json:"body"`
	Data      json.RawMessage `json:"data,omitempty"`
	Timestamp int64           `json:"timestamp"`
}

type NotificationHub struct {
	userRooms  map[uuid.UUID]map[*NotifClient]bool
	register   chan *NotifClient
	unregister chan *NotifClient
	mutex      sync.RWMutex
	rdb        *redis.Client
	jwtSecret  string
}

func NewNotificationHub(rdb *redis.Client, jwtSecret string) *NotificationHub {
	h := &NotificationHub{
		userRooms:  make(map[uuid.UUID]map[*NotifClient]bool),
		register:   make(chan *NotifClient),
		unregister: make(chan *NotifClient),
		rdb:        rdb,
		jwtSecret:  jwtSecret,
	}
	go h.run()
	return h
}

func (h *NotificationHub) run() {
	for {
		select {
		case client := <-h.register:
			h.mutex.Lock()
			if h.userRooms[client.UserID] == nil {
				h.userRooms[client.UserID] = make(map[*NotifClient]bool)
			}
			h.userRooms[client.UserID][client] = true
			h.mutex.Unlock()

		case client := <-h.unregister:
			h.mutex.Lock()
			if clients, ok := h.userRooms[client.UserID]; ok {
				delete(clients, client)
				if len(clients) == 0 {
					delete(h.userRooms, client.UserID)
				}
			}
			h.mutex.Unlock()
		}
	}
}

func (h *NotificationHub) SendToUser(userID uuid.UUID, data []byte) {
	h.send(userID, data, func(*NotifClient) bool { return true })
}

func (h *NotificationHub) send(userID uuid.UUID, data []byte, allow func(*NotifClient) bool) {
	h.mutex.RLock()
	var clients []*NotifClient
	for c := range h.userRooms[userID] {
		if allow(c) {
			clients = append(clients, c)
		}
	}
	h.mutex.RUnlock()

	for _, client := range clients {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = client.Conn.Write(ctx, websocket.MessageText, data)
		cancel()
	}
}

func (h *NotificationHub) SendNotifMessage(userID uuid.UUID, msg NotifWSMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}
	h.SendToUser(userID, data)
}

type notifWSClaims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func (h *NotificationHub) authenticateToken(tokenStr string) (uuid.UUID, string, error) {
	if tokenStr == "" {
		return uuid.Nil, "", fmt.Errorf("missing token")
	}

	claims := &notifWSClaims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrTokenSignatureInvalid
		}
		return []byte(h.jwtSecret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || !token.Valid {
		return uuid.Nil, "", fmt.Errorf("invalid token")
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return uuid.Nil, "", fmt.Errorf("invalid user_id in token")
	}

	return userID, claims.Role, nil
}

func (h *NotificationHub) WebSocketHandler(w http.ResponseWriter, r *http.Request) {
	tokenStr := r.URL.Query().Get("token")
	userID, role, err := h.authenticateToken(tokenStr)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	if h.rdb != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 1*time.Second)
		defer cancel()
		isBlacklisted, _ := h.rdb.Exists(ctx, "jwt:blacklist:"+tokenStr).Result()
		if isBlacklisted > 0 {
			http.Error(w, "token revoked", http.StatusUnauthorized)
			return
		}
	}

	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true,
	})
	if err != nil {
		return
	}
	defer c.CloseNow()

	client := &NotifClient{
		UserID: userID,
		Role:   role,
		Conn:   c,
	}

	h.register <- client
	defer func() {
		h.unregister <- client
		c.Close(websocket.StatusNormalClosure, "")
	}()

	// Keep-alive pinger
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			err := c.Ping(ctx)
			cancel()
			if err != nil {
				return
			}
		}
	}()

	// Read loop — client doesn't send meaningful data, but we must drain reads
	for {
		ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
		_, _, err := c.Read(ctx)
		cancel()
		if err != nil {
			break
		}
	}
}

func (h *NotificationHub) RegisterWSRoute(r chi.Router) {
	r.HandleFunc("/ws", h.WebSocketHandler)
}
