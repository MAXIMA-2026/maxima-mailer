package services

import "mailer-api/internal/mailer"

type PasswordResetData struct {
	BaseData
	ResetURL string
}

func SendPasswordResetEmail(to string, resetURL string) error {
	html, err := mailer.RenderTemplate("password_reset", PasswordResetData{
		BaseData: BaseData{Preview: "Reset your MAXIMA 2026 password"},
		ResetURL: resetURL,
	})
	if err != nil {
		return err
	}
	return mailer.SendEmail([]string{to}, "Reset your MAXIMA 2026 password", html)
}
