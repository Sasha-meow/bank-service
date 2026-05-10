package service

import (
	"bank-service/internal/constant"
	"bank-service/internal/logger"
	"bank-service/internal/model"
	"fmt"
)

type NotificationService struct {
	emailService *EmailService
	userService  *UserService
}

func NewNotificationService(emailService *EmailService, userService *UserService) *NotificationService {
	return &NotificationService{
		emailService: emailService,
		userService:  userService,
	}
}

// SendWelcomeNotification отправляет сообщение об успешной регистрации
func (notificationService *NotificationService) SendWelcomeNotification(user *model.User) error {
	subject := "Добро пожаловать в Meow Bank Service!"
	body := fmt.Sprintf(`
        <h1>Добро пожаловать в Meow Bank Service!</h1>
        <p>Уважаемый(ая) <strong>%s</strong>,</p>
        <p>Ваш аккаунт успешно создан.</p>
		<small>Это автоматическое уведомление</small>
    `, user.Username)

	err := notificationService.emailService.Send(user.Email, subject, body)
	if err != nil {
		return logger.ErrorTechnical(err, "error sending welcome notification", logger.User(user.ID, user.Username, user.Username))
	}

	return nil
}

// SendTransferNotification отправляет сообщение об успешном переводе
func (notificationService *NotificationService) SendTransferNotification(userID, fromAccountID, toAccountID int64, amount float64) error {
	email, err := notificationService.userService.GetUserEmail(userID)
	if err != nil {
		return logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.UserEmail), logger.UserID(userID))
	}

	subject := "Перевод выполнен успешно!"
	body := fmt.Sprintf(`
        <h1>Перевод выполнен</h1>
        <p>Со счета: <strong>%d</strong></p>
        <p>На счет: <strong>%d</strong></p>
        <p>Сумма: <strong>%.2f RUB</strong></p>
		<small>Это автоматическое уведомление</small>
    `, fromAccountID, toAccountID, amount)

	err = notificationService.emailService.Send(email, subject, body)
	if err != nil {
		return logger.ErrorTechnical(err, "error sending transfer notification", logger.Email(email))
	}

	return nil
}

// SendDepositNotification отправляет сообщение об успешном пополнении счета
func (notificationService *NotificationService) SendDepositNotification(userID, accountID int64, amount float64) error {
	email, err := notificationService.userService.GetUserEmail(userID)
	if err != nil {
		return logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.UserEmail), logger.UserID(userID))
	}

	subject := "Пополнение выполнено!"
	body := fmt.Sprintf(`
        <h1>Пополнение счета</h1>
        <p>Счет: <strong>%d</strong></p>
        <p>Сумма: <strong>%.2f RUB</strong></p>
		<small>Это автоматическое уведомление</small>
    `, accountID, amount)

	err = notificationService.emailService.Send(email, subject, body)
	if err != nil {
		return logger.ErrorTechnical(err, "error sending deposit notification", logger.Email(email))
	}

	return nil
}

// SendWithdrawNotification отправляет сообщение об успешном снятии со счета
func (notificationService *NotificationService) SendWithdrawNotification(userID, accountID int64, amount float64) error {
	email, err := notificationService.userService.GetUserEmail(userID)
	if err != nil {
		return logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.UserEmail), logger.UserID(userID))
	}

	subject := "Списание выполнено!"
	body := fmt.Sprintf(`
        <h1>Списание со счета</h1>
        <p>Счет: <strong>%d</strong></p>
        <p>Сумма: <strong>%.2f RUB</strong></p>
		<small>Это автоматическое уведомление</small>
    `, accountID, amount)

	err = notificationService.emailService.Send(email, subject, body)
	if err != nil {
		return logger.ErrorTechnical(err, "error sending withdraw notification", logger.Email(email))
	}

	return nil
}

