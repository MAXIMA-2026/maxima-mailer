package pdf

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/go-pdf/fpdf"
)

// TicketData holds everything needed to render a single ticket page.
type TicketData struct {
	Title       string // e.g. "Tiket MAXIMA 2026"
	Subtitle    string // e.g. "5 Agustus 2026 · 09.00 WIB" (optional)
	TicketID    string // e.g. "MX26-000123" (optional, shown top-right of header)
	Name        string
	DetailLabel string // e.g. "NIM" or "Email"
	Detail      string
	QRPng       []byte
	LogoPng     []byte // optional — shown top-left of the header band
}

// rgb is a tiny helper so brand colors can be declared once and reused
// across fill/draw/text calls without repeating three ints everywhere.
type rgb [3]int

var (
	colorPrimary   = rgb{142, 31, 23}   // navy  #8e1f17
	colorGold      = rgb{240, 201, 59} // gold  #F0C93B
	colorLightGray = rgb{225, 228, 232}
	colorTextDark  = rgb{30, 30, 30}
	colorTextGray  = rgb{107, 114, 128}
	colorWhite     = rgb{255, 255, 255}
)

func setFill(pdf *fpdf.Fpdf, c rgb) { pdf.SetFillColor(c[0], c[1], c[2]) }
func setDraw(pdf *fpdf.Fpdf, c rgb) { pdf.SetDrawColor(c[0], c[1], c[2]) }
func setText(pdf *fpdf.Fpdf, c rgb) { pdf.SetTextColor(c[0], c[1], c[2]) }

// GenerateTicketPDF renders a single ticket into a standalone one-page PDF
// and returns the raw bytes, ready to attach to an email. It's a thin
// wrapper around GenerateTicketsPDF for the single-ticket case.
func GenerateTicketPDF(data TicketData) ([]byte, error) {
	return GenerateTicketsPDF([]TicketData{data})
}

// GenerateTicketsPDF renders every ticket in tickets into ONE combined PDF,
// one ticket per page, so a buyer with multiple tickets gets a single
// attachment instead of one file per ticket. The logo is registered once
// (taken from the first ticket that provides one) and reused across every
// page; each ticket's QR code is registered under a unique name so codes
// don't collide between pages.
func GenerateTicketsPDF(tickets []TicketData) ([]byte, error) {
	if len(tickets) == 0 {
		return nil, fmt.Errorf("no tickets to generate")
	}

	pdf := fpdf.New("P", "mm", "A5", "")
	pdf.SetAutoPageBreak(false, 0)

	logoName := registerSharedLogo(pdf, tickets)

	for i, t := range tickets {
		qrName := fmt.Sprintf("qrcode-%d", i)
		if err := drawTicketPage(pdf, t, logoName, qrName); err != nil {
			return nil, fmt.Errorf("failed to draw ticket %d: %w", i+1, err)
		}
	}

	if err := pdf.Error(); err != nil {
		return nil, fmt.Errorf("failed to build ticket pdf: %w", err)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("failed to output ticket pdf: %w", err)
	}
	return buf.Bytes(), nil
}

// registerSharedLogo registers the logo once against the pdf document
// (fpdf caches images by name, so re-registering per page is wasteful —
// and the QR codes actually need unique names per page to avoid colliding
// with each other, whereas the logo repeats as-is on every page). It picks
// the first non-empty LogoPng found across all tickets.
func registerSharedLogo(pdf *fpdf.Fpdf, tickets []TicketData) (logoName string) {
	for _, t := range tickets {
		if len(t.LogoPng) > 0 {
			opt := fpdf.ImageOptions{ImageType: "PNG", ReadDpi: true}
			pdf.RegisterImageOptionsReader("logo", opt, bytes.NewReader(t.LogoPng))
			return "logo"
		}
	}
	return ""
}

