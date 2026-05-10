package repository

import (
	"bank-service/internal/model"
	"bank-service/internal/util"
	"database/sql"
	"fmt"
)

type PaymentScheduleRepository struct {
	db *sql.DB
}

func NewPaymentScheduleRepository(db *sql.DB) *PaymentScheduleRepository {
	return &PaymentScheduleRepository{db: db}
}

// CreateBatch создает список выплат
func (repo *PaymentScheduleRepository) CreateBatch(schedules []*model.PaymentSchedule) error {
	return util.WithTransaction(repo.db, func(tx *sql.Tx) error {
		query := `
		INSERT INTO payment_schedules (credit_id, due_date, amount, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`

		for _, schedule := range schedules {
			err := tx.QueryRow(query, schedule.CreditID, schedule.DueDate, schedule.Amount, schedule.Status).Scan(&schedule.ID, &schedule.CreatedAt)

			if err != nil {
				return fmt.Errorf("error inserting payment schedule: %w", err)
			}
		}

		return nil
	})
}

// GetByCreditID возвращает список выплат по кредиту
func (repo *PaymentScheduleRepository) GetByCreditID(id int64) ([]*model.PaymentSchedule, error) {
	query := `SELECT id, credit_id, due_date, amount, paid_amount, status, paid_at, created_at FROM payment_schedules WHERE credit_id = $1 ORDER BY due_date`

	rows, err := repo.db.Query(query, id)
	if err != nil {
		return nil, fmt.Errorf("error getting payment schedules: %w", err)
	}
	defer rows.Close()
	var schedules []*model.PaymentSchedule
	for rows.Next() {
		var schedule model.PaymentSchedule
		err := rows.Scan(&schedule.ID, &schedule.CreditID, &schedule.DueDate, &schedule.Amount, &schedule.PaidAmount,
			&schedule.Status,
			&schedule.PaidAt,
			&schedule.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning payment schedule: %w", err)
		}
		schedules = append(schedules, &schedule)
	}

	return schedules, nil
}

// UpdatePayment обновляет сумму определенной выплаты
func (repo *PaymentScheduleRepository) UpdatePayment(id int64, paidAmount float64, status string) error {
	query := `UPDATE payment_schedules SET paid_amount = $1, status = $2, paid_at = NOW() WHERE id = $3`

	result, err := repo.db.Exec(query, paidAmount, status, id)
	if err != nil {
		return fmt.Errorf("error updating payment: %w", err)
	}

	return util.CheckRowsAffected(result, "payment schedule not found")
}

// GetOverduePending возвращает все выплаты в статусе
func (repo *PaymentScheduleRepository) GetOverduePending() ([]*model.PaymentSchedule, error) {
	query := `
        SELECT id, credit_id, due_date, amount, paid_amount, status, paid_at, created_at
        FROM payment_schedules
        WHERE due_date < NOW() AND status = 'pending'
    `
	rows, err := repo.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error getting overdue payments: %w", err)
	}
	defer rows.Close()

	var schedules []*model.PaymentSchedule
	for rows.Next() {
		var schedule model.PaymentSchedule
		err := rows.Scan(&schedule.ID, &schedule.CreditID, &schedule.DueDate, &schedule.Amount, &schedule.PaidAmount, &schedule.Status, &schedule.PaidAt, &schedule.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("error scanning overdue payments: %w", err)
		}
		schedules = append(schedules, &schedule)
	}

	return schedules, nil
}

// MarkAsOverdue обновляет статус выплаты на overdue
func (repo *PaymentScheduleRepository) MarkAsOverdue(id int64, newAmount float64) error {
	query := `UPDATE payment_schedules SET status = 'overdue', amount = $1 WHERE id = $2`
	result, err := repo.db.Exec(query, newAmount, id)
	if err != nil {
		return fmt.Errorf("error updating overdue payment: %w", err)
	}

	return util.CheckRowsAffected(result, "payment schedule not found")
}
