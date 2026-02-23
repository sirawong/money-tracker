package db

import (
	"context"
	"fmt"

	pgxdecimal "github.com/jackc/pgx-shopspring-decimal"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/siraphopw/money-tracker/internal/config"
	"github.com/siraphopw/money-tracker/internal/repository/db"
	"github.com/siraphopw/money-tracker/pkg/logger"
)

// ProvideConnDB creates a pgxpool connection pool with the decimal codec registered.
func ProvideConnDB(cfg config.Config) (*pgxpool.Pool, func(), error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.DBSource)
	if err != nil {
		return nil, nil, fmt.Errorf("parse db config: %w", err)
	}
	poolCfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		pgxdecimal.Register(conn.TypeMap())
		return nil
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), poolCfg)
	if err != nil {
		return nil, nil, fmt.Errorf("connect to database: %w", err)
	}
	if err = pool.Ping(context.Background()); err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("ping database: %w", err)
	}
	logger.Info("database connected")
	return pool, func() { pool.Close() }, nil
}

// ProvideQueries wraps the pool into a sqlc Queries instance.
func ProvideQueries(pool *pgxpool.Pool) *db.Queries {
	return db.New(pool)
}
