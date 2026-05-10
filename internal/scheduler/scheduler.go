package scheduler

import (
	"bank-service/internal/constant"
	"bank-service/internal/logger"
	"bank-service/internal/model"
	"bank-service/internal/repository"
	"bank-service/internal/service"
	"time"
)

type Scheduler struct {
	paymentScheduleRepo *repository.PaymentScheduleRepository
	creditRepo          *repository.CreditRepository
	accountRepo         *repository.AccountRepository
	transactionService  *service.TransactionService
	notificationService *service.NotificationService
}

func NewScheduler(
	paymentScheduleRepo *repository.PaymentScheduleRepository,
	creditRepo *repository.CreditRepository,
	accountRepo *repository.AccountRepository,
	transactionService *service.TransactionService,
	notificationService *service.NotificationService,
) *Scheduler {
	return &Scheduler{
		paymentScheduleRepo: paymentScheduleRepo,
		creditRepo:          creditRepo,
		accountRepo:         accountRepo,
		transactionService:  transactionService,
		notificationService: notificationService,
	}
}

const penaltyPercent = 0.10 // штраф +10%

// Start стартует работу шедулера в горутине
func (scheduler *Scheduler) Start() {
	go func() {
		time.Sleep(1 * time.Minute)
		scheduler.ProcessOverduePayments()
	}()

	ticker := time.NewTicker(12 * time.Hour)
	go func() {
		for range ticker.C {
			scheduler.ProcessOverduePayments()
		}
	}()
}

// ProcessOverduePayments ищет просроченные платежи и запускает процесс выплаты
func (scheduler *Scheduler) ProcessOverduePayments() {
	overduePayments, err := scheduler.paymentScheduleRepo.GetOverduePending()
	if err != nil {
		logger.LogErrorTechnical(err, logger.FailedToGetMsg(constant.OverduePayments), nil)
		return
	}

	if len(overduePayments) == 0 {
		logger.Info(logger.NotFoundMsg(constant.OverduePayments), nil)
		return
	}

	for _, overduePayment := range overduePayments {
		scheduler.processOverduePayment(overduePayment)
	}
}

// processOverduePayment процесс сбора дани по просроченным кредитным выплатам
func (scheduler *Scheduler) processOverduePayment(payment *model.PaymentSchedule) {
	credit, err := scheduler.creditRepo.GetByID(payment.CreditID)
	if err != nil || credit == nil {
		logger.LogErrorTechnical(err, logger.FailedToGetMsg(constant.Credit), logger.ID(payment.CreditID))
		return
	}

	account, err := scheduler.accountRepo.GetByID(credit.AccountID)
	if err != nil || account == nil {
		logger.LogErrorTechnical(err, logger.FailedToGetMsg(constant.Account), logger.ID(credit.AccountID))
		return
	}

	userID := account.UserID

	if account.Balance >= payment.Amount {
		err := scheduler.transactionService.CreditPayment(credit.AccountID, payment.ID, payment.Amount, userID)
		if err != nil {
			logger.LogErrorTechnical(err, "Failed to credit payment", logger.ID(payment.ID))
			return
		}

		if err := scheduler.paymentScheduleRepo.UpdatePayment(payment.ID, payment.Amount, constant.PaymentStatusPaid); err != nil {
			logger.LogErrorTechnical(err, "Failed to update payment", logger.ID(payment.ID))
		}

		if err := scheduler.checkAndUpdateCreditStatus(credit.ID); err != nil {
			logger.LogErrorTechnical(err, "Failed to update credit status", logger.ID(credit.ID))
		}
	} else {
		penalty := payment.Amount * penaltyPercent
		newAmount := penalty + payment.Amount

		if err := scheduler.paymentScheduleRepo.MarkAsOverdue(payment.ID, newAmount); err != nil {
			logger.LogErrorTechnical(err, "Failed to mark payment as overdue", logger.ID(payment.ID))
			return
		}

		if err := scheduler.creditRepo.IncreaseRemaining(payment.CreditID, penalty); err != nil {
			logger.LogErrorTechnical(err, "Failed to increase remaining", logger.ID(payment.ID))
			return
		}

		go func() {
			_ = scheduler.notificationService.SendOverdueNotification(userID, payment.ID, payment.Amount, penalty)
		}()
	}
}

// checkAndUpdateCreditStatus проверяет статус кредита и при необходимости обновляет его
func (scheduler *Scheduler) checkAndUpdateCreditStatus(creditID int64) error {
	schedules, err := scheduler.paymentScheduleRepo.GetByCreditID(creditID)
	if err != nil {
		return err
	}

	allPaid := true
	for _, payment := range schedules {
		if payment.Status != constant.PaymentStatusPaid {
			allPaid = false
			break
		}
	}

	if allPaid {
		if err := scheduler.creditRepo.UpdateStatus(creditID, constant.CreditStatusPaid); err != nil {
			return err
		}
		logger.Info("Credit fully paid, status updated to 'paid'", logger.ID(creditID))
	}

	return nil
}
