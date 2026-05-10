package repository

import (
	"bank-service/internal/model"
	"bank-service/internal/util"
	"database/sql"
	"errors"
	"fmt"
)

type AccountRepository struct {
	db *sql.DB
}

func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

// Create создает счет
func (repo *AccountRepository) Create(account *model.Account) error {
	query := `INSERT INTO accounts (user_id, account_number, balance, currency) VALUES ($1, $2, $3, $4) RETURNING id, created_at`

	err := repo.db.QueryRow(query, account.UserID, account.AccountNumber, account.Balance, account.Currency).Scan(&account.ID, &account.CreatedAt)
	if err != nil {
		return fmt.Errorf("error creating account: %w", err)
	}

	return nil
}

// GetByIDAndUserID получает счет по id и userID (основной запрос для юзеров, для проверки принадлежности счета к юзеру)
func (repo *AccountRepository) GetByIDAndUserID(id, userID int64) (*model.Account, error) {
	query := `SELECT id, user_id, account_number, balance, currency, created_at FROM accounts WHERE id = $1 AND user_id = $2`

	var account model.Account
	err := repo.db.QueryRow(query, id, userID).Scan(&account.ID, &account.UserID,
		&account.AccountNumber,
		&account.Balance,
		&account.Currency,
		&account.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("error getting account: %w", err)
	}

	return &account, nil
}

// GetByID получает счет по id (для технических операций)
func (repo *AccountRepository) GetByID(id int64) (*model.Account, error) {
	query := `SELECT id, user_id, account_number, balance, currency, created_at FROM accounts WHERE id = $1`

	var account model.Account
	err := repo.db.QueryRow(query, id).Scan(&account.ID, &account.UserID,
		&account.AccountNumber,
		&account.Balance,
		&account.Currency,
		&account.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("error getting account: %w", err)
	}

	return &account, nil
}

// GetByUserID получает список счетов юзера
func (repo *AccountRepository) GetByUserID(userID int64) ([]*model.Account, error) {
	query := `SELECT id, user_id, account_number, balance, currency, created_at FROM accounts WHERE user_id = $1 ORDER BY id`

	rows, err := repo.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("error getting accounts: %w", err)
	}
	defer rows.Close()
	var accounts []*model.Account
	for rows.Next() {
		var account model.Account
		err := rows.Scan(
			&account.ID,
			&account.UserID,
			&account.AccountNumber,
			&account.Balance,
			&account.Currency,
			&account.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning account: %w", err)
		}
		accounts = append(accounts, &account)
	}

	return accounts, nil
}

// UpdateBalanceInTx обновляет баланс счета через транзакцию
func (repo *AccountRepository) UpdateBalanceInTx(tx *sql.Tx, id int64, newBalance float64) error {
	query := `UPDATE accounts SET balance = $1 WHERE id = $2`

	result, err := tx.Exec(query, newBalance, id)
	if err != nil {
		return fmt.Errorf("error updating balance: %w", err)
	}

	return util.CheckRowsAffected(result, "no account has been updated")
}
