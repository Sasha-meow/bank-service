package service

import (
	"bank-service/internal/constant"
	"bank-service/internal/logger"
	"bank-service/internal/model"
	"bank-service/internal/repository"
	"math"
	"time"
)

type AnalyticsService struct {
	transactionRepo     *repository.TransactionRepository
	creditRepo          *repository.CreditRepository
	accountRepo         *repository.AccountRepository
	paymentScheduleRepo *repository.PaymentScheduleRepository
}

func NewAnalyticsService(
	transactionRepo *repository.TransactionRepository,
	creditRepo *repository.CreditRepository,
	accountRepo *repository.AccountRepository,
	paymentScheduleRepo *repository.PaymentScheduleRepository,
) *AnalyticsService {
	return &AnalyticsService{
		transactionRepo:     transactionRepo,
		creditRepo:          creditRepo,
		accountRepo:         accountRepo,
		paymentScheduleRepo: paymentScheduleRepo,
	}
}

type transactionDirection string

const (
	DirectionOutgoing transactionDirection = "outgoing" // расход (деньги уходят)
	DirectionIncoming transactionDirection = "incoming" // доход (деньги приходят)
)

// getTransactionsSummary общий метод построения статистики транзакций пользователя
func (analyticsService *AnalyticsService) getTransactionsSummary(userID int64, year, month int, direction transactionDirection) (float64, []*model.Transaction, error) {
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	endDate := startDate.AddDate(0, 1, 0).Add(-time.Nanosecond)

	accounts, err := analyticsService.accountRepo.GetByUserID(userID)
	if err != nil {
		return 0, nil, err
	}

	var total float64
	var result []*model.Transaction

	for _, account := range accounts {
		transactions, err := analyticsService.transactionRepo.GetByAccountID(account.ID)
		if err != nil {
			continue
		}

		for _, tx := range transactions {
			if tx.CreatedAt.Before(startDate) || tx.CreatedAt.After(endDate) {
				continue
			}

			var isMatch bool
			var isTransferToOwn bool

			switch direction {
			case DirectionOutgoing:
				if tx.FromAccountID != nil && *tx.FromAccountID == account.ID {
					isMatch = true
					// Исключаем переводы между своими счетами
					if tx.ToAccountID != nil {
						for _, acc := range accounts {
							if acc.ID == *tx.ToAccountID {
								isTransferToOwn = true
								break
							}
						}
					}
				}
			case DirectionIncoming:
				if tx.ToAccountID != nil && *tx.ToAccountID == account.ID {
					isMatch = true
					// Исключаем переводы между своими счетами
					if tx.FromAccountID != nil {
						for _, acc := range accounts {
							if acc.ID == *tx.FromAccountID {
								isTransferToOwn = true
								break
							}
						}
					}
				}
			}

			if !isMatch || isTransferToOwn {
				continue
			}

			total += tx.Amount
			result = append(result, tx)
		}
	}

	return total, result, nil
}

// GetExpenses возвращает расходы за месяц
func (analyticsService *AnalyticsService) GetExpenses(userID int64, year, month int) (*model.ExpensesResponse, error) {
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	endDate := startDate.AddDate(0, 1, 0).Add(-time.Nanosecond)

	totalExpenses, expensesTransactions, err := analyticsService.getTransactionsSummary(userID, year, month, DirectionOutgoing)
	if err != nil {
		return nil, logger.ErrorTechnical(err, logger.FailedToGetMsg("expenses"), logger.UserID(userID))
	}

	return &model.ExpensesResponse{
		Period: model.Period{
			StartDate: startDate,
			EndDate:   endDate,
		},
		TotalAmount:  totalExpenses,
		Transactions: expensesTransactions,
	}, nil
}

