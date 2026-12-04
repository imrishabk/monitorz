package db

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(connStr string) *pgxpool.Pool {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		log.Fatal("failed to create a new database pool", "connection_string=", connStr)
	}
	if err := pool.Ping(ctx); err != nil {
		log.Fatal("failed to ping database after pool creation")
	}
	return pool
}
