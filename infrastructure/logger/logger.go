package logger

import (
	"log/slog"
	"os"
)

func New(level slog.Level) *slog.Logger {
	handler := slog.NewJSONHandler(
		os.Stderr,
		&slog.HandlerOptions{
			Level:     level,
			AddSource: true,
		},
	)

	logger := slog.New(handler)

	return logger
}
