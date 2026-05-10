package database

import (
	"bank-service/internal/logger"
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

// Connect подключается к БД
func Connect(connectionString string) (*sql.DB, error) {
	db, err := sql.Open("postgres", connectionString)

	if err != nil {
		return nil, fmt.Errorf("error connecting to database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("error pinging database: %w", err)
	}

	logger.Info("Successfully connected to database", nil)

	return db, nil
}
