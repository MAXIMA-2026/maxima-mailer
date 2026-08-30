package request

type ReminderJobPayload struct {
	Email       string `json:"email"`
	Name        string `json:"name"`
	StateName   string `json:"stateName"`
	Location    string `json:"location"`
	ScheduledAt string `json:"scheduledAt"`
}