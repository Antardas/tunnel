package database

import (
	"context"
	"errors"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect() (*pgxpool.Pool, error) {
	dbUrl := os.Getenv("DATABASE_URL")

	if dbUrl == "" {
		return nil, errors.New("DATABASE_URL is not set")
	}
	

	pool, err := pgxpool.New(context.Background(), dbUrl)

	if err != nil {
		return nil, err
	}

	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}
