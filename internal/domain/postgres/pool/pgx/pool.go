package pgx

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/starfrus/krok/internal/domain/config"
)

type Pool struct {
	*pgxpool.Pool
	opTimeout time.Duration
}

func NewPool(ctx context.Context, cfg config.DataBase) (*Pool, error) {
	dsnURL := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.UserName, cfg.Password),
		Host:   net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Path:   cfg.DBName,
	}
	q := dsnURL.Query()
	q.Set("sslmode", cfg.SSLMode)
	dsnURL.RawQuery = q.Encode()

	pgxcfg, err := pgxpool.ParseConfig(dsnURL.String())
	if err != nil {
		return nil, fmt.Errorf("parse pgxconfig: %w", err)
	}

	// Нужно будет добавить в конфиги
	// pgxcfg.MaxConns = cfg.MaxConns // верхний предел одновременных соединений
	// pgxcfg.MinConns = cfg.MinConns // сколько соединений держать открытыми даже без нагрузки
	// pgxcfg.MaxConnLifetime = cfg.MaxConnLifetime // максимальный возраст соединения
	// pgxcfg.MaxConnIdleTime = cfg.MaxConnIdleTime // через сколько простоя закрывать соединение
	// pgxcfg.HealthCheckPeriod = cfg.HealthCheckPeriod // как часто пул пингует простаивающие соединения и выкидывает мёртвые.

	pool, err := pgxpool.NewWithConfig(ctx, pgxcfg)
	if err != nil {
		return nil, fmt.Errorf("create pgxpool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping pgxpool: %w", err)
	}

	return &Pool{Pool: pool, opTimeout: cfg.Timeout}, nil
}
