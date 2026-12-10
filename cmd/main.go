package main

import (
	"log/slog"

	 "github.com/starfrus/krok/internal/domain/config"
	 "github.com/starfrus/krok/internal/domain/logger"
)

func main() {
	cfg := config.LoadConfigMust()
	log := logger.NewLoggerMust(cfg.Logger)
	defer log.Close()
	slog.SetDefault(log.Slog())
	slog.Info("config loaded",
		"server", cfg.Server,
		"database", cfg.DataBase,
		"logger_level", cfg.Logger.Level,
		"logger_folder", cfg.Logger.Folder,
	)
}
