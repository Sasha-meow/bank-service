package repository

import (
	"bank-service/internal/model"
	"database/sql"
	"fmt"
)

type TransactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

// CreateInTx создает запись о транзакции в переданной транзакции БД
func (repo *TransactionRepository) CreateInTx(tx *sql.Tx, transaction *model.Transaction) error {
	query := `
		INSERT INTO transactions (from_account_id, to_account_id, amount, type, status, description)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`

	err := tx.QueryRow(query,
		transaction.FromAccountID,
		transaction.ToAccountID,
		transaction.Amount,
		transaction.Type,
		transaction.Status,
		transaction.Description,
	).Scan(&transaction.ID, &transaction.CreatedAt)

	if err != nil {
		return fmt.Errorf("error creating transaction: %w", err)
	}

	return nil
}

// GetByAccountID возвращает список транзакций счета
func (repo *TransactionRepository) GetByAccountID(accountID int64) ([]*model.Transaction, error) {
	query := `
		SELECT id, from_account_id, to_account_id, amount, type, status, description, created_at
		FROM transactions
		WHERE from_account_id = $1 OR to_account_id = $1
		ORDER BY created_at DESC
		LIMIT 100
	`
	rows, err := repo.db.Query(query, accountID)
	if err != nil {
		return nil, fmt.Errorf("error getting transactions: %w", err)
	}
	defer rows.Close()
	var transactions []*model.Transaction
	for rows.Next() {
		var transaction model.Transaction
		err := rows.Scan(
			&transaction.ID,
			&transaction.FromAccountID,
			&transaction.ToAccountID,
			&transaction.Amount,
			&transaction.Type,
			&transaction.Status,
			&transaction.Description,
			&transaction.CreatedAt)

		if err != nil {
			return nil, fmt.Errorf("error getting transactions: %w", err)
		}
		transactions = append(transactions, &transaction)
	}

	return transactions, nil
}