// SendCreditNotification отправляет сообщение об успешном оформлении кредита
func (notificationService *NotificationService) SendCreditNotification(userID int64, amount, monthlyPayment float64, termMonths int) error {
	email, err := notificationService.userService.GetUserEmail(userID)
	if err != nil {
		return logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.UserEmail), logger.UserID(userID))
	}

	subject := "Кредит оформлен!"
	body := fmt.Sprintf(`
        <h1>Кредит оформлен</h1>
        <p>Сумма кредита: <strong>%.2f RUB</strong></p>
        <p>Ежемесячный платеж: <strong>%.2f RUB</strong></p>
        <p>Срок: <strong>%d месяцев</strong></p>
        <small>Это автоматическое уведомление</small>
    `, amount, monthlyPayment, termMonths)

	err = notificationService.emailService.Send(email, subject, body)
	if err != nil {
		return logger.ErrorTechnical(err, "error sending credit notification", logger.Email(email))
	}

	return nil
}

// SendCardNotification отправляет сообщение об успешном открытии карты
func (notificationService *NotificationService) SendCardNotification(userID int64, cardLast4 string, accountID int64) error {
	email, err := notificationService.userService.GetUserEmail(userID)
	if err != nil {
		return logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.UserEmail), logger.UserID(userID))
	}

	subject := "Карта выпущена!"
	body := fmt.Sprintf(`
        <h1>Новая карта выпущена</h1>
        <p>Счет: <strong>%d</strong></p>
        <p>Номер карты: <strong>•••• %s</strong></p>
        <p>Статус: <strong>активна</strong></p>
        <small>Это автоматическое уведомление</small>
    `, accountID, cardLast4)

	err = notificationService.emailService.Send(email, subject, body)
	if err != nil {
		return logger.ErrorTechnical(err, "error sending card notification", logger.Email(email))
	}

	return nil
}

// SendAccountNotification отправляет сообщение об успешном открытии счета
func (notificationService *NotificationService) SendAccountNotification(userID int64, accountID int64) error {
	email, err := notificationService.userService.GetUserEmail(userID)
	if err != nil {
		return logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.UserEmail), logger.UserID(userID))
	}

	subject := "Счет открыт!"
	body := fmt.Sprintf(`
        <h1>Новая счет открыт</h1>
        <p>Номер счета: <strong>%d</strong></p>
        <small>Это автоматическое уведомление</small>
    `, accountID)

	err = notificationService.emailService.Send(email, subject, body)
	if err != nil {
		return logger.ErrorTechnical(err, "error sending account notification", logger.Email(email))
	}

	return nil
}

// SendCreditPaymentNotification отправляет сообщение об успешном автосписании по кредиту
func (notificationService *NotificationService) SendCreditPaymentNotification(userID int64, accountID, paymentID int64, amount float64) error {
	email, err := notificationService.userService.GetUserEmail(userID)
	if err != nil {
		return logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.UserEmail), logger.UserID(userID))
	}

	subject := "Списание по кредиту выполнено!"
	body := fmt.Sprintf(`
        <h1>Списание со счета</h1>
		<p>Счет: <strong>%d</strong></p>
        <p>Платеж: <strong>%d</strong></p>
        <p>Сумма: <strong>%.2f RUB</strong></p>
		<small>Это автоматическое уведомление</small>
    `, accountID, paymentID, amount)

	err = notificationService.emailService.Send(email, subject, body)
	if err != nil {
		return logger.ErrorTechnical(err, "error sending overdue", logger.Email(email))
	}

	return nil
}

// SendOverdueNotification отправляет сообщение о просрочке платежа по кредиту
func (notificationService *NotificationService) SendOverdueNotification(userID int64, paymentID int64, amount float64, penalty float64) error {
	email, err := notificationService.userService.GetUserEmail(userID)
	if err != nil {
		return logger.ErrorTechnical(err, logger.FailedToGetMsg(constant.UserEmail), logger.UserID(userID))
	}

	subject := "Просрочка платежа!"
	body := fmt.Sprintf(`
        <h1>Внимание! Просрочка платежа</h1>
        <p>Платеж #%d просрочен.</p>
        <p>Сумма платежа: <strong>%.2f RUB</strong></p>
        <p>Начислен штраф: <strong>%.2f RUB</strong></p>
        <p>Итого к оплате: <strong>%.2f RUB</strong></p>
        <p>Пожалуйста, пополните баланс для автоматического списания.</p>
        <small>Это автоматическое уведомление</small>
    `, paymentID, amount, penalty, amount+penalty)

	err = notificationService.emailService.Send(email, subject, body)
	if err != nil {
		return logger.ErrorTechnical(err, "error sending overdue", logger.Email(email))
	}

	return nil
}
