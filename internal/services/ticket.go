package services

import (
	"errors"
	"mailer-api/internal/config"
	"mailer-api/internal/dto/request"
	mailer "mailer-api/internal/mailer/services"
	"mailer-api/internal/models"
)

var ErrTicketNotFound = errors.New("Ticket Not Found For This Customer")

func SendTicket(id string, userType request.UserType) error {

	switch userType {

	case request.Internal:
		ticket, err := models.GetTicketInternalByMahasiswaUserID(id)
		if err != nil {
			return err
		}

		return mailer.SendInternalTicketEmail(ticket)

	case request.External:
		tickets, err := models.GetTicketExternalByExternalUserID(id)
		if err != nil {
			return err
		}

		if len(tickets) == 0 {
			return ErrTicketNotFound
		}

		unitPrice, err := config.GetTruePrice()
		if err != nil {
			return err
		}

		receipt := mailer.ExternalReceiptData{
			BaseData: mailer.BaseData{
				Preview: "Receipt MAXIMA 2026",
			},
			Email: tickets[0].Email,
			Name:  tickets[0].Name,
			Items: []mailer.ReceiptItem{
				{
					Name:     "MAXIMA 2026 Ticket",
					Price:    unitPrice,
					Qty:      len(tickets),
					Subtotal: len(tickets) * unitPrice,
				},
			},
			TotalPrice: len(tickets) * unitPrice,
			TicketURL:  "",
		}

		return mailer.SendExternalReceiptEmail(receipt)

	default:
		return ErrInvalidUserType
	}
}