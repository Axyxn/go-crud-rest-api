package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Holds the connection pool used by the application.
var db *pgxpool.Pool

// Establishes a connection pool with PostgreSQL.
func connectDB() error {
	// Reads the database connection string from an environment variable.
	connectionString := os.Getenv("DATABASE_URL")

	if connectionString == "" {
		return fmt.Errorf("DATABASE_URL environment variable is not set")
	}

	config, err := pgxpool.ParseConfig(connectionString)
	if err != nil {
		return fmt.Errorf("unable to parse database configuration: %w", err)
	}

	// Creates the connection pool.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err = pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return fmt.Errorf("unable to connect to database: %w", err)
	}

	// Verifies that PostgreSQL is reachable.
	if err := db.Ping(ctx); err != nil {
		db.Close()
		return fmt.Errorf("unable to ping database: %w", err)
	}

	fmt.Println("Connected to PostgreSQL successfully!")

	return nil
}
