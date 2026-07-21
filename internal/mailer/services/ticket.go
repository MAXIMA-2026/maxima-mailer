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

type ReceiptItem struct {
	Name     string
	Price    int
	Qty      int
	Subtotal int
}

type ExternalReceiptData struct {
	BaseData

	Email string
	Name  string

	Items      []ReceiptItem
	TotalPrice int

	TicketURL string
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

func SendExternalReceiptEmail(receipt ExternalReceiptData) error {

	subject := "Receipt MAXIMA 2026"

	return sendTicketEmail(
		receipt.Email,
		subject,
		"receipt/external",
		receipt,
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