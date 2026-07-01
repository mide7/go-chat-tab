package websocket

import (
	"context"
	"log/slog"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

type Hub struct {
	redisClient *redis.Client
	mu          sync.RWMutex
	rooms       map[string]map[*Client]bool
	allClients  map[*Client]bool
}

func NewHub(rdb *redis.Client) *Hub {
	return &Hub{
		redisClient: rdb,
		rooms:       make(map[string]map[*Client]bool),
		allClients:  make(map[*Client]bool),
	}
}

func (h *Hub) Register(conn *websocket.Conn) *Client {
	c := &Client{
		hub:   h,
		conn:  conn,
		rooms: make(map[string]bool),
	}
	h.mu.Lock()
	h.allClients[c] = true
	h.mu.Unlock()
	return c
}

func (h *Hub) Unregister(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	delete(h.allClients, c)

	c.mu.Lock()
	for roomName := range c.rooms {
		if clients, exists := h.rooms[roomName]; exists {
			delete(clients, c)
			if len(clients) == 0 {
				delete(h.rooms, roomName)
			}
		}
	}
	c.mu.Unlock()
	c.conn.Close()
}

func (h *Hub) JoinRoom(c *Client, roomName string) {
	h.mu.Lock()
	if h.rooms[roomName] == nil {
		h.rooms[roomName] = make(map[*Client]bool)
	}
	h.rooms[roomName][c] = true
	h.mu.Unlock()

	c.mu.Lock()
	c.rooms[roomName] = true
	c.mu.Unlock()
}

func (h *Hub) SubscribeToRedis(ctx context.Context) {
	pubsub := h.redisClient.PSubscribe(ctx, "room:*", "broadcast:all")
	defer pubsub.Close()

	slog.Info("📡 Subscribed globally to Redis 'room:*' and 'broadcast:all'")

	ch := pubsub.Channel()
	for msg := range ch {
		if msg.Channel == "broadcast:all" {
			h.broadcastLocallyToAll([]byte(msg.Payload))
		} else {
			h.broadcastLocallyToRoom(msg.Channel, []byte(msg.Payload))
		}
	}
}

func (h *Hub) broadcastLocallyToRoom(roomName string, message []byte) {
	h.mu.RLock()
	clients, exists := h.rooms[roomName]
	if !exists {
		h.mu.RUnlock()
		return
	}

	clientsCopy := make([]*Client, 0, len(clients))
	for c := range clients {
		clientsCopy = append(clientsCopy, c)
	}
	h.mu.RUnlock()

	for _, c := range clientsCopy {
		_ = c.conn.WriteMessage(websocket.TextMessage, message)
	}
}

func (h *Hub) broadcastLocallyToAll(message []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.allClients {
		_ = c.conn.WriteMessage(websocket.TextMessage, message)
	}
}

func (h *Hub) EmitToRoom(ctx context.Context, roomName string, message []byte) error {
	return h.redisClient.Publish(ctx, roomName, message).Err()
}

func (h *Hub) EmitToAll(ctx context.Context, message []byte) error {
	return h.redisClient.Publish(ctx, "broadcast:all", message).Err()
}
