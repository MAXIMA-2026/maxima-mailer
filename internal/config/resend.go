package config

import "github.com/resend/resend-go/v2" 

var ResendClient *resend.Client 

func InitResend() {
	apiKey := mustGetEnv("RESEND_API_KEY")
	ResendClient = resend.NewClient(apiKey)
}


