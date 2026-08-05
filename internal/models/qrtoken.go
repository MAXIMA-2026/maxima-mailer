package models

import (
	"errors"
	"time"

	"mailer-api/internal/config"

	"gorm.io/gorm"
)

var ErrQrTokenNotFound = errors.New("active qr token not found for ticket")

// TicketQrToken mirrors ticket_qr_tokens (ticketqrtoken.model.ts).
// The Sequelize model uses underscored: false, so Postgres columns are
// camelCase, not snake_case — the column tags below match that exactly.
type TicketQrToken struct {
	ID                string     `gorm:"column:id;primaryKey"`
	TicketInternalID  *string    `gorm:"column:ticketInternalId"`
	TicketExternalID  *string    `gorm:"column:ticketExternalId"`
	TokenHash         string     `gorm:"column:tokenHash"`
	EncryptedToken    string     `gorm:"column:encryptedToken"`
	EncryptionIv      string     `gorm:"column:encryptionIv"`
	EncryptionAuthTag string     `gorm:"column:encryptionAuthTag"`
	RevokedAt         *time.Time `gorm:"column:revokedAt"`
	CreatedAt         time.Time  `gorm:"column:createdAt"`
	UpdatedAt         time.Time  `gorm:"column:updatedAt"`
}

func (TicketQrToken) TableName() string {
	return "ticket_qr_tokens"
}

// GetActiveQrTokenByInternalTicketID mirrors findActiveTicketQrToken()
// with ticketType = "internal" in qr.repo.ts.
func GetActiveQrTokenByInternalTicketID(ticketID string) (*TicketQrToken, error) {
	var token TicketQrToken
	result := config.DB.
		Where(`"ticketInternalId" = ? AND "revokedAt" IS NULL`, ticketID).
		First(&token)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, ErrQrTokenNotFound
		}
		return nil, result.Error
	}
	return &token, nil
}

// GetActiveQrTokenByExternalTicketID mirrors findActiveTicketQrToken()
// with ticketType = "external" in qr.repo.ts.
func GetActiveQrTokenByExternalTicketID(ticketID string) (*TicketQrToken, error) {
	var token TicketQrToken
	result := config.DB.
		Where(`"ticketExternalId" = ? AND "revokedAt" IS NULL`, ticketID).
		First(&token)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, ErrQrTokenNotFound
		}
		return nil, result.Error
	}
	return &token, nil
}