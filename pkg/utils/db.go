package utils

import (
	"context"
	"errors"
	"fmt"

	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db"
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InitDB() error {
	cfg := Config

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s",
		cfg.PostgresUser,
		cfg.PostgresPassword,
		cfg.PostgresHost,
		cfg.PostgresPort,
		cfg.PostgresDB,
	)

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return fmt.Errorf("Failed to created postgres pool %w", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		return fmt.Errorf("Failed to ping postgres - %w", err)
	}

	db.Queries = sqlc.New(pool)
	db.Pool = pool

	if db.Queries == nil {
		return errors.New("Database is null!! Initialization logic error...")
	}

	fmt.Println("Postgres connected successfully")
	return nil
}
