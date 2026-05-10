package repository

import (
	"bank-service/internal/model"
	"bank-service/internal/util"
	"database/sql"
	"errors"
	"fmt"
)

type CreditRepository struct {
	db *sql.DB
}

func NewCreditRepository(db *sql.DB) *CreditRepository {
	return &CreditRepository{db}
}

// Create создат кредит
func (repo *CreditRepository) Create(credit *model.Credit) error {
	query := `INSERT INTO credits (account_id, amount, remaining, rate, term_months, monthly_payment, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, issued_at`

	err := repo.db.QueryRow(query,
		credit.AccountID,
		credit.Amount,
		credit.Remaining,
		credit.Rate,
		credit.TermMonths,
		credit.MonthlyPayment,
		credit.Status,
	).Scan(&credit.ID, &credit.IssuedAt)

	if err != nil {
		return fmt.Errorf("error creating credit: %w", err)
	}

	return nil
}

// GetByID возвращает кредит по id
func (repo *CreditRepository) GetByID(id int64) (*model.Credit, error) {
	query := `SELECT id, account_id, amount, remaining, rate, term_months, monthly_payment, status, issued_at FROM credits WHERE id = $1`

	var credit model.Credit
	err := repo.db.QueryRow(query, id).Scan(
		&credit.ID,
		&credit.AccountID,
		&credit.Amount,
		&credit.Remaining,
		&credit.Rate,
		&credit.TermMonths,
		&credit.MonthlyPayment,
		&credit.Status,
		&credit.IssuedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("error getting credit: %w", err)
	}

	return &credit, nil
}

// GetByAccountID возвращает список кредитов по счету
func (repo *CreditRepository) GetByAccountID(id int64) ([]*model.Credit, error) {
	query := `SELECT id, account_id, amount, remaining, rate, term_months, monthly_payment, status, issued_at FROM credits WHERE account_id = $1 ORDER BY id`

	rows, err := repo.db.Query(query, id)
	if err != nil {
		return nil, fmt.Errorf("error getting credits: %w", err)
	}
	defer rows.Close()

	var credits []*model.Credit
	for rows.Next() {
		var credit model.Credit
		err := rows.Scan(
			&credit.ID,
			&credit.AccountID,
			&credit.Amount,
			&credit.Remaining,
			&credit.Rate,
			&credit.TermMonths,
			&credit.MonthlyPayment,
			&credit.Status,
			&credit.IssuedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting credit: %w", err)
		}
		credits = append(credits, &credit)
	}

	return credits, nil
}

// IncreaseRemaining увеличивает remaining кредита на переданную сумму
func (repo *CreditRepository) IncreaseRemaining(id int64, amount float64) error {
	query := `UPDATE credits SET remaining = remaining + $1 WHERE id = $2`

	result, err := repo.db.Exec(query, amount, id)
	if err != nil {
		return fmt.Errorf("error updating remaining: %w", err)
	}

	return util.CheckRowsAffected(result, "no credit has been updated")
}

// UpdateStatus обновляет статус кредита (нужен для шедулера)
func (repo *CreditRepository) UpdateStatus(id int64, status string) error {
	query := `UPDATE credits SET status = $1 WHERE id = $2`

	result, err := repo.db.Exec(query, status, id)
	if err != nil {
		return fmt.Errorf("error updating credit status: %w", err)
	}

	return util.CheckRowsAffected(result, "no credit has been updated")
}
