package models

import (
	"errors"
	"mailer-api/internal/config"
	"time"

	"gorm.io/gorm"
)

type TicketInternal struct {
	ID              string        `gorm:"primaryKey;type:uuid"`
	MahasiswaUserID string        `gorm:"column:mahasiswaUserId;type:uuid;not null"`
	MahasiswaUser   MahasiswaUser `gorm:"foreignKey:MahasiswaUserID"`
	CheckedInAt     *time.Time    `gorm:"column:checkedInAt"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (TicketInternal) TableName() string {
	return "ticket_internal"
}

// Get by ID
func GetTicketInternalByID(id string) (*TicketInternal, error) {
	var t TicketInternal
	result := config.DB.First(&t, "id = ?", id)
	return &t, result.Error
}

// Get tickets by Mahasiswa User ID
func GetTicketInternalByMahasiswaUserID(mahasiswaUserID string) (*TicketInternal, error) {
	var tickets []TicketInternal

	err := config.DB.
		Where("mahasiswaUserId = ?", mahasiswaUserID).
		Limit(2).
		Find(&tickets).Error
	if err != nil {
		return nil, err
	}

	switch len(tickets) {
	case 0:
		return nil, gorm.ErrRecordNotFound
	case 1:
		return &tickets[0], nil
	default:
		return nil, errors.New("multiple tickets found for mahasiswa user")
	}
}

// Get all tickets
func GetAllTicketInternal() ([]TicketInternal, error) {
	var tickets []TicketInternal
	result := config.DB.Find(&tickets)
	return tickets, result.Error
}

// Get ticket with Mahasiswa User
func GetTicketInternalWithMahasiswaUser(id string) (*TicketInternal, error) {
	var t TicketInternal
	result := config.DB.
		Preload("MahasiswaUser").
		First(&t, "id = ?", id)
	return &t, result.Error
}
