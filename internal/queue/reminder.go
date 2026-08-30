package queue

import (
	"encoding/json"
	"log"

	"mailer-api/internal/dto/request"
	mailer "mailer-api/internal/mailer/services"
)

func reminderHandler() HandlerFunc {
	return func(raw json.RawMessage) error {
		var payload request.ReminderJobPayload
		if err := json.Unmarshal(raw, &payload); err != nil {
			return err
		}
		if err := mailer.SendReminderEmail(payload.Email, payload.Name, payload.StateName, payload.Location, payload.ScheduledAt); err != nil {
			return err
		}
		log.Println("Reminder email sent successfully to", payload.Email)
		return nil
	}
}

func init() {
	register(Reminder, reminderHandler())
}