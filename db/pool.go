package db

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/siraphopw/money-tracker/config"
)

// ProvidePool creates a pgxpool connection pool and returns a cleanup func that closes it.
func ProvidePool(cfg config.Config) (*pgxpool.Pool, func(), error) {
	pool, err := pgxpool.New(context.Background(), cfg.DBSource)
	if err != nil {
		return nil, nil, fmt.Errorf("connect to database: %w", err)
	}
	if err = pool.Ping(context.Background()); err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("ping database: %w", err)
	}
	log.Println("database connected")
	return pool, func() { pool.Close() }, nil
}
