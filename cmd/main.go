package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/starfrus/krok/internal/core/config"
	"github.com/starfrus/krok/internal/core/logger"
	"github.com/starfrus/krok/internal/core/postgres/pool/pgx"
)

func main() {

	cfg := config.LoadConfigMust()

	rootCtx := context.Background()

	ctx, cancel := signal.NotifyContext(rootCtx,
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	log := logger.NewLoggerMust(cfg.Logger)
	defer log.Close()
	slog.SetDefault(log.Slog())
	slog.Info("config loaded OK")

	pool, err := pgx.NewPool(ctx, cfg.DataBase)
	if err != nil {
		slog.Error("failed to init postgres connection pool", "error", err)
		os.Exit(1)
	}
	slog.Info("postgres connection pool loaded OK")
	defer pool.Close()

	// queries := db.New(pool)

	// newUser, err := queries.CreateUser(rootCtx, db.CreateUserParams{
	// 	Login:        "test-user",
	// 	PasswordHash: "testpas",
	// })
	// if err != nil {
	// 	slog.Error("create user", "error", err)
	// } else {
	// 	fmt.Println(newUser)
	// }

}
