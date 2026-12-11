package tracking

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/redis/go-redis/v9"
	"nhooyr.io/websocket"
)

type Client struct {
	UserID  uuid.UUID
	Role    string
	OrderID uuid.UUID
	Conn    *websocket.Conn
}

// WSMessage is the flat wire format sent to frontend clients.
// Fields match frontend TrackingMessage interface exactly.
type WSMessage struct {
	Type       string      `json:"type"`
	OrderID    string      `json:"order_id"`
	Status     string      `json:"status,omitempty"`
	OldStatus  string      `json:"old_status,omitempty"`
	DriverLat  float64     `json:"driver_lat,omitempty"`
	DriverLng  float64     `json:"driver_lng,omitempty"`
	ETASeconds int         `json:"eta_seconds,omitempty"`
	Message    string      `json:"message,omitempty"`
	Timestamp  int64       `json:"timestamp"`
	Data       interface{} `json:"data,omitempty"`
}

type Hub struct {
	orderRooms map[uuid.UUID]map[*Client]bool
	register   chan *Client
	unregister chan *Client
	mutex      sync.RWMutex
	rdb        *redis.Client
	nc         *nats.Conn
	jwtSecret  string
}

func NewHub(rdb *redis.Client, nc *nats.Conn, jwtSecret string) *Hub {
	h := &Hub{
		orderRooms: make(map[uuid.UUID]map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		rdb:        rdb,
		nc:         nc,
		jwtSecret:  jwtSecret,
	}
	go h.run()

	if nc != nil {
		nc.Subscribe("tracking.>", func(msg *nats.Msg) {
			var wsMsg WSMessage
			if json.Unmarshal(msg.Data, &wsMsg) == nil {
				orderID, err := uuid.Parse(wsMsg.OrderID)
				if err == nil {
					h.broadcastLocal(orderID, msg.Data)
				}
			}
		})
	}

	return h
}

func (h *Hub) run() {
	for {
		select {
		case client := <-h.register:
			h.mutex.Lock()
			if h.orderRooms[client.OrderID] == nil {
				h.orderRooms[client.OrderID] = make(map[*Client]bool)
			}
			h.orderRooms[client.OrderID][client] = true
			h.mutex.Unlock()

		case client := <-h.unregister:
			h.mutex.Lock()
			if clients, ok := h.orderRooms[client.OrderID]; ok {
				delete(clients, client)
				if len(clients) == 0 {
					delete(h.orderRooms, client.OrderID)
				}
			}
			h.mutex.Unlock()
		}
	}
}

func (h *Hub) broadcastLocal(orderID uuid.UUID, data []byte) {
	h.mutex.RLock()
	clientsMap := h.orderRooms[orderID]
	var clients []*Client
	if len(clientsMap) > 0 {
		clients = make([]*Client, 0, len(clientsMap))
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

// BroadcastStatusChange sends a flat STATUS_CHANGE message to all clients watching an order.
func (h *Hub) BroadcastStatusChange(orderID uuid.UUID, newStatus, oldStatus string) {
	msg := WSMessage{
		Type:      "STATUS_CHANGE",
		OrderID:   orderID.String(),
		Status:    newStatus,
		OldStatus: oldStatus,
		Timestamp: time.Now().UTC().Unix(),
	}
	h.broadcast(orderID, msg)
}

// BroadcastLocation sends a flat LOCATION_UPDATE message to all clients watching an order.
func (h *Hub) BroadcastLocation(orderID uuid.UUID, lat, lng float64) {
	msg := WSMessage{
		Type:      "LOCATION_UPDATE",
		OrderID:   orderID.String(),
		DriverLat: lat,
		DriverLng: lng,
		Timestamp: time.Now().UTC().Unix(),
	}
	h.broadcast(orderID, msg)
}

// BroadcastOrderEvent sends an arbitrary order-related event to all subscribers of the order.
func (h *Hub) BroadcastOrderEvent(orderID uuid.UUID, eventType, message string, data interface{}) {
	msg := WSMessage{
		Type:      eventType,
		OrderID:   orderID.String(),
		Message:   message,
		Timestamp: time.Now().UTC().Unix(),
		Data:      data,
	}
	h.broadcast(orderID, msg)
}

func (h *Hub) broadcast(orderID uuid.UUID, msg WSMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	if h.nc != nil {
		subject := fmt.Sprintf("tracking.order.%s", orderID.String())
		h.nc.Publish(subject, data)
		return
	}

	h.broadcastLocal(orderID, data)
}

type wsClaims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func (h *Hub) authenticateToken(tokenStr string) (uuid.UUID, string, error) {
	if tokenStr == "" {
		return uuid.Nil, "", fmt.Errorf("missing token")
	}

	claims := &wsClaims{}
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

func (h *Hub) WebSocketHandler(w http.ResponseWriter, r *http.Request) {
	orderIDStr := r.URL.Query().Get("order_id")
	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		http.Error(w, "invalid order_id", http.StatusBadRequest)
		return
	}

	tokenStr := r.URL.Query().Get("token")
	var userID uuid.UUID
	var role string
	if tokenStr != "" {
		var err error
		userID, role, err = h.authenticateToken(tokenStr)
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
	} else {
		// Guest tracking: valid order UUID allows read-only live broadcast updates
		userID = uuid.Nil
		role = "customer"
	}

	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true,
	})
	if err != nil {
		return
	}
	defer c.CloseNow()

	client := &Client{
		UserID:  userID,
		Role:    role,
		OrderID: orderID,
		Conn:    c,
	}

	h.register <- client
	defer func() {
		h.unregister <- client
		c.Close(websocket.StatusNormalClosure, "")
	}()

	for {
		_, data, err := c.Read(r.Context())
		if err != nil {
			break
		}

		if role != "driver" {
			continue
		}

		var payload map[string]interface{}
		if json.Unmarshal(data, &payload) == nil {
			if lat, ok1 := payload["lat"].(float64); ok1 {
				if lng, ok2 := payload["lng"].(float64); ok2 {
					if h.rdb != nil {
						_ = h.rdb.GeoAdd(r.Context(), "drivers:live_locations", &redis.GeoLocation{
							Name:      fmt.Sprintf("order_%s", orderID.String()),
							Longitude: lng,
							Latitude:  lat,
						}).Err()
					}

					h.BroadcastLocation(orderID, lat, lng)
				}
			}
		}
	}
}

func (h *Hub) RegisterRoutes(r chi.Router) {
	r.HandleFunc("/ws", h.WebSocketHandler)
}

func ConnectNATS(natsURL string) (*nats.Conn, error) {
	nc, err := nats.Connect(natsURL,
		nats.RetryOnFailedConnect(true),
		nats.MaxReconnects(60),
		nats.ReconnectWait(2*time.Second),
		nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
			log.Printf("NATS disconnected: %v", err)
		}),
		nats.ReconnectHandler(func(_ *nats.Conn) {
			log.Println("NATS reconnected")
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("nats connect failed: %w", err)
	}

	log.Printf("NATS connected: %s", natsURL)
	return nc, nil
}
