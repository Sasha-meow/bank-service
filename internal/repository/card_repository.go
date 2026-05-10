package repository

import (
	"bank-service/internal/model"
	"bank-service/internal/util"
	"database/sql"
	"errors"
	"fmt"
)

type CardRepository struct {
	db *sql.DB
}

func NewCardRepository(db *sql.DB) *CardRepository {
	return &CardRepository{db: db}
}

// Create создат карту
func (repo *CardRepository) Create(card *model.Card) error {
	query := `
	INSERT INTO cards (
			account_id, card_last4, 
			card_number_encrypted, card_number_hmac,
			card_expiry_encrypted, card_expiry_hmac,
			cvv_hash, is_active
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at
	`

	err := repo.db.QueryRow(query,
		card.AccountID,
		card.CardLast4,
		card.CardNumberEncrypted,
		card.CardNumberHMAC,
		card.CardExpiryEncrypted,
		card.CardExpiryHMAC,
		card.CVVHash,
		card.IsActive,
	).Scan(&card.ID, &card.CreatedAt)

	if err != nil {
		return fmt.Errorf("error creating card: %w", err)
	}

	return nil
}

// GetByID возвращает карту по ID
func (repo *CardRepository) GetByID(id int64) (*model.Card, error) {
	query := `
        SELECT id, account_id, card_last4,
            card_number_encrypted, card_number_hmac,
            card_expiry_encrypted, card_expiry_hmac,
            cvv_hash, is_active, created_at
        FROM cards
        WHERE id = $1
    `

	var card model.Card
	err := repo.db.QueryRow(query, id).Scan(
		&card.ID,
		&card.AccountID,
		&card.CardLast4,
		&card.CardNumberEncrypted,
		&card.CardNumberHMAC,
		&card.CardExpiryEncrypted,
		&card.CardExpiryHMAC,
		&card.CVVHash,
		&card.IsActive,
		&card.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error getting card: %w", err)
	}

	return &card, nil
}

// GetByUserID возвращает все карты пользователя
func (repo *CardRepository) GetByUserID(userID int64) ([]*model.Card, error) {
	query := `
		SELECT c.id, c.account_id, c.card_last4,
			c.card_number_encrypted, c.card_number_hmac,
			c.card_expiry_encrypted, c.card_expiry_hmac,
			c.cvv_hash, c.is_active, c.created_at
		FROM cards c
		JOIN accounts a ON a.id = c.account_id
		WHERE a.user_id = $1
		ORDER BY c.id
	`

	rows, err := repo.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("error getting user cards: %w", err)
	}
	defer rows.Close()

	var cards []*model.Card
	for rows.Next() {
		var card model.Card
		err := rows.Scan(
			&card.ID,
			&card.AccountID,
			&card.CardLast4,
			&card.CardNumberEncrypted,
			&card.CardNumberHMAC,
			&card.CardExpiryEncrypted,
			&card.CardExpiryHMAC,
			&card.CVVHash,
			&card.IsActive,
			&card.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning card: %w", err)
		}
		cards = append(cards, &card)
	}

	return cards, nil
}

// UpdateStatus обновляет статус карты (активна/заблокирована)
func (repo *CardRepository) UpdateStatus(id int64, isActive bool) error {
	query := `UPDATE cards SET is_active = $1 WHERE id = $2`

	result, err := repo.db.Exec(query, isActive, id)
	if err != nil {
		return fmt.Errorf("error updating card status: %w", err)
	}

	return util.CheckRowsAffected(result, "no card has been updated")
}
