// internal/dto/request/mail.go (or wherever your request DTOs live)
package request

type RegistrationPayload struct {
	UserID string `json:"userId"`
}

type AcceptancePayload struct {
	UserID string `json:"userId"`
}

type TicketPayload struct {
	UserID  string `json:"userId"`
	EventID string `json:"eventId"`
}

type ForgotPasswordPayload struct {
	Email string `json:"email"`
	Token string `json:"token"`
}

type AnnouncementPayload struct {
	Subject string   `json:"subject"`
	Body    string   `json:"body"`
	UserIDs []string `json:"userIds"`
}

type ReminderPayload struct {
	UserID  string `json:"userId"`
	EventID string `json:"eventId"`
}
