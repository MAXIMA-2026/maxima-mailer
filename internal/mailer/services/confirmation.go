package services

import (
	"mailer-api/internal/mailer"
	"mailer-api/internal/models"
)

type PanitiaAcceptanceData struct {
	BaseData
	Name string
	ReferralCode string
}

type OrganisatorAcceptanceData struct {
	BaseData
	Name       string
	Organisasi string
}

func SendPanitiaAcceptanceEmail(user *models.PanitiaUser) error {
	return SendAcceptanceEmail(
		user.Email,
		"Registration Accepted",
		"acceptance/panitia",
		PanitiaAcceptanceData{
			BaseData: BaseData{
				Preview: "Accepted",
			},
			Name: user.Name,
			ReferralCode: user.ReferralCode,
		},
	)
}

func SendOrganisatorAcceptanceEmail(user *models.OrganisatorUser) error {
	return SendAcceptanceEmail(
		user.Email,
		"Registration Accepted",
		"acceptance/organisator",
		OrganisatorAcceptanceData{
			BaseData: BaseData{
				Preview: "Accepted",
			},
			Name:       user.Name,
			Organisasi: user.Organisasi.NamaOrganisasi,
		},
	)
}

func SendAcceptanceEmail(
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
