package services

import (
	"mailer-api/internal/mailer"
	"mailer-api/internal/models"
)

type PanitiaRejectionData struct {
	BaseData
	Name string
}

type OrganisatorRejectionData struct {
	BaseData
	Name       string
	Organisasi string
}

func SendPanitiaRejectionEmail(user *models.PanitiaUser) error {
	return SendRejectionEmail(
		user.Email,
		"Registration Rejected",
		"rejection/panitia",
		PanitiaRejectionData{
			BaseData: BaseData{
				Preview: "Rejected",
			},
			Name: user.Name,
		},
	)
}

func SendOrganisatorRejectionEmail(user *models.OrganisatorUser) error {
	return SendRejectionEmail(
		user.Email,
		"Registration Rejected",
		"rejection/organisator",
		OrganisatorRejectionData{
			BaseData: BaseData{
				Preview: "Rejected",
			},
			Name:       user.Name,
			Organisasi: user.Organisasi.NamaOrganisasi,
		},
	)
}

func SendRejectionEmail(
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
