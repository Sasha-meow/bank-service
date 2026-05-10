package service

import (
	"bank-service/internal/constant"
	"bank-service/internal/logger"
	"bank-service/internal/model"
	"bank-service/internal/repository"
	"math"
	"time"
)

type CreditService struct {
	creditRepo          *repository.CreditRepository
	paymentScheduleRepo *repository.PaymentScheduleRepository
	accountRepo         *repository.AccountRepository
	notificationService *NotificationService
	centralBankService  *CentralBankService
}

func NewCreditService(
	creditRepo *repository.CreditRepository,
	paymentScheduleRepo *repository.PaymentScheduleRepository,
	accountRepo *repository.AccountRepository,
	notificationService *NotificationService,
	centralBankService *CentralBankService) *CreditService {
	return &CreditService{
		creditRepo:          creditRepo,
		paymentScheduleRepo: paymentScheduleRepo,
		accountRepo:         accountRepo,
		notificationService: notificationService,
		centralBankService:  centralBankService,
	}
}

// CalculateMonthlyPayment рассчитывает аннуитетный платёж
func (creditService *CreditService) calculateMonthlyPayment(amount float64, annualRate float64, termMonths int) float64 {
	monthlyRate := annualRate / 12 / 100

	if monthlyRate == 0 {
		return amount / float64(termMonths)
	}

	// Формула аннуитетного платежа
	// Платёж = Сумма * (месСтавка * (1 + месСтавка)^срок) / ((1 + месСтавка)^срок - 1)
	pow := math.Pow(1+monthlyRate, float64(termMonths))
	payment := amount * (monthlyRate * pow) / (pow - 1)

	return math.Round(payment*100) / 100
}

// GeneratePaymentSchedule генерирует график платежей
func (creditService *CreditService) GeneratePaymentSchedule(creditID int64, amount float64, monthlyPayment float64, annualRate float64, termMonths int, startDate time.Time) ([]*model.PaymentSchedule, error) {
	schedules := make([]*model.PaymentSchedule, termMonths)
	remaining := amount
	monthlyRate := annualRate / 12 / 100

	for i := 0; i < termMonths; i++ {
		// Проценты за месяц
		interest := remaining * monthlyRate
		// Основной долг
		principal := monthlyPayment - interest
		if principal > remaining {
			principal = remaining
		}
		remaining -= principal

		dueDate := startDate.AddDate(0, i+1, 0)

		schedules[i] = &model.PaymentSchedule{
			CreditID:   creditID,
			DueDate:    dueDate,
			Amount:     monthlyPayment,
			PaidAmount: 0,
			Status:     constant.PaymentStatusPending,
		}
	}

	return schedules, nil
}

// CreateCredit оформляет новый кредит
func (creditService *CreditService) CreateCredit(request *model.CreateCreditRequest, userID int64) (*model.Credit, []*model.PaymentSchedule, error) {
	account, err := creditService.accountRepo.GetByIDAndUserID(request.AccountID, userID)
	if err != nil {
		return nil, nil, logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.Account), logger.Account(request.AccountID, userID, ""))
	}
	if account == nil {
		return nil, nil, logger.ErrorBusiness(logger.NotFoundMsg(constant.Account), logger.Account(request.AccountID, userID, ""))
	}

	var rate float64
	centralRate, err := creditService.centralBankService.GetKeyRate()
	if err != nil {
		rate = request.Rate
	} else {
		rate = centralRate
	}

	// Рассчет ежемесячного платежа
	monthlyPayment := creditService.calculateMonthlyPayment(request.Amount, rate, request.TermMonths)

	credit := &model.Credit{
		AccountID:      request.AccountID,
		Amount:         request.Amount,
		Remaining:      request.Amount,
		Rate:           rate,
		TermMonths:     request.TermMonths,
		MonthlyPayment: monthlyPayment,
		Status:         constant.CreditStatusActive,
	}

	if err := creditService.creditRepo.Create(credit); err != nil {
		return nil, nil, logger.ErrorTechnical(err, logger.FailedToCreateMsg(constant.Credit), logger.Credit(request.AccountID, userID, request.Amount))
	}

	// Генерация графика платежей
	schedules, err := creditService.GeneratePaymentSchedule(credit.ID, request.Amount, monthlyPayment, rate, request.TermMonths, time.Now())
	if err != nil {
		return nil, nil, logger.ErrorTechnical(err, "failed to generate "+constant.CreditPaymentSchedule, logger.Credit(request.AccountID, userID, request.Amount))
	}

	if err := creditService.paymentScheduleRepo.CreateBatch(schedules); err != nil {
		return nil, nil, logger.ErrorTechnical(err, logger.FailedToCreateMsg(constant.CreditPaymentSchedule), logger.Credit(request.AccountID, userID, request.Amount))
	}

	go func() {
		_ = creditService.notificationService.SendCreditNotification(userID, credit.Amount, credit.MonthlyPayment, credit.TermMonths)
	}()

	logger.Info(logger.SuccessCreateMsg(constant.Credit), logger.Credit(request.AccountID, userID, request.Amount))

	return credit, schedules, nil
}

// GetCreditWithSchedule возвращает кредит и график платежей
func (creditService *CreditService) GetCreditWithSchedule(creditID, userID int64) (*model.Credit, []*model.PaymentSchedule, error) {
	credit, err := creditService.creditRepo.GetByID(creditID)
	if err != nil {
		return nil, nil, logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.Credit), logger.ID(creditID))
	}
	if credit == nil {
		return nil, nil, logger.ErrorBusiness(logger.NotFoundMsg(constant.Credit), logger.ID(creditID))
	}

	account, err := creditService.accountRepo.GetByIDAndUserID(credit.AccountID, userID)
	if err != nil {
		return nil, nil, logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.Account), logger.ID(credit.AccountID))
	}
	if account == nil {
		return nil, nil, logger.ErrorBusiness(logger.NotFoundMsg(constant.Account), logger.Account(credit.AccountID, userID, ""))
	}

	schedules, err := creditService.paymentScheduleRepo.GetByCreditID(creditID)
	if err != nil {
		return nil, nil, logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.CreditPaymentSchedule), logger.ID(creditID))
	}

	return credit, schedules, nil
}

// GetUserCredits возвращает все кредиты пользователя
func (creditService *CreditService) GetUserCredits(userID int64) ([]*model.Credit, error) {
	accounts, err := creditService.accountRepo.GetByUserID(userID)
	if err != nil {
		return nil, logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.UserAccounts), logger.ID(userID))
	}

	var allCredits []*model.Credit
	for _, account := range accounts {
		credits, err := creditService.creditRepo.GetByAccountID(account.ID)
		if err != nil {
			return nil, logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.Credits), logger.ID(account.ID))
		}
		allCredits = append(allCredits, credits...)
	}

	return allCredits, nil
}
