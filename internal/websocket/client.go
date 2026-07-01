package websocket

import (
	"context"
	"log/slog"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true }, // TODO: Update for prod!
}

type Client struct {
	hub   *Hub
	conn  *websocket.Conn
	rooms map[string]bool
	mu    sync.Mutex
}

func (h *Hub) UpgradeHandler(w http.ResponseWriter, r *http.Request, userID string, rooms []string) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Error("❌ Error upgrading to WebSocket", "err", err)
		return
	}

	client := h.Register(conn)

	// Auto-join personal user room
	h.JoinRoom(client, "room:user:"+userID)

	// Join additional context groups (e.g., room:group:<id>)
	for _, room := range rooms {
		h.JoinRoom(client, room)
	}

	// Keep the connection open and read incoming client messages
	go client.readPump(r.Context())
}

func (c *Client) readPump(ctx context.Context) {
	defer func() {
		c.hub.Unregister(c)
	}()

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			break
		}

		// When this client sends a message, push it to Redis so ALL clusters hear it.
		// For an echo/chat example, let's say they publish globally or to their current group.
		_ = c.hub.EmitToAll(ctx, message)
	}
}
