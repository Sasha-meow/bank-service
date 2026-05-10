package model

import "time"

type Period struct {
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}

type ExpensesResponse struct {
	Period       Period         `json:"period"`
	TotalAmount  float64        `json:"total_amount"`
	Transactions []*Transaction `json:"transactions,omitempty"`
}

type IncomeResponse struct {
	Period       Period         `json:"period"`
	TotalAmount  float64        `json:"total_amount"`
	Transactions []*Transaction `json:"transactions,omitempty"`
}

type CreditLoadResponse struct {
	TotalMonthlyPayment float64          `json:"total_monthly_payment"`
	Credits             []*CreditSummary `json:"credits"`
}

type CreditSummary struct {
	CreditID       int64   `json:"credit_id"`
	AccountID      int64   `json:"account_id"`
	Amount         float64 `json:"amount"`
	Remaining      float64 `json:"remaining"`
	MonthlyPayment float64 `json:"monthly_payment"`
	Status         string  `json:"status"`
}

type ForecastResponse struct {
	AccountID     int64          `json:"account_id"`
	StartDate     time.Time      `json:"start_date"`
	EndDate       time.Time      `json:"end_date"`
	StartBalance  float64        `json:"start_balance"`
	DailyBalances []DailyBalance `json:"daily_balances"`
}

type DailyBalance struct {
	Date    string  `json:"date"`
	Balance float64 `json:"balance"`
}
