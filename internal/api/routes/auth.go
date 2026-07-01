package routes

import (
	"net/http"

	"github.com/mide7/chat-tab/internal/api/handlers"
)

func RegisterAuthRoutes(h handlers.IHandler) http.Handler {
	authRouter := http.NewServeMux()

	authRouter.HandleFunc("POST /verify-new-email", h.VerifyNewEmailHandler)
	authRouter.HandleFunc("POST /register", h.RegisterHandler)
	authRouter.HandleFunc("POST /login", h.LoginHandler)

	return authRouter
}
