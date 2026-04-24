package database

import (
	"context"
	"fmt"

	"github.com/diogor/rest_api_base_go/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool

func Connect() error {
	cfg, err := pgxpool.ParseConfig(config.GetSettings().DatabaseURL)
	if err != nil {
		return fmt.Errorf("failed to parse database URL: %w", err)
	}

	Pool, err = pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := Pool.Ping(context.Background()); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	return nil
}

func Disconnect() {
	if Pool != nil {
		Pool.Close()
	}
}
