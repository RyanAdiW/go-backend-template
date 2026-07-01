package logger

import (
	"log/slog"
	"os"
	"strings"
)

func New(environment string) *slog.Logger {
	level := slog.LevelInfo
	if strings.EqualFold(environment, "development") || strings.EqualFold(environment, "local") {
		level = slog.LevelDebug
	}

	options := &slog.HandlerOptions{Level: level}
	if strings.EqualFold(environment, "production") {
		return slog.New(slog.NewJSONHandler(os.Stdout, options))
	}

	return slog.New(slog.NewTextHandler(os.Stdout, options))
}
