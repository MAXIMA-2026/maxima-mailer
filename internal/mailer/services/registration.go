package services

import (
	"mailer-api/internal/mailer"
	"mailer-api/internal/models"
)

type InternalRegistrationData struct {
    BaseData
    Name string
    NIM  string
}

type ExternalRegistrationData struct {
    BaseData
    Name string
}

type PanitiaRegistrationData struct {
    BaseData
    Name string
}

type OrganisatorRegistrationData struct {
    BaseData
    Name         string
    Organisasi   string
}

func SendPanitiaRegistrationEmail(user *models.PanitiaUser) error {
	return sendRegistrationEmail(
		user.Email,
		"Registration Received",
		"registration/panitia",
		PanitiaRegistrationData{
			BaseData: BaseData{
				Preview: "Welcome!",
			},
			Name: user.Name,
		},
	)
}

func SendOrganisatorRegistrationEmail(user *models.OrganisatorUser) error {
	return sendRegistrationEmail(
		user.Email,
		"Registration Received",
		"registration/organisator",
		OrganisatorRegistrationData{
			BaseData: BaseData{
				Preview: "Welcome!",
			},
			Name: user.Name,
			Organisasi: user.Organisasi.NamaOrganisasi,
		},
	)
}

func SendInternalRegistrationEmail(user *models.MahasiswaUser) error {
	return sendRegistrationEmail(
		user.Email,
		"Welcome to MAXIMA 2026!",
		"registration/internal",
		InternalRegistrationData{
			BaseData: BaseData{
				Preview: "Welcome!",
			},
			Name: user.Name,
			NIM: user.NIM,
		},
	)
} 

func SendExternalRegistrationEmail(user *models.ExternalUser) error {
	return sendRegistrationEmail(
		user.Email,
		"Welcome to MAXIMA 2026!",
		"registration/external",
		ExternalRegistrationData{
			BaseData: BaseData{
				Preview: "Welcome!",
			},
			Name: user.Name,
		},
	)
}

func sendRegistrationEmail(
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