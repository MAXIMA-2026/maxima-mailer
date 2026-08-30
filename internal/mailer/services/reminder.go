package services

import (
	"mailer-api/internal/mailer"
)

type ReminderData struct {
	BaseData
	Name        string
	StateName   string
	Location    string
	ScheduledAt string
}

func SendReminderEmail(to, name, stateName, location, scheduledAt string) error {
	html, err := mailer.RenderTemplate("reminder/internal", ReminderData{
		BaseData: BaseData{
			Preview: "Reminder: " + stateName + " besok!",
		},
		Name:        name,
		StateName:   stateName,
		Location:    location,
		ScheduledAt: scheduledAt,
	})
	if err != nil {
		return err
	}

	return mailer.SendEmail([]string{to}, "Reminder: "+stateName+" - Besok!", html)
}