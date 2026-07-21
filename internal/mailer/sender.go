package mailer

import (
	"mailer-api/internal/config"

	"github.com/resend/resend-go/v2"
)

func SendEmail(
	to []string,
	subject string,
	html string,
) error {

	params := &resend.SendEmailRequest{
		From: "MAXIMA 2026 <noreply@mail.maximaumn.com>",
		To: to,
		Subject: subject,
		Html: html,
	}

	_, err := config.ResendClient.Emails.Send(params)

	return err
}