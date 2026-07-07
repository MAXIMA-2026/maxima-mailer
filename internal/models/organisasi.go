package models

import (
	"time"
	"mailer-api/internal/config"
)

type Organisasi struct {
	ID               int                `gorm:"primaryKey;autoIncrement"`
	NamaOrganisasi   string             `gorm:"column:namaOrganisasi;uniqueIndex;not null"`
	OrganisatorUsers []OrganisatorUser  `gorm:"foreignKey:OrganisasiID"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

// Override table name
func (Organisasi) TableName() string {
	return "organisasi"
}

// Get by ID
func GetOrganisasiByID(id int) (*Organisasi, error) {
	var o Organisasi
	result := config.DB.First(&o, "id = ?", id)
	return &o, result.Error
}

// Get by namaOrganisasi
func GetOrganisasiByNama(nama string) (*Organisasi, error) {
	var o Organisasi
	result := config.DB.Where("namaOrganisasi = ?", nama).First(&o)
	return &o, result.Error
}

// Get all organisasi
func GetAllOrganisasi() ([]Organisasi, error) {
	var organisasi []Organisasi
	result := config.DB.Find(&organisasi)
	return organisasi, result.Error
}

// Get organisasi with its organisator users
func GetOrganisasiWithUsers(id int) (*Organisasi, error) {
	var o Organisasi
	result := config.DB.Preload("OrganisatorUsers").
		First(&o, "id = ?", id)
	return &o, result.Error
}
