package services

import (
	"mailer-api/internal/mailer"
	"mailer-api/internal/models"
)

type StateRegistrationData struct {
	BaseData
	Name        string
	StateName   string
	Location    string
	ScheduledAt string
	EndsAt      string
}

func SendStateRegistrationEmail(registration *models.StateRegistration) error {
	return sendStateEmail(
		registration.MahasiswaUser.Email,
		"Kamu Terdaftar di "+registration.State.StateName+" - MAXIMA 2026",
		"registration/state",
		StateRegistrationData{
			BaseData: BaseData{
				Preview: "Kamu sudah terdaftar, jangan lupa datang!",
			},
			Name:        registration.MahasiswaUser.Name,
			StateName:   registration.State.StateName,
			Location:    registration.State.Location,
			ScheduledAt: registration.State.ScheduledAt.Format("15:04, 02 January 2006"),
			EndsAt:      registration.State.EndsAt.Format("15:04"),
		},
	)
}

func sendStateEmail(
	to string,
	subject string,
	template string,
	data any,
) error {
	html, err := mailer.RenderTemplate(template, data)
	if err != nil {
		return err
	}

	return mailer.SendEmail([]string{to}, subject, html)
}