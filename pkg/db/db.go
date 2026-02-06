package db

import (
	"github.com/CodeChefVIT/devsoc-backend-26/pkg/db/sqlc"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	Queries *sqlc.Queries
	Pool    *pgxpool.Pool
)

func Close() {
	if Pool != nil {
		Pool.Close()
	}
}
