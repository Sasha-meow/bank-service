package model

import "time"

type Credit struct {
	ID             int64     `json:"id"`
	AccountID      int64     `json:"account_id"`
	Amount         float64   `json:"amount"`
	Remaining      float64   `json:"remaining"`
	Rate           float64   `json:"rate"`
	TermMonths     int       `json:"term_months"`
	MonthlyPayment float64   `json:"monthly_payment"`
	Status         string    `json:"status"`
	IssuedAt       time.Time `json:"issued_at"`
}

type CreateCreditRequest struct {
	AccountID  int64   `json:"account_id" validate:"required,gt=0"`
	Amount     float64 `json:"amount" validate:"required,gt=0"`
	Rate       float64 `json:"rate" validate:"required,gt=0"`
	TermMonths int     `json:"term_months" validate:"required,gt=0"`
}

type CreditWithScheduleResponse struct {
	Credit   *Credit            `json:"credit"`
	Schedule []*PaymentSchedule `json:"schedule"`
}
