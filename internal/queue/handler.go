package queue

import (
	"errors"
	"log"
	"mailer-api/internal/dto/request"
	"mailer-api/internal/services"
	"encoding/json"
)

func handleJob(job Job) error {
	switch job.Type {
	case "INTERNAL_REGISTRATION":
		var payload RegistrationPayload

		err := json.Unmarshal(
			job.Payload,
			&payload,
		)

		if err != nil {
			return err
		}

		err = services.SendRegistration(payload.UserID, request.Internal)

		if err != nil {
			return err
		}

		log.Println("Internal registration email sent successfully for", payload.UserID)

		return nil

	case "EXTERNAL_REGISTRATION":
		 var payload RegistrationPayload

		err := json.Unmarshal(
			job.Payload,
			&payload,
		)

		if err != nil {
			return err
		}

		err = services.SendRegistration(payload.UserID, request.External)

		if err != nil {
			return err
		}

		log.Println("Internal registration email sent successfully for", payload.UserID)

		return nil

	case "ORGANISATOR_REGISTRATION":
		 var payload RegistrationPayload

		err := json.Unmarshal(
			job.Payload,
			&payload,
		)

		if err != nil {
			return err
		}

		err = services.SendRegistration(payload.UserID, request.Organisator)

		if err != nil {
			return err
		}

		log.Println("Internal registration email sent successfully for", payload.UserID)

		return nil

	case "PANITIA_REGISTRATION":
		 var payload RegistrationPayload

		err := json.Unmarshal(
			job.Payload,
			&payload,
		)

		if err != nil {
			return err
		}

		err = services.SendRegistration(payload.UserID, request.Panitia)

		if err != nil {
			return err
		}

		log.Println("Internal registration email sent successfully for", payload.UserID)

		return nil

	default: 
		return errors.New("Unknown mail type!")
	}
}