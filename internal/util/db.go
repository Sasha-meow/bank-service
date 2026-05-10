package util

import (
	"database/sql"
	"errors"
	"fmt"
)

// CheckRowsAffected проверяет, что хотя бы одна строка была затронута запросом
func CheckRowsAffected(result sql.Result, message string) error {
	rowsAffected, err := result.RowsAffected()

	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return errors.New(message)
	}
	return nil
}

// WithTransaction выполняет функцию внутри транзакции БД - автоматически делает Rollback/Commit
func WithTransaction(db *sql.DB, fn func(*sql.Tx) error) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	if err := fn(tx); err != nil {
		return err
	}

	return tx.Commit()
}
