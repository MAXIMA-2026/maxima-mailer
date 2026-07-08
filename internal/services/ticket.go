package services

import (
	"mailer-api/internal/dto/request"
	mailer "mailer-api/internal/mailer/services"
	"mailer-api/internal/models"
)

func SendTicket(id string, userType request.UserType) error {

	switch userType {

	case request.Internal:
		ticket, err := models.GetTicketInternalByMahasiswaUserID(id)
		if err != nil {
			return err
		}

		return mailer.SendInternalTicketEmail(ticket)

	case request.External:
		ticket, err := models.GetTicketExternalByID(id)
		if err != nil {
			return err
		}

		return mailer.SendExternalTicketEmail(ticket)

	default:
		return ErrInvalidUserType
	}
}