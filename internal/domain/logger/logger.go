package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/starfrus/krok/internal/domain/config"
)

type Logger struct {
	file   *os.File
	logger *slog.Logger
}

func NewLogger(cfg config.Logger) (*Logger, error) {
	logFilePath := ""

	var level slog.Level
	if err := level.UnmarshalText([]byte(strings.ToLower(cfg.Level))); err != nil {
		return nil, fmt.Errorf("invalid log level %q: %w", cfg.Level, err)
	}

	var (
		writer io.Writer = os.Stdout
		file   *os.File
	)

	if cfg.Folder != "" {
		if err := os.MkdirAll(cfg.Folder, 0755); err != nil {
			return nil, fmt.Errorf("create log dir %q: %w", cfg.Folder, err)
		}

		logFilePath = filepath.Join(cfg.Folder, "app.log")

		f, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			return nil, fmt.Errorf("open log file: %w", err)
		}
		file = f
		writer = f
	}

	opts := &slog.HandlerOptions{
		Level:     level,
		AddSource: level == slog.LevelDebug,
	}

	handler := slog.NewJSONHandler(writer, opts)

	logger := slog.New(handler)

	logger.Info("logger initialized",
		"log_level", level.String(),
		"path", logFilePath,
	)

	return &Logger{file: file, logger: logger}, nil
}

func NewLoggerMust(cfg config.Logger) *Logger {
	log, err := NewLogger(cfg)
	if err != nil {
		panic(fmt.Errorf("get logger: %w", err))
	}
	return log
}

func (l *Logger) Slog() *slog.Logger {
	return l.logger
}

func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}
