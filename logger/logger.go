package logger

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/ttahaiyana/phonix/config"
)

type Logger struct {
	Logger *slog.Logger
}

func NewLogger(config *config.Config) (*Logger, error) {
	level, err := parseLevel(config.Logger.LogLevel)
	if err != nil {
		return nil, err
	}

	handler := slog.NewTextHandler(os.Stdout,
		&slog.HandlerOptions{
			Level:     level,
			AddSource: true,
		})

	return &Logger{Logger: slog.New(handler)}, nil
}

func parseLevel(level string) (slog.Level, error) {
	switch strings.ToLower(level) {
	case "error":
		return slog.LevelError, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "info":
		return slog.LevelInfo, nil
	case "debug":
		return slog.LevelDebug, nil
	}

	var l slog.Level
	return l, fmt.Errorf("not valid log level: %s", level)
}
