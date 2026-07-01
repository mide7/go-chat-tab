package server

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/mide7/chat-tab/internal/api/handlers"
	"github.com/mide7/chat-tab/internal/api/middlewares"
	"github.com/mide7/chat-tab/internal/api/routes"
	"github.com/mide7/chat-tab/internal/ent"
	"github.com/mide7/chat-tab/internal/websocket"
	"github.com/redis/go-redis/v9"
)

type ApiServer struct {
	addr        string
	handler     *handlers.Handler
	server      *http.Server
	dbClient    *ent.Client
	redisClient *redis.Client
	wsHub       *websocket.Hub
}

func NewApiServer(port string, dbClient *ent.Client, redisClient *redis.Client, wsHub *websocket.Hub) *ApiServer {
	return &ApiServer{
		addr:        port,
		handler:     handlers.NewHandler(dbClient),
		dbClient:    dbClient,
		redisClient: redisClient,
		wsHub:       wsHub,
	}
}

func (s *ApiServer) Load() http.Handler {
	router := http.NewServeMux()
	wsHandler := handlers.NewWebSocketHandler(s.wsHub)

	// Map routes
	router.HandleFunc("/ws", wsHandler.HandleWS)

	authRouter := routes.RegisterAuthRoutes(s.handler)
	usersRouter := routes.RegisterUsersRoutes(s.handler)
	eventCategoriesRouter := routes.RegisterEventCategoriesRoutes(s.handler)

	router.Handle("/api/v1/auth/", http.StripPrefix("/api/v1/auth", authRouter))
	router.Handle("/api/v1/users/", http.StripPrefix("/api/v1/users", usersRouter))
	router.Handle("/api/v1/event-categories/", http.StripPrefix("/api/v1/event-categories", eventCategoriesRouter))

	return router

}

func (s *ApiServer) Start(router http.Handler) error {
	addr := s.addr
	if !strings.HasPrefix(addr, ":") {
		addr = ":" + addr
	}

	middlewareStack := middlewares.Chain(
		middlewares.Logging,
		middlewares.JSONResponse)

	s.server = &http.Server{
		Addr:         addr,
		Handler:      middlewareStack(router),
		WriteTimeout: 30 * time.Second,
		ReadTimeout:  10 * time.Second,
		IdleTimeout:  time.Minute,
	}

	return s.server.ListenAndServe()
}

func (s *ApiServer) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	slog.Info("🚨 Initiating graceful shutdown sequence...")
	if s.server != nil {
		slog.Info("Shutting down HTTP server...")
		if err := s.server.Shutdown(ctx); err != nil {
			slog.Info("HTTP server shutdown error", "err", err)
		}
	}

	// if s.wsHub != nil {
	// 	slog.Info("Closing WebSocket connection...")
	// 	if err := s.wsHub.Close(); err != nil {
	// 		slog.Info("WebSocket close error", "err", err)
	// 	}
	// }

	if s.redisClient != nil {
		slog.Info("Closing Redis connection...")
		if err := s.redisClient.Close(); err != nil {
			slog.Info("Redis close error", "err", err)
		}
	}

	// TODO: Add for redis, scheduler, etc.

	if s.dbClient != nil {
		slog.Info("Closing database connection...")
		if err := s.dbClient.Close(); err != nil {
			slog.Info("Database close error", "err", err)
		}
	}

	slog.Info("✅ Graceful shutdown complete")

	return nil
}
