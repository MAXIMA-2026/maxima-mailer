package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"mailer-api/internal/config"
)

type ExternalUser struct {
	ID        string         `gorm:"primaryKey;type:uuid"`
	GoogleID  string         `gorm:"column:googleId;uniqueIndex;not null"`
	Name      string         `gorm:"not null"`
	Email     string         `gorm:"uniqueIndex;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (ExternalUser) TableName() string {
	return "external_user"
}

//Generate UUID If generate records
func (u *ExternalUser) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.New().String()
	}
	return nil
}

//CRUD  (Mostly Just Read)
// Get by ID
func GetExternalUserByID(id string) (*ExternalUser, error) {
	var u ExternalUser
	result := config.DB.First(&u, "id = ?", id)
	return &u, result.Error
}

// Get by Email
func GetExternalUserByEmail(email string) (*ExternalUser, error) {
	var u ExternalUser
	result := config.DB.Where("email = ?", email).First(&u)
	return &u, result.Error
}

// Get by Google ID
func GetExternalUserByGoogleID(googleID string) (*ExternalUser, error) {
	var u ExternalUser
	result := config.DB.Where("googleId = ?", googleID).First(&u)
	return &u, result.Error
}

// Get all users
func GetAllExternalUsers() ([]ExternalUser, error) {
	var users []ExternalUser
	result := config.DB.Find(&users)
	return users, result.Error
}