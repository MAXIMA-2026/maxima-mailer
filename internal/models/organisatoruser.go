package models

import (
	"time"
	"mailer-api/internal/config"
)

type OrganisatorUser struct {
	ID            string `gorm:"primaryKey;type:uuid"`

	NIM           string `gorm:"column:nim;uniqueIndex;not null"`
	Name          string `gorm:"column:name;not null"`

	OrganisasiID  int `gorm:"column:organisasiId;not null"`

	Organisasi    Organisasi `gorm:"foreignKey:OrganisasiID"`

	Email         string `gorm:"column:email;uniqueIndex;not null"`

	IsVerified    bool `gorm:"column:isVerified;not null"`

	AcceptedAt    *time.Time `gorm:"column:acceptedAt"`

	Password      string `gorm:"column:password;not null"`

	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (OrganisatorUser) TableName() string {
	return "organisator_users"
}

// Get by ID
func GetOrganisatorUserByID(id string) (*OrganisatorUser, error) {
	var u OrganisatorUser
	result := config.DB.First(&u, "id = ?", id)
	return &u, result.Error
}

// Get by Email
func GetOrganisatorUserByEmail(email string) (*OrganisatorUser, error) {
	var u OrganisatorUser
	result := config.DB.Where("email = ?", email).First(&u)
	return &u, result.Error
}

// Get by NIM
func GetOrganisatorUserByNIM(nim string) (*OrganisatorUser, error) {
	var u OrganisatorUser
	result := config.DB.Where("nim = ?", nim).First(&u)
	return &u, result.Error
}

// Get all users
func GetAllOrganisatorUsers() ([]OrganisatorUser, error) {
	var users []OrganisatorUser
	result := config.DB.Find(&users)
	return users, result.Error
}

// Get user with organization
func GetOrganisatorUserWithOrganisasi(id string) (*OrganisatorUser, error) {
	var u OrganisatorUser
	result := config.DB.Preload("Organisasi").
		First(&u, "id = ?", id)
	return &u, result.Error
}

