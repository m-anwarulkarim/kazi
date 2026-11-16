package tracking

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"nhooyr.io/websocket"
)

type Client struct {
	UserID  uuid.UUID
	Role    string
	OrderID uuid.UUID
	Conn    *websocket.Conn
}

type RoomMessage struct {
	OrderID uuid.UUID   `json:"order_id"`
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

type Hub struct {
	orderRooms map[uuid.UUID]map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan RoomMessage
	mutex      sync.RWMutex
	rdb        *redis.Client
}

func NewHub(rdb *redis.Client) *Hub {
	h := &Hub{
		orderRooms: make(map[uuid.UUID]map[*Client]bool),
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

func (h *Hub) BroadcastToOrder(orderID uuid.UUID, msgType string, payload interface{}) {
	h.broadcast <- RoomMessage{
		OrderID: orderID,
		Type:    msgType,
		Payload: payload,
	}
}

func (h *Hub) WebSocketHandler(w http.ResponseWriter, r *http.Request) {
	orderIDStr := r.URL.Query().Get("order_id")
	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		http.Error(w, "invalid order_id", http.StatusBadRequest)
		return
	}
	role := r.URL.Query().Get("role")

	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true,
	})
	if err != nil {
		return
	}
	defer c.Close(websocket.StatusInternalError, "closing connection")

	client := &Client{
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

					h.BroadcastToOrder(orderID, "LOCATION_UPDATE", map[string]interface{}{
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
