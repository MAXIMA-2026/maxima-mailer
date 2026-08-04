package request

type ReminderPayload struct {
	UserID  string `json:"userId"`
	EventID string `json:"eventId"`
}