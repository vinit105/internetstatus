package logging

import (
	"log/slog"
	"os"
)

func New(level string) *slog.Logger {
	var handlerLevel slog.Level
	if err := handlerLevel.UnmarshalText([]byte(level)); err != nil {
		handlerLevel = slog.LevelInfo
	}
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: handlerLevel})
	return slog.New(handler)
}
