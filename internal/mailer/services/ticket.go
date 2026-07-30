package services

import (
	"fmt"

	"mailer-api/internal/mailer"
	"mailer-api/internal/models"
	pdfutil "mailer-api/internal/utils/pdf"
)

type InternalTicketData struct {
	BaseData
	Name string
	NIM  string
}

type ReceiptItem struct {
	Name     string
	Price    int
	Qty      int
	Subtotal int
}

type ExternalReceiptData struct {
	BaseData

	Name  string
	Email string

	Items       []ReceiptItem
	TotalPrice  int
	TicketCount int
}

func SendInternalTicketEmail(
	ticket *models.TicketInternal,
	qrPNG []byte,
) error {

	ticketPDF, err := pdfutil.GenerateTicketPDF(pdfutil.TicketData{
		Title:       "Tiket MAXIMA 2026",
		Name:        ticket.MahasiswaUser.Name,
		DetailLabel: "NIM",
		Detail:      ticket.MahasiswaUser.NIM,
		QRPng:       qrPNG,
	})
	if err != nil {
		return fmt.Errorf("failed to generate ticket pdf: %w", err)
	}

	return sendTicketEmail(
		ticket.MahasiswaUser.Email,
		"Tiket MAXIMA 2026",
		"ticket/internal",
		InternalTicketData{
			BaseData: BaseData{Preview: "Tiket MAXIMA 2026"},
			Name:     ticket.MahasiswaUser.Name,
			NIM:      ticket.MahasiswaUser.NIM,
		},
		[]mailer.Attachment{
			{Filename: "tiket-maxima-2026.pdf", Content: ticketPDF},
		},
	)
}

// SendExternalReceiptEmail renders the receipt email and attaches one PDF
// ticket per QR code in qrPNGs (one PDF per ticket purchased, no zipping).
func SendExternalReceiptEmail(
	user *models.ExternalUser,
	items []ReceiptItem,
	totalPrice int,
	qrPNGs [][]byte,
) error {

	attachments := make([]mailer.Attachment, 0, len(qrPNGs))

	for i, qrPNG := range qrPNGs {
		ticketPDF, err := pdfutil.GenerateTicketPDF(pdfutil.TicketData{
			Title:       fmt.Sprintf("Tiket MAXIMA 2026 (%d/%d)", i+1, len(qrPNGs)),
			Name:        user.Name,
			DetailLabel: "Email",
			Detail:      user.Email,
			QRPng:       qrPNG,
		})
		if err != nil {
			return fmt.Errorf("failed to generate ticket pdf %d: %w", i+1, err)
		}

		attachments = append(attachments, mailer.Attachment{
			Filename: fmt.Sprintf("tiket-maxima-2026-%d.pdf", i+1),
			Content:  ticketPDF,
		})
	}

	return sendTicketEmail(
		user.Email,
		"Receipt MAXIMA 2026",
		"ticket/external",
		ExternalReceiptData{
			BaseData:    BaseData{Preview: "Receipt MAXIMA 2026"},
			Name:        user.Name,
			Email:       user.Email,
			Items:       items,
			TotalPrice:  totalPrice,
			TicketCount: len(qrPNGs),
		},
		attachments,
	)
}

func sendTicketEmail(
	to string,
	subject string,
	template string,
	data any,
	attachments []mailer.Attachment,
) error {

	html, err := mailer.RenderTemplate(template, data)
	if err != nil {
		return err
	}

	return mailer.SendEmail([]string{to}, subject, html, attachments)
}
