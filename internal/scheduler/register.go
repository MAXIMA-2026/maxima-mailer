package scheduler

import "github.com/robfig/cron/v3"

func Register(c *cron.Cron) error {
	if err := RegisterReminderCron(c); err != nil {
		return err
	}

	// RegisterAnnouncementCron(c)

	return nil
}
