package scheduler

import (
	"log"
	"mailer-api/internal/services"

	"github.com/robfig/cron/v3"
)

func RegisterReminderCron(c *cron.Cron) error {
	//
	_, err := c.AddFunc("0 9 * * *", func() {
		log.Println("[CRON] Running Reminder Emails...")

		//TODO: Setup reminder
		if err := services.SendReminder(); err != nil {
			log.Printf("[CRON] Failed to send reminders: %v\n", err)
		}
	})

	return err
}
