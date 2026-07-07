package services

import (
	"fmt"
	"mailer-api/internal/config"
	"mailer-api/internal/models"
	"github.com/resend/resend-go/v2"
)

func SendWelcomeEmail(user *models.MahasiswaUser) error {
	subject := "WELCOME TO MAXIMA 2026!"
	html, err := RenderTemplate("welcome", WelcomeData{
		BaseData: BaseData {
			Preview: subject,
		},
		Name: user.Name,
		NIM: user.NIM,
	})

	if err != nil {
		return fmt.Errorf("failed to render template: %w", err)
	}

	params := &resend.SendEmailRequest{
		From: "MAXIMA 2026 <noreply@mail.maximaumn.com>",
		To: []string{user.Email},
		Subject: subject,
		Html: html,
	}


	_, err = config.ResendClient.Emails.Send(params)
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}
	
	return nil
}

