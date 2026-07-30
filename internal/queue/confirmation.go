package queue

import (
	"encoding/json"
	"log"
	"mailer-api/internal/dto/request"
	"mailer-api/internal/services"
)

func confirmationHandler(target request.UserType) HandlerFunc {
	return func(raw json.RawMessage) error {
		var payload request.ConfirmationPayload
		if err := json.Unmarshal(raw, &payload); err != nil {
			return err
		}
		if err := services.SendConfirmation(payload.UserID, target, payload.Status); err != nil {
			return err
		}
		log.Println("Registration email sent successfully for", payload.UserID)
		return nil
	}
}

func init() {
	register(OrganisatorAcceptance, confirmationHandler(request.Organisator))
	register(PanitiaAcceptance, confirmationHandler(request.Panitia))
}
