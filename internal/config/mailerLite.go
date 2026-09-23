package config

import "github.com/mailerlite/mailerlite-go"

var MailerLiteClient *mailerlite.Client

func InitMailerLite() {
	apiKey := mustGetEnv("MAILERLITE_API_KEY")
	MailerLiteClient = mailerlite.NewClient(apiKey)
}