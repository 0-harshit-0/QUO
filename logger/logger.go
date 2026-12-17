package logger

import (
	"log/slog"
	"os"
	"path/filepath"
)

// Log is the exported global logger instance
var Log *slog.Logger

// Init initializes the global logger and returns the open file so main can close it
func Init(logDir string) (*os.File, error) {
	// Ensure the directory exists before creating the file
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, err
	}

	logPath := filepath.Join(logDir, "app.log")
	file, err := os.Create(logPath)
	if err != nil {
		return nil, err
	}

	handler := slog.NewTextHandler(file, nil)
	Log = slog.New(handler)

	// Optional: also set it as slog's default so you can just call slog.Info() anywhere
	slog.SetDefault(Log)

	return file, nil
}
