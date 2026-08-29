package models

import (
	"mailer-api/internal/config"
	"time"
)

type StateRegistration struct {
	ID              string        `gorm:"primaryKey;type:uuid;column:id"`
	StateID         int           `gorm:"column:stateId;not null"`
	State           State         `gorm:"foreignKey:StateID;references:ID"`
	MahasiswaUserID string        `gorm:"column:mahasiswaUserId;not null"`
	MahasiswaUser   MahasiswaUser `gorm:"foreignKey:MahasiswaUserID;references:ID"`
	QrToken         string        `gorm:"column:qrToken"`
	AbsenAwal       *time.Time    `gorm:"column:absenAwal"`
	AbsenAkhir      *time.Time    `gorm:"column:absenAkhir"`
	Status          string        `gorm:"column:status;not null"`
	CreatedAt       time.Time     `gorm:"column:createdAt"`
	UpdatedAt       time.Time     `gorm:"column:updatedAt"`
}

func (StateRegistration) TableName() string {
	return "statesregistrations"
}

// Look up by the composite key the queue payload carries.
func GetStateRegistrationByUserAndState(mahasiswaUserID string, stateID int) (*StateRegistration, error) {
	var sr StateRegistration
	result := config.DB.
		Preload("State").
		Preload("MahasiswaUser").
		Where("\"mahasiswaUserId\" = ? AND \"stateId\" = ?", mahasiswaUserID, stateID).
		First(&sr)
	if result.Error != nil {
		return &sr, result.Error
	}
	sr.State.normalizeTimezone()
	if sr.AbsenAwal != nil {
		t := sr.AbsenAwal.In(config.WIB)
		sr.AbsenAwal = &t
	}
	if sr.AbsenAkhir != nil {
		t := sr.AbsenAkhir.In(config.WIB)
		sr.AbsenAkhir = &t
	}
	return &sr, nil
}