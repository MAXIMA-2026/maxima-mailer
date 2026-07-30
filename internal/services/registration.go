package services

import (
	"errors"

	"mailer-api/internal/dto/request"
	mailer "mailer-api/internal/mailer/services"
	"mailer-api/internal/models"
)

var ErrInvalidUserType = errors.New("invalid user type")

func SendRegistration(id string, userType request.UserType) error {

	switch userType {

	case request.Panitia:
		user, err := models.GetPanitiaUserByID(id)
		if err != nil {
			return err
		}
		return mailer.SendPanitiaRegistrationEmail(user)

	case request.Organisator:
		user, err := models.GetOrganisatorUserWithOrganisasi(id)
		if err != nil {
			return err
		}
		return mailer.SendOrganisatorRegistrationEmail(user)

	case request.Internal:
		user, err := models.GetMahasiswaUserByID(id)
		if err != nil {
			return err
		}
		return mailer.SendInternalRegistrationEmail(user)

	case request.External:
		user, err := models.GetExternalUserByID(id)
		if err != nil {
			return err
		}
		return mailer.SendExternalRegistrationEmail(user)

	default:
		return ErrInvalidUserType
	}
}
