// internal/dto/request/mail.go (or wherever your request DTOs live)
package request

type RegistrationPayload struct {
	UserID string `json:"userId"`
}

type ForgotPasswordPayload struct {
	Email    string `json:"email"`
	ResetURL string `json:"resetUrl"`
}
