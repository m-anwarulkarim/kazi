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
	Conn   *websocket.Conn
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
	h.mutex.RLock()
	clientsMap := h.userRooms[userID]
	var clients []*NotifClient
	if len(clientsMap) > 0 {
		clients = make([]*NotifClient, 0, len(clientsMap))
		for c := range clientsMap {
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

func (h *NotificationHub) authenticateToken(tokenStr string) (uuid.UUID, error) {
	if tokenStr == "" {
		return uuid.Nil, fmt.Errorf("missing token")
	}

	claims := &notifWSClaims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		return []byte(h.jwtSecret), nil
	})
	if err != nil || !token.Valid {
		return uuid.Nil, fmt.Errorf("invalid token")
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid user_id in token")
	}

	return userID, nil
}

func (h *NotificationHub) WebSocketHandler(w http.ResponseWriter, r *http.Request) {
	tokenStr := r.URL.Query().Get("token")
	userID, err := h.authenticateToken(tokenStr)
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
