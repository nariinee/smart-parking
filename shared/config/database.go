package config

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const defaultDatabaseURL = "postgres://parking_user:parking_pass@localhost:5432/smart_parking?sslmode=disable"

func databaseURLFromEnv() string {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return defaultDatabaseURL
	}
	return databaseURL
}

// ConnectDB подключается к PostgreSQL.
func ConnectDB() (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURLFromEnv())
	if err != nil {
		return nil, fmt.Errorf("failed to create database pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	return pool, nil
}
