package workers

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"mailer-api/internal/config"
	"mailer-api/internal/dto/request"
	"mailer-api/internal/models"
	"mailer-api/internal/queue"

	"gorm.io/datatypes"
)

// StartReminderCron blocks until ctx is cancelled. It fires daily at the
// given hour:minute (WIB). Once triggered, it finds every state scheduled
// for tomorrow, fetches everyone registered to those states, and enqueues
// one REMINDER job per person.
func StartReminderCron(ctx context.Context, hour, minute int) {
	log.Printf("Reminder cron started — fires daily at %02d:%02d WIB\n", hour, minute)

	for {
		next := nextTrigger(hour, minute)
		wait := time.Until(next)
		log.Printf("Reminder cron: next run at %s (in %s)\n", next.Format(time.RFC3339), wait)

		select {
		case <-ctx.Done():
			log.Println("Reminder cron stopping")
			return
		case <-time.After(wait):
			if err := runReminderJob(); err != nil {
				log.Println("Reminder cron run failed:", err)
			}
		}
	}
}

// nextTrigger returns the next occurrence of hour:minute WIB —
// today if it hasn't passed yet, otherwise tomorrow.
func nextTrigger(hour, minute int) time.Time {
	now := time.Now().In(config.WIB)
	next := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, config.WIB)
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

func runReminderJob() error {
	tomorrow := time.Now().In(config.WIB).AddDate(0, 0, 1)

	states, err := models.GetStatesScheduledOnDate(tomorrow)
	if err != nil {
		return err
	}
	if len(states) == 0 {
		log.Println("Reminder cron: no states scheduled tomorrow")
		return nil
	}

	total := 0
	for _, s := range states {
		users, err := models.GetMahasiswaUsersByStateID(s.ID)
		if err != nil {
			log.Println("Reminder cron: fetch users failed for state", s.ID, err)
			continue
		}

		for _, u := range users {
			inner, err := json.Marshal(request.ReminderJobPayload{
				Email:       u.Email,
				Name:        u.Name,
				StateName:   s.StateName,
				Location:    s.Location,
				ScheduledAt: s.ScheduledAt.In(config.WIB).Format("15:04 WIB, 02 January 2006"),
			})
			if err != nil {
				log.Println("Reminder cron: marshal failed for", u.Email, err)
				continue
			}

			envelope, err := json.Marshal(queue.Job{
				Type:    queue.Reminder,
				Payload: inner,
			})
			if err != nil {
				log.Println("Reminder cron: envelope marshal failed for", u.Email, err)
				continue
			}

			if _, err := models.EnqueueMail("mailer", datatypes.JSON(envelope)); err != nil {
				log.Println("Reminder cron: enqueue failed for", u.Email, err)
				continue
			}
			total++
		}
	}

	log.Printf("Reminder cron: enqueued %d reminders across %d states\n", total, len(states))
	return nil
}