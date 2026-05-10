package service

import (
	"bank-service/internal/constant"
	"bank-service/internal/logger"
	"bank-service/internal/model"
	"bank-service/internal/repository"
	"fmt"
	"math/rand"
	"time"
)

type AccountService struct {
	accountRepo         *repository.AccountRepository
	notificationService *NotificationService
}

func NewAccountService(accountRepo *repository.AccountRepository, notificationService *NotificationService) *AccountService {
	return &AccountService{
		accountRepo:         accountRepo,
		notificationService: notificationService,
	}
}

// generateAccountNumber генерирует номер счета
func generateAccountNumber() string {
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
	return fmt.Sprintf("40817%015d", rnd.Int63n(1000000000000000))
}

// CreateAccount создает счет, отправляя уведомление об успешном создании
func (accountService *AccountService) CreateAccount(userID int64) (*model.Account, error) {
	account := &model.Account{
		UserID:        userID,
		AccountNumber: generateAccountNumber(),
		Balance:       constant.DefaultBalance,
		Currency:      constant.Currency,
	}

	if err := accountService.accountRepo.Create(account); err != nil {
		return nil, logger.ErrorTechnical(err, logger.FailedToCreateMsg(constant.Account), logger.Account(0, userID, account.AccountNumber))
	}

	go func() {
		_ = accountService.notificationService.SendAccountNotification(userID, account.ID)
	}()

	logger.Info(logger.SuccessCreateMsg(constant.Account), logger.Account(account.ID, userID, account.AccountNumber))

	return account, nil
}

// GetAccountByID возвращает счет пользователя
func (accountService *AccountService) GetAccountByID(accountID, userID int64) (*model.Account, error) {
	account, err := accountService.accountRepo.GetByIDAndUserID(accountID, userID)
	if err != nil {
		return nil, logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.Account), logger.Account(accountID, userID, ""))
	}
	if account == nil {
		return nil, logger.ErrorBusiness(logger.NotFoundMsg(constant.Account), logger.Account(accountID, userID, ""))
	}

	return account, nil
}

// GetUserAccounts возвращает список счетов пользователя
func (accountService *AccountService) GetUserAccounts(userID int64) ([]*model.Account, error) {
	accounts, err := accountService.accountRepo.GetByUserID(userID)
	if err != nil {
		return nil, logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.UserAccounts), logger.UserID(userID))
	}

	return accounts, nil
}
