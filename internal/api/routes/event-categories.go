package routes

import (
	"net/http"

	"github.com/mide7/chat-tab/internal/api/handlers"
)

func RegisterEventCategoriesRoutes(h handlers.IHandler) http.Handler {
	eventCatRouter := http.NewServeMux()

	return eventCatRouter
}
