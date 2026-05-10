package constant

const (
	// Статусы платежей
	PaymentStatusPending = "pending"
	PaymentStatusPaid    = "paid"
	PaymentStatusOverdue = "overdue"

	// Статусы кредитов
	CreditStatusActive  = "active"
	CreditStatusPaid    = "paid"
	CreditStatusOverdue = "overdue"

	// Статусы транзакций
	TransactionStatusCompleted = "completed"
	TransactionStatusPending   = "pending"
	TransactionStatusFailed    = "failed"
)
