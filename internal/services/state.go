package services

import (
	mailer "mailer-api/internal/mailer/services"
	"mailer-api/internal/models"
)

func SendStateRegistration(mahasiswaUserID string, stateID int) error {
	registration, err := models.GetStateRegistrationByUserAndState(mahasiswaUserID, stateID)
	if err != nil {
		return err
	}
	return mailer.SendStateRegistrationEmail(registration)
}