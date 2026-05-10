package service

import (
	"bank-service/internal/constant"
	"bank-service/internal/logger"
	"bank-service/internal/model"
	"bank-service/internal/repository"
	"bank-service/internal/util"
	"fmt"
	"math/rand"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type CardService struct {
	cardRepo            *repository.CardRepository
	accountRepo         *repository.AccountRepository
	pgpManager          *util.PGPManager
	hmacManager         *util.HMACManager
	notificationService *NotificationService
}

func NewCardService(
	cardRepo *repository.CardRepository,
	accountRepo *repository.AccountRepository,
	pgpManager *util.PGPManager,
	hmacManager *util.HMACManager,
	notificationService *NotificationService,
) *CardService {
	return &CardService{
		cardRepo:            cardRepo,
		accountRepo:         accountRepo,
		pgpManager:          pgpManager,
		hmacManager:         hmacManager,
		notificationService: notificationService,
	}
}

// generateExpiry генерирует срок действия карты (MMYY, 3 года от текущей даты)
func generateExpiry() string {
	now := time.Now()
	expiry := now.AddDate(3, 0, 0)
	return fmt.Sprintf("%02d%02d", expiry.Month(), expiry.Year()%100)
}

// generateCVV генерирует случайный CVV (3 цифры)
func generateCVV() string {
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
	return fmt.Sprintf("%03d", rnd.Intn(1000))
}

// CreateCard выпускает новую карту для счёта и отправляет уведомление
func (cardService *CardService) CreateCard(accountID, userID int64) (*model.CardResponse, error) {
	account, err := cardService.accountRepo.GetByIDAndUserID(accountID, userID)
	if err != nil {
		return nil, logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.Account), logger.Account(accountID, userID, ""))
	}
	if account == nil {
		return nil, logger.ErrorBusiness(logger.NotFoundMsg(constant.Account), logger.Account(accountID, userID, ""))
	}

	cardNumber := util.GenerateCardNumber()
	expiry := generateExpiry()
	cvv := generateCVV()

	encryptedNumber, err := cardService.pgpManager.Encrypt(cardNumber)
	if err != nil {
		return nil, logger.ErrorTechnical(err, "failed to encrypt card", nil)
	}

	encryptedExpiry, err := cardService.pgpManager.Encrypt(expiry)
	if err != nil {
		return nil, logger.ErrorTechnical(err, "failed to encrypt expiry", nil)
	}

	numberHMAC := cardService.hmacManager.Generate(encryptedNumber)
	expiryHMAC := cardService.hmacManager.Generate(encryptedExpiry)

	cvvHashBytes, err := bcrypt.GenerateFromPassword([]byte(cvv), bcrypt.DefaultCost)
	if err != nil {
		return nil, logger.ErrorTechnical(err, "failed to encrypt cvv", nil)
	}

	cardLast4 := cardNumber[len(cardNumber)-4:]

	card := &model.Card{
		AccountID:           accountID,
		CardLast4:           cardLast4,
		CardNumberEncrypted: encryptedNumber,
		CardNumberHMAC:      numberHMAC,
		CardExpiryEncrypted: encryptedExpiry,
		CardExpiryHMAC:      expiryHMAC,
		CVVHash:             string(cvvHashBytes),
		IsActive:            true,
	}

	if err := cardService.cardRepo.Create(card); err != nil {
		return nil, logger.ErrorTechnical(err, logger.FailedToCreateMsg(constant.Card), nil)
	}

	go func() {
		_ = cardService.notificationService.SendCardNotification(userID, cardLast4, accountID)
	}()

	logger.Info(logger.SuccessCreateMsg(constant.Card), logger.Card(card.ID, accountID, userID, card.CardLast4))

	return &model.CardResponse{
		ID:        card.ID,
		CardLast4: card.CardLast4,
		IsActive:  card.IsActive,
	}, nil
}

// GetUserCards возвращает все карты пользователя
func (cardService *CardService) GetUserCards(userID int64) ([]*model.CardResponse, error) {
	cards, err := cardService.cardRepo.GetByUserID(userID)
	if err != nil {
		return nil, logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.Cards), logger.UserID(userID))
	}

	responses := make([]*model.CardResponse, len(cards))
	for i, card := range cards {
		responses[i] = &model.CardResponse{
			ID:        card.ID,
			CardLast4: card.CardLast4,
			IsActive:  card.IsActive,
		}
	}

	return responses, nil
}

// GetCard возвращает карту с расшифрованными данными (для владельца)
func (cardService *CardService) GetCard(cardID, userID int64) (*model.Card, string, string, error) {
	cards, err := cardService.cardRepo.GetByUserID(userID)
	if err != nil {
		return nil, "", "", logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.Card), logger.UserID(userID))
	}

	var card *model.Card
	for _, c := range cards {
		if c.ID == cardID {
			card = c
			break
		}
	}
	if card == nil {
		return nil, "", "", logger.ErrorBusiness(logger.NotFoundMsg(constant.Card), logger.ID(cardID))
	}

	// Проверка HMAC
	if !cardService.hmacManager.Verify(card.CardNumberEncrypted, card.CardNumberHMAC) {
		return nil, "", "", logger.ErrorBusiness("card number integrity check failed", logger.ID(cardID))
	}
	if !cardService.hmacManager.Verify(card.CardExpiryEncrypted, card.CardExpiryHMAC) {
		return nil, "", "", logger.ErrorBusiness("card expiry integrity check failed", logger.ID(cardID))
	}

	// Расшифровка
	cardNumber, err := cardService.pgpManager.Decrypt(card.CardNumberEncrypted)
	if err != nil {
		return nil, "", "", logger.ErrorTechnical(err, "failed to decrypt card number", nil)
	}

	expiry, err := cardService.pgpManager.Decrypt(card.CardExpiryEncrypted)
	if err != nil {
		return nil, "", "", logger.ErrorTechnical(err, "failed to decrypt card expiry", nil)
	}

	return card, cardNumber, expiry, nil
}

// BlockCard блокирует карту
func (cardService *CardService) BlockCard(cardID int64) error {
	card, err := cardService.cardRepo.GetByID(cardID)
	if err != nil {
		return logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.Card), logger.ID(cardID))
	}
	if card == nil {
		return logger.ErrorBusiness(logger.NotFoundMsg(constant.Card), logger.ID(cardID))
	}

	if !card.IsActive {
		return logger.ErrorBusiness("card is already blocked", logger.ID(cardID))
	}

	if err := cardService.cardRepo.UpdateStatus(cardID, false); err != nil {
		return logger.ErrorTechnical(err, "failed to block card", logger.ID(cardID))
	}

	logger.Info("card blocked", logger.ID(cardID))
	return nil
}

// UnblockCard разблокирует карту
func (cardService *CardService) UnblockCard(cardID int64) error {
	card, err := cardService.cardRepo.GetByID(cardID)
	if err != nil {
		return logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.Card), logger.ID(cardID))
	}
	if card == nil {
		return logger.ErrorBusiness(logger.NotFoundMsg(constant.Card), logger.ID(cardID))
	}

	if card.IsActive {
		return logger.ErrorBusiness("card is already unblocked", logger.ID(cardID))
	}

	if err := cardService.cardRepo.UpdateStatus(cardID, true); err != nil {
		return logger.ErrorTechnical(err, "failed to unblock card", logger.ID(cardID))
	}

	logger.Info("card unblocked", logger.ID(cardID))
	return nil
}
