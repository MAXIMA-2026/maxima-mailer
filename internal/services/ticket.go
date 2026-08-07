package services

import (
	"errors"

	"mailer-api/internal/config"
	"mailer-api/internal/dto/request"
	mailer "mailer-api/internal/mailer/services"
	"mailer-api/internal/models"
	"mailer-api/internal/utils/qrcode"
	qr "mailer-api/internal/services/qr"
)

var ErrTicketNotFound = errors.New("ticket not found for this customer")

func SendInternalTicket(payload request.InternalTicketPayload) error {
	ticket, err := models.GetTicketInternalWithMahasiswaUser(payload.TicketID)
	if err != nil {
		return err
	}

	qrPayload, err := qr.ResolveInternalTicketQrPayload(payload.TicketID)
	if err != nil {
		return err
	}

	qrCode, err := qrcode.GeneratePNG(qrPayload)
	if err != nil {
		return err
	}

	return mailer.SendInternalTicketEmail(ticket, qrCode)
}

func SendExternalTicketManualPayment(
	payload request.ExternalTicketManualPaymentPayload,
) error {
	ticket, err := models.GetTicketExternalWithUser(payload.TicketID)
	if err != nil {
		return err
	}

	qrPayload, err := qr.ResolveExternalTicketQrPayload(payload.TicketID)
	if err != nil {
		return err
	}

	qrCode, err := qrcode.GeneratePNG(qrPayload)
	if err != nil {
		return err
	}

	unitPrice, err := config.GetTruePrice()
	if err != nil {
		return err
	}

	items := []mailer.ReceiptItem{
		{Name: "SAIL Ticket", Price: unitPrice, Qty: 1, Subtotal: unitPrice},
	}

	return mailer.SendExternalReceiptEmail(
		&ticket.ExternalUser,
		items,
		unitPrice,
		[][]byte{qrCode},
	)
}

func SendExternalTicketOrderPaid(
	payload request.ExternalTicketOrderPaidPayload,
) error {
	if len(payload.Tickets) == 0 {
		return ErrTicketNotFound
	}

	user, err := models.GetExternalUserByID(payload.ExternalUserID)
	if err != nil {
		return err
	}

	unitPrice := 0
	if payload.Quantity > 0 {
		unitPrice = int(payload.GrossAmountIdr) / payload.Quantity
	}

	items := make([]mailer.ReceiptItem, 0, len(payload.Tickets))
	qrCodes := make([][]byte, 0, len(payload.Tickets))

	// one ticket per array entry — resolved and decrypted individually,
	// so an order with quantity > 1 produces one QR image per ticket.
	for _, ticket := range payload.Tickets {
		qrPayload, err := qr.ResolveExternalTicketQrPayload(ticket.TicketID)
		if err != nil {
			return err
		}

		qrCode, err := qrcode.GeneratePNG(qrPayload)
		if err != nil {
			return err
		}

		items = append(items, mailer.ReceiptItem{
			Name: "SAIL Ticket", Price: unitPrice, Qty: 1, Subtotal: unitPrice,
		})
		qrCodes = append(qrCodes, qrCode)
	}

	return mailer.SendExternalReceiptEmail(
		user,
		items,
		int(payload.GrossAmountIdr),
		qrCodes,
	)
}