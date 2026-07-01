package routes

import (
	"net/http"

	"github.com/mide7/chat-tab/internal/api/handlers"
)

func RegisterUsersRoutes(h handlers.IHandler) http.Handler {
	userRouter := http.NewServeMux()

	// userRouter.HandleFunc("GET /", h.GetAllUsersHandler)
	// userRouter.HandleFunc("GET /:id", h.GetUserHandler)

	return userRouter
}
