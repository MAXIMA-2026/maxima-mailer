package request

type AnnouncementPayload struct {
	Subject  string   `json:"subject"`
	Body     string   `json:"body"`
	UserType UserType `json:"receiver"`
	StateID  *int     `json:"stateId"`
}

type AnnouncementJobPayload struct {
	Email   string `json:"email"`
	Name    string `json:"name"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}