// GetIncome возвращает доходы за месяц
func (analyticsService *AnalyticsService) GetIncome(userID int64, year, month int) (*model.IncomeResponse, error) {
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	endDate := startDate.AddDate(0, 1, 0).Add(-time.Nanosecond)

	totalIncome, incomeTransactions, err := analyticsService.getTransactionsSummary(userID, year, month, DirectionIncoming)
	if err != nil {
		return nil, logger.ErrorTechnical(err, logger.FailedToGetMsg("incomes"), logger.UserID(userID))
	}

	return &model.IncomeResponse{
		Period: model.Period{
			StartDate: startDate,
			EndDate:   endDate,
		},
		TotalAmount:  totalIncome,
		Transactions: incomeTransactions,
	}, nil
}

// GetCreditLoad возвращает кредитную нагрузку
func (analyticsService *AnalyticsService) GetCreditLoad(userID int64) (*model.CreditLoadResponse, error) {
	accounts, err := analyticsService.accountRepo.GetByUserID(userID)
	if err != nil {
		return nil, logger.ErrorTechnical(err, logger.FailedToGetMsg("credit load"), logger.UserID(userID))
	}

	var totalMonthly float64
	var creditSummaries []*model.CreditSummary

	for _, account := range accounts {
		credits, err := analyticsService.creditRepo.GetByAccountID(account.ID)
		if err != nil {
			continue
		}

		for _, credit := range credits {
			if credit.Status == constant.CreditStatusActive {
				totalMonthly += credit.MonthlyPayment
				creditSummaries = append(creditSummaries, &model.CreditSummary{
					CreditID:       credit.ID,
					AccountID:      credit.AccountID,
					Amount:         credit.Amount,
					Remaining:      credit.Remaining,
					MonthlyPayment: credit.MonthlyPayment,
					Status:         credit.Status,
				})
			}
		}
	}

	return &model.CreditLoadResponse{
		TotalMonthlyPayment: totalMonthly,
		Credits:             creditSummaries,
	}, nil
}

// GetBalanceForecast прогноз баланса на N дней
func (analyticsService *AnalyticsService) GetBalanceForecast(accountID, userID int64, days int) (*model.ForecastResponse, error) {
	account, err := analyticsService.accountRepo.GetByIDAndUserID(accountID, userID)
	if err != nil {
		return nil, logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.Account), logger.UserID(userID))
	}
	if account == nil {
		return nil, logger.ErrorBusiness(logger.NotFoundMsg(constant.Account), logger.UserID(userID))
	}

	// Получает будущие платежи по кредитам
	credits, err := analyticsService.creditRepo.GetByAccountID(accountID)
	if err != nil {
		return nil, logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.Credits), logger.UserID(userID))
	}

	// Собирает все будущие платежи из графиков
	futurePayments := make(map[string]float64) // date -> сумма платежей в этот день

	for _, credit := range credits {
		schedules, err := analyticsService.paymentScheduleRepo.GetByCreditID(credit.ID)
		if err != nil {
			continue
		}

		for _, schedule := range schedules {
			// Только будущие непогашенные платежи
			if schedule.DueDate.After(time.Now()) && schedule.Status == constant.PaymentStatusPending {
				dateKey := schedule.DueDate.Format("2006-01-02")
				futurePayments[dateKey] += schedule.Amount
			}
		}
	}

	// Построение прогноза
	startDate := time.Now()
	endDate := startDate.AddDate(0, 0, days)

	dailyBalances := make([]model.DailyBalance, days)
	currentBalance := account.Balance

	for i := 0; i < days; i++ {
		currentDate := startDate.AddDate(0, 0, i+1)
		dateKey := currentDate.Format("2006-01-02")

		if payment, exists := futurePayments[dateKey]; exists {
			currentBalance -= payment
			if currentBalance < 0 {
				currentBalance = 0 // баланс не может быть отрицательным
			}
		}

		dailyBalances[i] = model.DailyBalance{
			Date:    dateKey,
			Balance: math.Round(currentBalance*100) / 100,
		}
	}

	return &model.ForecastResponse{
		AccountID:     accountID,
		StartDate:     startDate,
		EndDate:       endDate,
		StartBalance:  account.Balance,
		DailyBalances: dailyBalances,
	}, nil
}
