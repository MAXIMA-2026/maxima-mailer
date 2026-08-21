package models

import (
	"mailer-api/internal/config"
	"time"
)

type State struct {
	ID             int       `gorm:"primaryKey;column:id"`
	OrganisationID int       `gorm:"column:organisationId;not null"`
	StateName      string    `gorm:"column:stateName;not null"`
	LogoUrl        *string   `gorm:"column:logoUrl"`
	ImageUrl       *string   `gorm:"column:imageUrl"`
	Description    *string   `gorm:"column:description"`
	Quota          *int      `gorm:"column:quota"`
	ScheduledAt    time.Time `gorm:"column:scheduledAt;not null"`
	EndsAt         time.Time `gorm:"column:endsAt;not null"`
	Location       string    `gorm:"column:location;not null"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Override table name
func (State) TableName() string {
	return "states"
}

// Get by ID (read-only, no mutations needed on the mailer side)
func GetStateByID(id int) (*State, error) {
	var s State
	result := config.DB.First(&s, "id = ?", id)
	return &s, result.Error
}