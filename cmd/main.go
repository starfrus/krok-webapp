package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/starfrus/krok/internal/domain/config"
	"github.com/starfrus/krok/internal/domain/logger"
	"github.com/starfrus/krok/internal/domain/postgres/pool/pgx"
)

func main() {
	cfg := config.LoadConfigMust()

	ctx, cancel := signal.NotifyContext(context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	log := logger.NewLoggerMust(cfg.Logger)
	defer log.Close()
	slog.SetDefault(log.Slog())
	// slog.Info("config loaded",
	// 	"server", cfg.Server,
	// 	"database", cfg.DataBase,
	// 	"logger_level", cfg.Logger.Level,
	// 	"logger_folder", cfg.Logger.Folder,
	// )

	pool, err := pgx.NewPool(ctx, cfg.DataBase)
	if err != nil {
		slog.Error("failed to init postgres connection pool", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

}
