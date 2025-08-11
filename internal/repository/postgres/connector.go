package postgres

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"notes-project/internal/config"
	"time"
)

type DBConnector struct {
	Pool *pgxpool.Pool
}

func NewDBConnector(cfg *config.Config) (*DBConnector, error) {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.PostgresUsername, cfg.PostgresPassword, cfg.PostgresEndpoint, cfg.PostgresPort, cfg.PostgresDatabase)
	fmt.Println(dsn)
	serverConfig, err := pgxpool.ParseConfig(dsn)

	pool, err := pgxpool.NewWithConfig(context.Background(), serverConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create pgx pool: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping DB: %w", err)
	}

	return &DBConnector{Pool: pool}, nil
}
