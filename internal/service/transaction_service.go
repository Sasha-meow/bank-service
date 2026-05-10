package service

import (
	"bank-service/internal/constant"
	"bank-service/internal/logger"
	"bank-service/internal/model"
	"bank-service/internal/repository"
	"bank-service/internal/util"
	"database/sql"
	"fmt"
)

type TransactionService struct {
	accountRepo         *repository.AccountRepository
	transactionRepo     *repository.TransactionRepository
	db                  *sql.DB
	notificationService *NotificationService
}

func NewTransactionService(
	accountRepo *repository.AccountRepository,
	transactionRepo *repository.TransactionRepository,
	db *sql.DB,
	notificationService *NotificationService,
) *TransactionService {
	return &TransactionService{
		accountRepo:         accountRepo,
		transactionRepo:     transactionRepo,
		db:                  db,
		notificationService: notificationService,
	}
}

// Transfer осуществляет перевод между счетами
func (transactionService *TransactionService) Transfer(request *model.TransferRequest, userID int64) error {
	// Проверка, что счета принадлежат пользователю
	fromAccount, err := transactionService.accountRepo.GetByIDAndUserID(request.FromAccountID, userID)
	if err != nil {
		return logger.ErrorTechnical(err, logger.FailedToGetMsg("'from' account"), logger.Account(request.FromAccountID, userID, ""))
	}
	if fromAccount == nil {
		return logger.ErrorBusiness(logger.NotFoundMsg("'from' account"), logger.Account(request.FromAccountID, userID, ""))
	}

	toAccount, err := transactionService.accountRepo.GetByIDAndUserID(request.ToAccountID, userID)
	if err != nil {
		return logger.ErrorTechnical(err, logger.FailedToGetMsg("'to' account"), logger.Account(request.ToAccountID, userID, ""))
	}
	if toAccount == nil {
		return logger.ErrorBusiness(logger.NotFoundMsg("'to' account"), logger.Account(request.ToAccountID, userID, ""))
	}

	if fromAccount.Balance < request.Amount {
		return logger.ErrorBusiness("from account balance is low", logger.Transaction(request.FromAccountID, request.ToAccountID, request.Amount))
	}

	err = util.WithTransaction(transactionService.db, func(tx *sql.Tx) error {
		// Обновление баланса
		newFromBalance := fromAccount.Balance - request.Amount
		err = transactionService.accountRepo.UpdateBalanceInTx(tx, request.FromAccountID, newFromBalance)
		if err != nil {
			return err
		}

		newToBalance := toAccount.Balance + request.Amount
		err = transactionService.accountRepo.UpdateBalanceInTx(tx, request.ToAccountID, newToBalance)
		if err != nil {
			return err
		}

		transaction := &model.Transaction{
			FromAccountID: &request.FromAccountID,
			ToAccountID:   &request.ToAccountID,
			Amount:        request.Amount,
			Type:          constant.Transfer,
			Status:        constant.TransactionStatusCompleted,
			Description:   request.Description,
		}
		return transactionService.transactionRepo.CreateInTx(tx, transaction)
	})

	if err != nil {
		return logger.ErrorTechnical(err, logger.FailedToCreateMsg(constant.Transfer), logger.Transaction(request.FromAccountID, request.ToAccountID, request.Amount))
	}

	go func() {
		_ = transactionService.notificationService.SendTransferNotification(userID, request.FromAccountID, request.ToAccountID, request.Amount)
	}()

	logger.Info("transfer completed successfully", logger.Transaction(request.FromAccountID, request.ToAccountID, request.Amount))

	return nil
}

// Deposit пополнение счёта
func (transactionService *TransactionService) Deposit(accountID int64, amount float64, userID int64) error {
	account, err := transactionService.accountRepo.GetByIDAndUserID(accountID, userID)
	if err != nil {
		return logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.Account), logger.Account(accountID, userID, ""))
	}
	if account == nil {
		return logger.ErrorBusiness(logger.NotFoundMsg(constant.Account), logger.Account(accountID, userID, ""))
	}

	err = util.WithTransaction(transactionService.db, func(tx *sql.Tx) error {
		newBalance := account.Balance + amount
		err = transactionService.accountRepo.UpdateBalanceInTx(tx, accountID, newBalance)
		if err != nil {
			return err
		}

		transaction := &model.Transaction{
			ToAccountID: &accountID,
			Amount:      amount,
			Type:        constant.Deposit,
			Status:      constant.TransactionStatusCompleted,
		}

		return transactionService.transactionRepo.CreateInTx(tx, transaction)
	})

	if err != nil {
		return logger.ErrorTechnical(err, logger.FailedToCreateMsg(constant.Deposit), logger.Account(accountID, userID, ""))
	}

	go func() {
		_ = transactionService.notificationService.SendDepositNotification(userID, accountID, amount)
	}()

	logger.Info("deposit completed successfully", logger.Transaction(0, accountID, amount))

	return nil
}

