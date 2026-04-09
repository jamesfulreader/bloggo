package db

import (
	"database/sql"
	"fmt"

	"github.com/jamesfulreader/bloggo/internal/config"
	_ "github.com/lib/pq"
)

// Open creates a new database connection based on the provided configuration
func Open(cfg *config.Config) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("error opening database: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("error pinging database: %w", err)
	}

	return db, nil
}