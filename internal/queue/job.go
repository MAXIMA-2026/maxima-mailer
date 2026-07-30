package queue

import "encoding/json"

type Job struct {
	Type    MailType        `json:"type"`
	Payload json.RawMessage `json:"payload"`
}
