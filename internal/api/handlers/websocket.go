package handlers

import (
	"net/http"

	"github.com/mide7/chat-tab/internal/websocket"
)

type WebSocketHandler struct {
	Hub *websocket.Hub
}

func NewWebSocketHandler(hub *websocket.Hub) *WebSocketHandler {
	return &WebSocketHandler{Hub: hub}
}

func (s *WebSocketHandler) HandleWS(w http.ResponseWriter, r *http.Request) {
	// 1. Get user metadata from your API's Auth context/middleware
	userID := r.Context().Value("user_id").(string)

	// 2. Get dynamic rooms from query parameters (e.g., /ws?groupId=abc)
	groupID := r.URL.Query().Get("groupId")
	rooms := []string{}
	if groupID != "" {
		rooms = append(rooms, "room:group:"+groupID)
	}

	// 3. Hand over control completely to the websocket engine
	s.Hub.UpgradeHandler(w, r, userID, rooms)
}
