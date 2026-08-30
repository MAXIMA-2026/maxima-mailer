package mailer

import (
	"context"

	"mailer-api/internal/config"

	"github.com/resend/resend-go/v2"
)

func SendEmail(
	to []string,
	subject string,
	html string,
	attachments ...[]Attachment,
) error {
	if err := limiter.Wait(context.Background()); err != nil {
		return err
	}

	params := &resend.SendEmailRequest{
		From:    "MAXIMA 2026 <noreply@mail.maximaumn.com>",
		To:      to,
		Subject: subject,
		Html:    html,
	}

	if len(attachments) > 0 {
		params.Attachments = make(
			[]*resend.Attachment,
			0,
			len(attachments[0]),
		)

		for _, attachment := range attachments[0] {
			params.Attachments = append(
				params.Attachments,
				&resend.Attachment{
					Filename: attachment.Filename,
					Content:  attachment.Content,
				},
			)
		}
	}

	_, err := config.ResendClient.Emails.Send(params)

	return err
}