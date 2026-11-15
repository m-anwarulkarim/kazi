package tracking

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"
	"nhooyr.io/websocket"
)

type Client struct {
	UserID  uint
	Role    string
	OrderID uint
	Conn    *websocket.Conn
}

type RoomMessage struct {
	OrderID uint        `json:"order_id"`
	Type    string      `json:"type"` // LOCATION_UPDATE, STATUS_CHANGE, KITCHEN_ALERT
	Payload interface{} `json:"payload"`
}

type Hub struct {
	orderRooms map[uint]map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan RoomMessage
	mutex      sync.RWMutex
	rdb        *redis.Client
}

func NewHub(rdb *redis.Client) *Hub {
	h := &Hub{
		orderRooms: make(map[uint]map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan RoomMessage, 100),
		rdb:        rdb,
	}
	go h.run()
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

		case msg := <-h.broadcast:
			h.mutex.RLock()
			clientsMap := h.orderRooms[msg.OrderID]
			var clients []*Client
			if len(clientsMap) > 0 {
				clients = make([]*Client, 0, len(clientsMap))
				for client := range clientsMap {
					clients = append(clients, client)
				}
			}
			h.mutex.RUnlock()

			// Perform network I/O outside the lock to eliminate lock contention
			if len(clients) > 0 {
				data, err := json.Marshal(msg)
				if err == nil {
					for _, client := range clients {
						ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
						_ = client.Conn.Write(ctx, websocket.MessageText, data)
						cancel()
					}
				}
			}
		}
	}
}

// BroadcastToOrder sends a real-time event to all subscribers listening to an order
func (h *Hub) BroadcastToOrder(orderID uint, msgType string, payload interface{}) {
	h.broadcast <- RoomMessage{
		OrderID: orderID,
		Type:    msgType,
		Payload: payload,
	}
}

// WebSocketHandler upgrades connection and streams GPS updates
func (h *Hub) WebSocketHandler(w http.ResponseWriter, r *http.Request) {
	orderIDStr := r.URL.Query().Get("order_id")
	orderID, _ := strconv.ParseUint(orderIDStr, 10, 32)
	role := r.URL.Query().Get("role")

	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true, // Allow frontend CORS
	})
	if err != nil {
		return
	}
	defer c.Close(websocket.StatusInternalError, "closing connection")

	client := &Client{
		Role:    role,
		OrderID: uint(orderID),
		Conn:    c,
	}

	h.register <- client
	defer func() {
		h.unregister <- client
		c.Close(websocket.StatusNormalClosure, "")
	}()

	// Read loop (e.g. Rider streaming GPS coordinates)
	for {
		_, data, err := c.Read(r.Context())
		if err != nil {
			break
		}

		var payload map[string]interface{}
		if json.Unmarshal(data, &payload) == nil {
			// If message has lat & lng, update Redis GEO
			if lat, ok1 := payload["lat"].(float64); ok1 {
				if lng, ok2 := payload["lng"].(float64); ok2 {
					if h.rdb != nil {
						_ = h.rdb.GeoAdd(r.Context(), "riders:live_locations", &redis.GeoLocation{
							Name:      fmt.Sprintf("order_%d", orderID),
							Longitude: lng,
							Latitude:  lat,
						}).Err()
					}

					// Broadcast location update to all listeners in room (Customer & Admin)
					h.BroadcastToOrder(uint(orderID), "LOCATION_UPDATE", map[string]interface{}{
						"lat":       lat,
						"lng":       lng,
						"timestamp": time.Now().UTC().Unix(),
					})
				}
			}
		}
	}
}

func (h *Hub) RegisterRoutes(r chi.Router) {
	r.HandleFunc("/ws", h.WebSocketHandler)
}
