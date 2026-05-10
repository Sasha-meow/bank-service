package model

import "time"

type Card struct {
	ID                  int64     `json:"id"`
	AccountID           int64     `json:"account_id"`
	CardLast4           string    `json:"card_last4"`
	CardNumberEncrypted string    `json:"-"`
	CardNumberHMAC      string    `json:"-"`
	CardExpiryEncrypted string    `json:"-"`
	CardExpiryHMAC      string    `json:"-"`
	CVVHash             string    `json:"-"`
	IsActive            bool      `json:"is_active"`
	CreatedAt           time.Time `json:"created_at"`
}

type CreateCardRequest struct {
	AccountID int64 `json:"account_id" validate:"required,gt=0"`
}
type CardResponse struct {
	ID        int64  `json:"id"`
	CardLast4 string `json:"card_last4"`
	IsActive  bool   `json:"is_active"`
}

type CardDetailsResponse struct {
	ID         int64  `json:"id"`
	CardLast4  string `json:"card_last4"`
	CardNumber string `json:"card_number"`
	Expiry     string `json:"expiry"`
	IsActive   bool   `json:"is_active"`
}
