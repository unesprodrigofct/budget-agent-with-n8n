package shared

import (
	"log/slog"
	"os"
)

// Logger is a global logger instance
var Logger *slog.Logger

// InitLogger initializes the global logger
func InitLogger(logLevel string) {
	Logger = NewLogger(logLevel)
}

// NewLogger creates a structured logger
func NewLogger(logLevel string) *slog.Logger {
	level := slog.LevelInfo
	switch logLevel {
	case "debug":
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}

	opts := &slog.HandlerOptions{
		Level: level,
	}

	handler := slog.NewJSONHandler(os.Stdout, opts)
	return slog.New(handler)
}

// LogRequest logs a request
func LogRequest(method, path string, statusCode int, duration float64) {
	slog.Info("HTTP request", 
		slog.String("method", method),
		slog.String("path", path),
		slog.Int("status", statusCode),
		slog.Float64("duration_ms", duration),
	)
}

// LogError logs an error
func LogError(msg string, err error, extra ...interface{}) {
	args := append([]interface{}{"error", err}, extra...)
	slog.Error(msg, args...)
}
