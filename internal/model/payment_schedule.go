package model

import "time"

type PaymentSchedule struct {
	ID         int64      `json:"id"`
	CreditID   int64      `json:"credit_id"`
	DueDate    time.Time  `json:"due_date"`
	Amount     float64    `json:"amount"`
	PaidAmount float64    `json:"paid_amount"`
	Status     string     `json:"status"`
	PaidAt     *time.Time `json:"paid_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}
