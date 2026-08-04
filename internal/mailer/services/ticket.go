package services

import (
	"fmt"

	"mailer-api/internal/assets"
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
		LogoPng:     assets.LogoPNG,
	})
	if err != nil {
		return fmt.Errorf("failed to generate ticket pdf: %w", err)
	}

	return sendTicketEmail(
		ticket.MahasiswaUser.Email,
		"Tiket SAIL MAXIMA 2026",
		"ticket/internal",
		InternalTicketData{
			BaseData: BaseData{Preview: "Tiket MAXIMA 2026"},
			Name:     ticket.MahasiswaUser.Name,
			NIM:      ticket.MahasiswaUser.NIM,
		},
		[]mailer.Attachment{
			{Filename: "Tiket Sail Maxima 2026.pdf", Content: ticketPDF},
		},
	)
}

// SendExternalReceiptEmail renders the receipt email and attaches ONE PDF
// containing every ticket the buyer purchased (one ticket per page),
// instead of one PDF file per QR code.
func SendExternalReceiptEmail(
	user *models.ExternalUser,
	items []ReceiptItem,
	totalPrice int,
	qrPNGs [][]byte,
) error {

	mergedItems := mergeReceiptItems(items)

	tickets := make([]pdfutil.TicketData, 0, len(qrPNGs))
	for i, qrPNG := range qrPNGs {
		tickets = append(tickets, pdfutil.TicketData{
			Title:       "Tiket SAIL MAXIMA 2026",
			Subtitle:    fmt.Sprintf("Tiket %d dari %d", i+1, len(qrPNGs)),
			Name:        user.Name,
			DetailLabel: "Email",
			Detail:      user.Email,
			QRPng:       qrPNG,
			LogoPng:     assets.LogoPNG,
		})
	}

	ticketsPDF, err := pdfutil.GenerateTicketsPDF(tickets)
	if err != nil {
		return fmt.Errorf("failed to generate tickets pdf: %w", err)
	}

	return sendTicketEmail(
		user.Email,
		"Receipt SAIL MAXIMA 2026",
		"ticket/external",
		ExternalReceiptData{
			BaseData:    BaseData{Preview: "Receipt MAXIMA 2026"},
			Name:        user.Name,
			Email:       user.Email,
			Items:       mergedItems,
			TotalPrice:  totalPrice,
			TicketCount: len(qrPNGs),
		},
		[]mailer.Attachment{
			{Filename: "Tiket Sail Maxima 2026.pdf", Content: ticketsPDF},
		},
	)
}

func mergeReceiptItems(items []ReceiptItem) []ReceiptItem {
	merged := make([]ReceiptItem, 0, len(items))
	index := make(map[string]int, len(items))

	for _, item := range items {
		if i, ok := index[item.Name]; ok {
			merged[i].Qty += item.Qty
			merged[i].Subtotal += item.Subtotal
			continue
		}
		index[item.Name] = len(merged)
		merged = append(merged, item)
	}

	return merged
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