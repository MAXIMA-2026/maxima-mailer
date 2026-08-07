package models

import (
	"mailer-api/internal/config"
	"time"
)

type PanitiaUser struct {
	ID         		string     `gorm:"primaryKey;type:uuid"`
	NIM        		string     `gorm:"column:nim;uniqueIndex;not null"`
	Name       		string     `gorm:"column:name;not null"`
	Email      		string     `gorm:"column:email;uniqueIndex;not null"`
	Password   		string     `gorm:"column:password;not null"`
	Divisi     		string     `gorm:"column:divisi;not null"`
	IsVerified 		bool       `gorm:"column:isVerified;not null"`
	AcceptedAt 		*time.Time `gorm:"column:acceptedAt"`
	CreatedAt  		time.Time
	UpdatedAt  		time.Time
	ReferralCode 	string 		`gorm:"column:referralCode"`
}

// Override table name
func (PanitiaUser) TableName() string {
	return "panitia_users"
}

// Get by ID
func GetPanitiaUserByID(id string) (*PanitiaUser, error) {
	var u PanitiaUser
	result := config.DB.First(&u, "id = ?", id)
	return &u, result.Error
}

// Get by Email
func GetPanitiaUserByEmail(email string) (*PanitiaUser, error) {
	var u PanitiaUser
	result := config.DB.Where("email = ?", email).First(&u)
	return &u, result.Error
}

// Get by NIM
func GetPanitiaUserByNIM(nim string) (*PanitiaUser, error) {
	var u PanitiaUser
	result := config.DB.Where("nim = ?", nim).First(&u)
	return &u, result.Error
}

// Get all users
func GetAllPanitiaUsers() ([]PanitiaUser, error) {
	var users []PanitiaUser
	result := config.DB.Find(&users)
	return users, result.Error
}
