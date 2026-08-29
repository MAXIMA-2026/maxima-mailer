package models

import (
	"time"

	"mailer-api/internal/config"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MahasiswaUser struct {
	ID       string `gorm:"primaryKey;type:uuid"`
	NIM      string `gorm:"uniqueIndex;not null;type:varchar(255)"`
	Email    string `gorm:"uniqueIndex;not null;type:varchar(255)"`
	Name     string `gorm:"not null;type:varchar(255)"`
	Angkatan int    `gorm:"not null"`
	Prodi    string `gorm:"not null;type:varchar(255)"`
	Whatsapp string `gorm:"not null;type:varchar(255)"`
	LineID   string `gorm:"column:lineId;not null;type:varchar(255)"`
	Password string `gorm:"not null;type:varchar(255)"`

	CreatedAt time.Time `gorm:"column:createdAt;not null"`
	UpdatedAt time.Time `gorm:"column:updatedAt;not null"`
}

// function to ovveride the default table name
func (MahasiswaUser) TableName() string {
	return "mahasiswa_users"
}

func (m *MahasiswaUser) BeforeCreate(tx *gorm.DB) error {
	if m.ID == "" {
		m.ID = uuid.New().String()
	}
	return nil
}

// CRUD

func CreateMahasiswaUser(u *MahasiswaUser) error {
	return config.DB.Create(u).Error
}

func GetMahasiswaUserByID(id string) (*MahasiswaUser, error) {
	var u MahasiswaUser
	result := config.DB.First(&u, "id = ?", id)
	return &u, result.Error
}

func GetMahasiswaUserByEmail(email string) (*MahasiswaUser, error) {
	var u MahasiswaUser
	result := config.DB.Where("email = ?", email).First(&u)
	return &u, result.Error
}

func GetAllMahasiswaUsers() ([]MahasiswaUser, error) {
	var users []MahasiswaUser
	result := config.DB.Find(&users)
	return users, result.Error
}

// GetMahasiswaUsersByStateID returns every mahasiswa who has a
// StateRegistration row for the given stateID (i.e. registered/checked
// in for that specific state/session).
func GetMahasiswaUsersByStateID(stateID int) ([]MahasiswaUser, error) {
	var users []MahasiswaUser
	result := config.DB.
		Joins("JOIN statesregistrations sr ON sr.\"mahasiswaUserId\" = mahasiswa_users.id").
		Where("sr.\"stateId\" = ?", stateID).
		Find(&users)
	return users, result.Error
}

func UpdateMahasiswaUser(id string, updates map[string]any) error {
	return config.DB.Model(&MahasiswaUser{}).
		Where("id = ?", id).
		Updates(updates).Error
}

func DeleteMahasiswaUser(id string) error {
	return config.DB.Where("id = ?", id).Delete(&MahasiswaUser{}).Error
}
