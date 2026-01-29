package utils

import (
	"log/slog"
	"os"
)

var Log *slog.Logger

func init() {
	// Ensure logs directory exists
	if _, err := os.Stat("logs"); os.IsNotExist(err) {
		_ = os.Mkdir("logs", 0755)
	}

	logFile, err := os.OpenFile("logs/app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		// fallback to stdout if file can't be opened
		var handler slog.Handler
		if os.Getenv("ENVIRONMENT") == "production" {
			handler = slog.NewJSONHandler(os.Stdout, nil)
		} else {
			handler = slog.NewTextHandler(os.Stdout, nil)
		}
		Log = slog.New(handler)
		return
	}

	var handler slog.Handler
	if os.Getenv("ENVIRONMENT") == "production" {
		handler = slog.NewJSONHandler(logFile, nil)
	} else {
		handler = slog.NewTextHandler(logFile, nil)
	}
	Log = slog.New(handler)
}
