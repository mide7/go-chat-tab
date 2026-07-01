package logger

import (
	"log/slog"
	"os"
	"strings"
)

// Setup initializes the global slog logger based on the environment.
// env can be "production", "development", or "local"
func Setup(env string) {
	var handler slog.Handler

	// Normalize environment string
	env = strings.ToLower(strings.TrimSpace(env))

	switch env {
	case "production", "prod":
		// Production: Structured JSON, Info level and above
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
	case "development", "dev":
		// Development: Structured JSON, Debug level enabled for deep tracing
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		})
	default:
		// Local/Default: Clean, readable Text handler, Debug level enabled
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		})
	}

	// Build the logger
	logger := slog.New(handler)

	// Set it as the default global logger so you can use slog.Info() anywhere
	slog.SetDefault(logger)
}
