package database

import (
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	// Registers the "pgx" driver so sqlx can talk to Postgres
	_ "github.com/jackc/pgx/v5/stdlib"
)

// Opens the pool and checks that the database really answers
func OpenDatabaseConnectionPool(databaseConnectionString string) (*sqlx.DB, error) {
	databaseConnectionPool, errorOpeningPool := sqlx.Connect("pgx", databaseConnectionString)
	if errorOpeningPool != nil {
		return nil, fmt.Errorf("could not connect to the database: %w", errorOpeningPool)
	}

	// Limits so we never open too many lines to Neon
	databaseConnectionPool.SetMaxOpenConns(10)
	databaseConnectionPool.SetMaxIdleConns(5)
	databaseConnectionPool.SetConnMaxLifetime(30 * time.Minute)

	return databaseConnectionPool, nil
}