package queue

import (
	"encoding/json"
	"mailer-api/internal/dto/request"
	mailservice "mailer-api/internal/mailer/services"
)

func passwordResetHandler(raw json.RawMessage) error {
	var payload request.ForgotPasswordPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}
	return mailservice.SendPasswordResetEmail(payload.Email, payload.ResetURL)
}

func init() {
	register(ForgotPassword, passwordResetHandler)
}
