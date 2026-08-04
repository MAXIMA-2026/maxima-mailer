package request

// type AnnouncementPayload struct {
// 	Subject string   `json:"subject"`
// 	Body    string   `json:"body"`
// 	UserIDs []string `json:"userIds"`
// }

type AnnouncementPayload struct {
	Subject string `json:"subject"`
	Body string `json:"body"`
	UserType UserType  `json:"receiver"`
}