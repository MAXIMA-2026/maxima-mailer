package services

import (
	"errors"

	"mailer-api/internal/dto/request"
	mailer "mailer-api/internal/mailer/services"
	"mailer-api/internal/models"
)

var ErrInvalidConfirmationStatus = errors.New("invalid confirmation status")

func SendConfirmation(
	id string,
	userType request.UserType,
	status request.ConfirmationStatus,
) error {

	switch userType {

	case request.Panitia:
		user, err := models.GetPanitiaUserByID(id)
		if err != nil {
			return err
		}

		switch status {
		case request.Accepted:
			return mailer.SendPanitiaAcceptanceEmail(user)
		case request.Rejected:
			return mailer.SendPanitiaRejectionEmail(user)
		default:
			return ErrInvalidConfirmationStatus
		}

	case request.Organisator:
		user, err := models.GetOrganisatorUserWithOrganisasi(id)
		if err != nil {
			return err
		}

		switch status {
		case request.Accepted:
			return mailer.SendOrganisatorAcceptanceEmail(user)
		case request.Rejected:
			return mailer.SendOrganisatorRejectionEmail(user)
		default:
			return ErrInvalidConfirmationStatus
		}

	default:
		return ErrInvalidUserType
	}
}
