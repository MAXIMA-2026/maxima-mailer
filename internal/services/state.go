package services

import (
	mailer "mailer-api/internal/mailer/services"
	"mailer-api/internal/models"
)

// id = StateRegistration ID (not State ID) — this is what a bulk-create
// endpoint would loop over, calling this once per registration created
// (max 3 per your quota rule).
func SendStateRegistration(id string) error {
	registration, err := models.GetStateRegistrationByID(id)
	if err != nil {
		return err
	}
	return mailer.SendStateRegistrationEmail(registration)
}