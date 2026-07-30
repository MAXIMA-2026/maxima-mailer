package pdf

import (
	"bytes"
	"fmt"

	"github.com/go-pdf/fpdf"
)

type TicketData struct {
	Title       string // e.g. "Tiket MAXIMA 2026"
	Name        string
	DetailLabel string // e.g. "NIM" or "Email"
	Detail      string
	QRPng       []byte
}

// GenerateTicketPDF renders a single ticket (name, detail, QR code) into a
// standalone PDF and returns the raw bytes, ready to attach to an email.
func GenerateTicketPDF(data TicketData) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A5", "")
	pdf.SetMargins(15, 15, 15)
	pdf.AddPage()

	pdf.SetFont("Helvetica", "B", 16)
	pdf.CellFormat(0, 10, data.Title, "", 1, "C", false, 0, "")
	pdf.Ln(6)

	pdf.SetFont("Helvetica", "", 12)
	pdf.CellFormat(0, 8, fmt.Sprintf("Nama: %s", data.Name), "", 1, "L", false, 0, "")
	if data.Detail != "" {
		pdf.CellFormat(0, 8, fmt.Sprintf("%s: %s", data.DetailLabel, data.Detail), "", 1, "L", false, 0, "")
	}
	pdf.Ln(8)

	if len(data.QRPng) > 0 {
		opt := fpdf.ImageOptions{ImageType: "PNG", ReadDpi: true}
		pdf.RegisterImageOptionsReader("qrcode", opt, bytes.NewReader(data.QRPng))

		pageW, _ := pdf.GetPageSize()
		imgW := 80.0
		x := (pageW - imgW) / 2
		y := pdf.GetY()
		pdf.ImageOptions("qrcode", x, y, imgW, imgW, false, opt, 0, "")
		pdf.Ln(imgW + 8)
	}

	pdf.SetFont("Helvetica", "I", 10)
	pdf.CellFormat(0, 6, "Tunjukkan QR Code ini saat check-in.", "", 1, "C", false, 0, "")

	if err := pdf.Error(); err != nil {
		return nil, fmt.Errorf("failed to build ticket pdf: %w", err)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("failed to output ticket pdf: %w", err)
	}
	return buf.Bytes(), nil
}
