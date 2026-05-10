package service

import (
	"bank-service/internal/config"
	"crypto/tls"
	"fmt"

	"github.com/go-mail/mail/v2"
)

type EmailService struct {
	host     string
	port     int
	user     string
	password string
	from     string
}

func NewEmailService(config *config.SMTPConfig) *EmailService {
	return &EmailService{
		host:     config.SMTPHost,
		port:     config.SMTPPort,
		user:     config.SMTPUser,
		password: config.SMTPPassword,
		from:     config.SMTPFrom,
	}
}

// createDialer создает канал связи
func (emailService *EmailService) createDialer() *mail.Dialer {
	dialer := mail.NewDialer(emailService.host, emailService.port, emailService.user, emailService.password)
	dialer.TLSConfig = &tls.Config{
		ServerName:         emailService.host,
		InsecureSkipVerify: false,
	}

	return dialer
}

// createMessage собирает сообщение
func (emailService *EmailService) createMessage(to, subject, body string) *mail.Message {
	message := mail.NewMessage()
	message.SetHeader("From", emailService.from)
	message.SetHeader("To", to)
	message.SetHeader("Subject", subject)
	message.SetBody("text/html", body)

	return message
}

// Send отправляет переданное сообщение по переданному адресу
func (emailService *EmailService) Send(to, subject, body string) error {
	message := emailService.createMessage(to, subject, body)
	dialer := emailService.createDialer()

	if err := dialer.DialAndSend(message); err != nil {
		return fmt.Errorf("email sending failed")
	}

	return nil
}
