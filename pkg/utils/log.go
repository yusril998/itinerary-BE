package utils

import (
	"fmt"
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
		Log = slog.New(slog.NewTextHandler(os.Stdout, nil))
		return
	}
	Log = slog.New(slog.NewTextHandler(logFile, nil))
}

func Info(msg string, args ...any) {
	Log.Info(msg, args...)
	fmt.Println(msg)
}

func Error(msg string, args ...any) {
	Log.Error(msg, args...)
	fmt.Printf("ERROR: "+msg+"\n", args...)
}
