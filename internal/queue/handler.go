package queue

import (
	"encoding/json"
	"errors"
)

var ErrUnknownMailType = errors.New("unknown mail type")

// Handler Function is what every mail type provides
type HandlerFunc func(json.RawMessage) error

// registry is populated by registerHandlers() below (or via init()s in each file)
var registry = map[MailType]HandlerFunc{}

func register(t MailType, h HandlerFunc) {
	registry[t] = h
}

func handleJob(job Job) error {
	handler, ok := registry[job.Type]
	if !ok {
		return ErrUnknownMailType
	}
	return handler(job.Payload)
}
