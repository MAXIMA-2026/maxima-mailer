// internal/queue/registration.go
package queue

import (
	"encoding/json"
	"log"

	"mailer-api/internal/dto/request"
	"mailer-api/internal/services"
)

func registrationHandler(target request.UserType) HandlerFunc {
	return func(raw json.RawMessage) error {
		var payload request.RegistrationPayload
		if err := json.Unmarshal(raw, &payload); err != nil {
			return err
		}
		if err := services.SendRegistration(payload.UserID, target); err != nil {
			return err
		}
		log.Println("Registration email sent successfully for", payload.UserID)
		return nil
	}
}

func init() {
	register(InternalRegistration, registrationHandler(request.Internal))
	register(ExternalRegistration, registrationHandler(request.External))
	register(OrganisatorRegistration, registrationHandler(request.Organisator))
	register(PanitiaRegistration, registrationHandler(request.Panitia))
}
