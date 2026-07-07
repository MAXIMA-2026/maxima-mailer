package services

import (
	"mailer-api/internal/mailer"
	"mailer-api/internal/models"
)

type InternalTicketData struct {
	BaseData

	Name string
	NIM  string

	QRCodeURL string
}

type ExternalTicketData struct {
	BaseData

	Name string

	QRCodeURL string
}

func SendInternalTicketEmail(ticket *models.TicketInternal) error {

	subject := "Tiket MAXIMA 2026"

	return sendTicketEmail(
		ticket.MahasiswaUser.Email,
		subject,
		"ticket/internal",
		InternalTicketData{
			BaseData: BaseData{
				Preview: subject,
			},
			Name:      ticket.MahasiswaUser.Name,
			NIM:       ticket.MahasiswaUser.NIM,
			QRCodeURL: "",
		},
	)
}

func SendExternalTicketEmail(ticket *models.TicketExternal) error {

	subject := "Tiket MAXIMA 2026"

	return sendTicketEmail(
		ticket.Email,
		subject,
		"ticket/external",
		ExternalTicketData{
			BaseData: BaseData{
				Preview: subject,
			},
			Name:      ticket.Name,
			QRCodeURL: "",
		},
	)
}

func sendTicketEmail(
	to string,
	subject string,
	template string,
	data any,
) error {

	html, err := mailer.RenderTemplate(template, data)
	if err != nil {
		return err
	}

	return mailer.SendEmail(
		[]string{to},
		subject,
		html,
	)
}