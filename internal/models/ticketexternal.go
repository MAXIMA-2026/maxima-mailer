package models

import (
	"mailer-api/internal/config"
	"time"
)

type TicketExternal struct {
	ID             string       `gorm:"primaryKey;type:uuid"`
	ExternalUserID string       `gorm:"column:externalUserId;type:uuid;not null"`
	ExternalUser   ExternalUser `gorm:"foreignKey:ExternalUserID"`
	Name           string       `gorm:"column:name;not null"`
	Email          string       `gorm:"column:email;not null"`
	Whatsapp       string       `gorm:"column:whatsapp;not null"`
	PaidAt         *time.Time   `gorm:"column:paidAt"`
	CheckedInAt    *time.Time   `gorm:"column:checkedInAt"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (TicketExternal) TableName() string {
	return "ticket_external"
}

// Get by ID
func GetTicketExternalByID(id string) (*TicketExternal, error) {
	var t TicketExternal
	result := config.DB.First(&t, "id = ?", id)
	return &t, result.Error
}

// Get by External User ID
func GetTicketExternalByExternalUserID(externalUserID string) ([]TicketExternal, error) {
	var tickets []TicketExternal
	result := config.DB.Where("externalUserId = ?", externalUserID).Find(&tickets)
	return tickets, result.Error
}

// Get by Email
func GetTicketExternalByEmail(email string) ([]TicketExternal, error) {
	var tickets []TicketExternal
	result := config.DB.Where("email = ?", email).Find(&tickets)
	return tickets, result.Error
}

// Get all tickets
func GetAllTicketExternal() ([]TicketExternal, error) {
	var tickets []TicketExternal
	result := config.DB.Find(&tickets)
	return tickets, result.Error
}

// Get ticket with External User
func GetTicketExternalWithUser(id string) (*TicketExternal, error) {
	var t TicketExternal
	result := config.DB.Preload("ExternalUser").
		First(&t, "id = ?", id)
	return &t, result.Error
}
