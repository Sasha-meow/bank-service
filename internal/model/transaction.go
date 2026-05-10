package model

import "time"

type Transaction struct {
	ID            int64     `json:"id"`
	FromAccountID *int64    `json:"from_account_id,omitempty"` // может быть nil (пополнение)
	ToAccountID   *int64    `json:"to_account_id,omitempty"`   // может быть nil (списание)
	Amount        float64   `json:"amount"`
	Type          string    `json:"type"`   // transfer, deposit, withdrawal, payment
	Status        string    `json:"status"` // pending, completed, failed
	Description   string    `json:"description"`
	CreatedAt     time.Time `json:"created_at"`
}

type TransferRequest struct {
	FromAccountID int64   `json:"from_account_id" validate:"required,gt=0"`
	ToAccountID   int64   `json:"to_account_id" validate:"required,gt=0"`
	Amount        float64 `json:"amount" validate:"required,gt=0"`
	Description   string  `json:"description,omitempty"`
}

type DepositRequest struct {
	Amount float64 `json:"amount" validate:"required,gt=0"`
}

type WithdrawRequest struct {
	Amount float64 `json:"amount" validate:"required,gt=0"`
}
