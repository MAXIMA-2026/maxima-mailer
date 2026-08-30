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

func (State) TableName() string {
	return "states"
}

// normalizeTimezone converts the state's timestamps to WIB in-place.
// The DB stores them with a +0700 offset already, but the Go driver may
// hand them back in UTC or server-local time — this forces WIB explicitly
// regardless of what the driver did.
func (s *State) normalizeTimezone() {
	s.ScheduledAt = s.ScheduledAt.In(config.WIB)
	s.EndsAt = s.EndsAt.In(config.WIB)
}

func GetStateByID(id int) (*State, error) {
	var s State
	result := config.DB.First(&s, "id = ?", id)
	if result.Error != nil {
		return &s, result.Error
	}
	s.normalizeTimezone()
	return &s, nil
}

// GetStatesScheduledOnDate returns every state whose scheduledAt falls
// within the given calendar day, in WIB.
func GetStatesScheduledOnDate(date time.Time) ([]State, error) {
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, config.WIB)
	endOfDay := startOfDay.Add(24 * time.Hour)

	var states []State
	result := config.DB.
		Where("\"scheduledAt\" >= ? AND \"scheduledAt\" < ?", startOfDay, endOfDay).
		Find(&states)
	if result.Error != nil {
		return nil, result.Error
	}
	for i := range states {
		states[i].normalizeTimezone()
	}
	return states, nil
}