// Withdraw снятие со счёта
func (transactionService *TransactionService) Withdraw(accountID int64, amount float64, userID int64) error {
	account, err := transactionService.accountRepo.GetByIDAndUserID(accountID, userID)
	if err != nil {
		return logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.Account), logger.Account(accountID, userID, ""))
	}
	if account == nil {
		return logger.ErrorBusiness(logger.NotFoundMsg(constant.Account), logger.Account(accountID, userID, ""))
	}

	if account.Balance < amount {
		return logger.ErrorBusiness("account balance is low", logger.Transaction(accountID, 0, amount))
	}

	err = util.WithTransaction(transactionService.db, func(tx *sql.Tx) error {
		newBalance := account.Balance - amount
		err = transactionService.accountRepo.UpdateBalanceInTx(tx, accountID, newBalance)
		if err != nil {
			return err
		}

		transaction := &model.Transaction{
			FromAccountID: &accountID,
			Amount:        amount,
			Type:          constant.Withdrawal,
			Status:        constant.TransactionStatusCompleted,
		}

		return transactionService.transactionRepo.CreateInTx(tx, transaction)
	})

	if err != nil {
		return logger.ErrorTechnical(err, logger.FailedToCreateMsg(constant.Withdrawal), logger.Account(accountID, userID, ""))
	}

	go func() {
		_ = transactionService.notificationService.SendWithdrawNotification(userID, accountID, amount)
	}()

	logger.Info("withdrawal completed successfully", logger.Transaction(accountID, 0, amount))

	return nil
}

// CreditPayment автоплатеж по кредиту
func (transactionService *TransactionService) CreditPayment(accountID, paymentID int64, amount float64, userID int64) error {
	account, err := transactionService.accountRepo.GetByIDAndUserID(accountID, userID)
	if err != nil {
		return logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.Account), logger.Account(accountID, userID, ""))
	}
	if account == nil {
		return logger.ErrorBusiness(logger.NotFoundMsg(constant.Account), logger.Account(accountID, userID, ""))
	}

	if account.Balance < amount {
		return logger.ErrorBusiness("account balance is low", logger.Transaction(accountID, 0, amount))
	}

	err = util.WithTransaction(transactionService.db, func(tx *sql.Tx) error {
		newBalance := account.Balance - amount
		err = transactionService.accountRepo.UpdateBalanceInTx(tx, accountID, newBalance)
		if err != nil {
			return err
		}

		transaction := &model.Transaction{
			FromAccountID: &accountID,
			Amount:        amount,
			Type:          constant.AutoPayment,
			Status:        constant.TransactionStatusCompleted,
			Description:   fmt.Sprintf("Auto credit payment #%d", paymentID),
		}
		err = transactionService.transactionRepo.CreateInTx(tx, transaction)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return logger.ErrorTechnical(err, logger.FailedToCreateMsg(constant.CreditPayment), logger.Account(accountID, userID, ""))
	}

	go func() {
		_ = transactionService.notificationService.SendCreditPaymentNotification(userID, accountID, paymentID, amount)
	}()

	logger.Info("credit payment completed successfully", logger.Transaction(accountID, 0, amount))

	return nil
}

// GetTransactionHistory возвращает историю операций по счёту
func (transactionService *TransactionService) GetTransactionHistory(accountID, userID int64) ([]*model.Transaction, error) {
	account, err := transactionService.accountRepo.GetByIDAndUserID(accountID, userID)
	if err != nil {
		return nil, logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.Account), logger.Account(accountID, userID, ""))
	}
	if account == nil {
		return nil, logger.ErrorBusiness(logger.NotFoundMsg(constant.Account), logger.Account(accountID, userID, ""))
	}

	return transactionService.transactionRepo.GetByAccountID(accountID)
}