// drawTicketPage adds a new page and draws one full ticket onto it:
// header band with logo/title/ticket id, attendee info, a perforated
// divider, and the QR code.
func drawTicketPage(pdf *fpdf.Fpdf, data TicketData, logoName, qrName string) error {
	pdf.AddPage()

	pageW, pageH := pdf.GetPageSize()
	margin := 6.0
	innerW := pageW - 2*margin
	imgOpt := fpdf.ImageOptions{ImageType: "PNG", ReadDpi: true}

	// ---------- Outer card outline ----------
	setDraw(pdf, colorLightGray)
	pdf.SetLineWidth(0.4)
	pdf.Rect(margin, margin, innerW, pageH-2*margin, "D")

	// ---------- Header band ----------
	headerH := 34.0
	setFill(pdf, colorPrimary)
	pdf.Rect(margin, margin, innerW, headerH, "F")

	// gold accent line under the header
	setFill(pdf, colorGold)
	pdf.Rect(margin, margin+headerH, innerW, 1.5, "F")

	textX := margin + 8
	if logoName != "" {
		logoSize := 18.0
		pdf.ImageOptions(logoName, margin+6, margin+(headerH-logoSize)/2, logoSize, logoSize, false, imgOpt, 0, "")
		textX = margin + 6 + logoSize + 6
	}

	// ticket ID, top-right of the header
	if data.TicketID != "" {
		setText(pdf, colorWhite)
		pdf.SetFont("Helvetica", "", 8)
		pdf.SetXY(margin, margin+6)
		pdf.CellFormat(innerW-6, 5, data.TicketID, "", 2, "R", false, 0, "")
	}

	setText(pdf, colorWhite)
	pdf.SetFont("Helvetica", "B", 16)
	pdf.SetXY(textX, margin+11)
	pdf.CellFormat(innerW-(textX-margin)-6, 8, data.Title, "", 2, "L", false, 0, "")

	if data.Subtitle != "" {
		pdf.SetFont("Helvetica", "", 10)
		pdf.SetXY(textX, margin+21)
		pdf.CellFormat(innerW-(textX-margin)-6, 6, data.Subtitle, "", 2, "L", false, 0, "")
	}

	y := margin + headerH + 1.5 + 16

	// ---------- Attendee info ----------
	labelX := margin + 8
	valueW := innerW - 16

	setText(pdf, colorTextGray)
	pdf.SetFont("Helvetica", "", 9)
	pdf.SetXY(labelX, y)
	pdf.CellFormat(valueW, 5, "NAMA", "", 2, "L", false, 0, "")

	setText(pdf, colorTextDark)
	pdf.SetFont("Helvetica", "B", 14)
	pdf.SetX(labelX)
	pdf.CellFormat(valueW, 7, data.Name, "", 2, "L", false, 0, "")

	y = pdf.GetY() + 5

	if data.Detail != "" {
		label := data.DetailLabel
		if label == "" {
			label = "Detail"
		}
		setText(pdf, colorTextGray)
		pdf.SetFont("Helvetica", "", 9)
		pdf.SetXY(labelX, y)
		pdf.CellFormat(valueW, 5, strings.ToUpper(label), "", 2, "L", false, 0, "")

		setText(pdf, colorTextDark)
		pdf.SetFont("Helvetica", "B", 12)
		pdf.SetX(labelX)
		pdf.CellFormat(valueW, 7, data.Detail, "", 2, "L", false, 0, "")

		y = pdf.GetY() + 6
	} else {
		y += 6
	}

	// ---------- Perforated divider (ticket stub line) ----------
	setDraw(pdf, colorLightGray)
	pdf.SetLineWidth(0.4)
	pdf.SetDashPattern([]float64{2, 2}, 0)
	pdf.Line(margin, y, pageW-margin, y)
	pdf.SetDashPattern([]float64{}, 0) // back to solid for everything after

	// little cut-out notches where the perforation meets the card edge
	notchR := 3.0
	setFill(pdf, colorWhite)
	setDraw(pdf, colorLightGray)
	pdf.Circle(margin, y, notchR, "FD")
	pdf.Circle(pageW-margin, y, notchR, "FD")

	y += 8

	// ---------- QR code ----------
	if len(data.QRPng) > 0 {
		imgW := 60.0
		pad := 4.0
		x := (pageW - imgW) / 2

		setFill(pdf, colorLightGray)
		pdf.Rect(x-pad, y-pad, imgW+2*pad, imgW+2*pad, "F")

		pdf.RegisterImageOptionsReader(qrName, imgOpt, bytes.NewReader(data.QRPng))
		pdf.ImageOptions(qrName, x, y, imgW, imgW, false, imgOpt, 0, "")

		y += imgW + pad + 8
	}

	setText(pdf, colorTextGray)
	pdf.SetFont("Helvetica", "I", 9)
	pdf.SetXY(margin, y)
	pdf.CellFormat(innerW, 6, "Tunjukkan QR Code ini saat check-in.", "", 1, "C", false, 0, "")

	return nil
}