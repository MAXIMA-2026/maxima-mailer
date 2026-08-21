package models

import (
	"mailer-api/internal/config"
	"time"
)

type StateRegistration struct {
	ID              string    `gorm:"primaryKey;type:uuid;column:id"`
	StateID         int       `gorm:"column:stateId;not null"`
	State           State     `gorm:"foreignKey:StateID;references:ID"`
	MahasiswaUserID string    `gorm:"column:mahasiswaUserId;not null"`
	MahasiswaUser   MahasiswaUser `gorm:"foreignKey:MahasiswaUserID;references:ID"`
	QrToken         string    `gorm:"column:qrToken"`
	AbsenAwal       *time.Time `gorm:"column:absenAwal"`
	AbsenAkhir      *time.Time `gorm:"column:absenAkhir"`
	Status          string    `gorm:"column:status;not null"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Override table name — matches the Sequelize model's tableName exactly
func (StateRegistration) TableName() string {
	return "statesregistrations"
}

// Get by ID, with State and MahasiswaUser preloaded — this is the one
// query the mailer needs for the whole "you're registered" email
func GetStateRegistrationByID(id string) (*StateRegistration, error) {
	var sr StateRegistration
	result := config.DB.
		Preload("State").
		Preload("MahasiswaUser").
		First(&sr, "id = ?", id)
	return &sr, result.Error
}