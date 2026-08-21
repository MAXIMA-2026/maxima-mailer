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
	if err := services.SendStateRegistration(payload.MahasiswaUserID, payload.StateID); err != nil {
		return err
	}
	log.Println("State registration email sent successfully for", payload.MahasiswaUserID, payload.StateID)
	return nil
}

func init() {
	register(StateRegistration, stateRegistrationHandler)
}