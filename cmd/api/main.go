package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/mide7/chat-tab/internal/api/server"
	"github.com/mide7/chat-tab/internal/config"
	"github.com/mide7/chat-tab/internal/database"
	"github.com/mide7/chat-tab/internal/logger"
	"github.com/mide7/chat-tab/internal/websocket"
	"github.com/redis/go-redis/v9"
)

func main() {
	logger.Setup(config.ENVS.AppEnv)
	addr := fmt.Sprintf(":%s", config.ENVS.Port)

	redisClient := redis.NewClient(&redis.Options{
		Addr:     config.ENVS.Redis.Url,
		Password: config.ENVS.Redis.Password,
		DB:       config.ENVS.Redis.Db,
	})

	dbClient, err := database.Connect(config.ENVS.DatabaseUrl)
	if err != nil {
		slog.Error("❌ Error connecting to database", "err", err)
		os.Exit(1)
	}

	wsHub := websocket.NewHub(redisClient)

	server := server.NewApiServer(addr, dbClient, redisClient, wsHub)
	router := server.Load()

	// Create a channel to listen for OS signals
	stopChan := make(chan os.Signal, 1)
	signal.Notify(stopChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		slog.Info("🚨 Server starting on", "port", addr)
		if err := server.Start(router); err != nil && err != http.ErrServerClosed {
			slog.Error("❌ Error starting server: %v", "err", err)
			os.Exit(1)
		}
	}()

	<-stopChan

	if err := server.Stop(); err != nil {
		slog.Error("❌ Error stopping server: %v", "err", err)
		os.Exit(1)
	}

}
