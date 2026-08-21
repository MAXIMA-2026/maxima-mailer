package queue

import (
	"encoding/json"
	"log"

	"mailer-api/internal/dto/request"
	"mailer-api/internal/services"
)

func stateRegistrationHandler(raw json.RawMessage) error {
	var payload request.StateRegistrationPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}
	if err := services.SendStateRegistration(payload.StateRegistrationID); err != nil {
		return err
	}
	log.Println("State registration email sent successfully for", payload.StateRegistrationID)
	return nil
}

func init() {
	register(StateRegistration, stateRegistrationHandler)
}