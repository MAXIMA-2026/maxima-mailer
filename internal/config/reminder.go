package config

import (
	"fmt"
	"strconv"
)

// GetReminderTime reads REMINDER_HOUR and REMINDER_MINUTE from the
// environment and returns them as ints for the reminder cron's daily
// trigger time (WIB).
func GetReminderTime() (hour int, minute int, err error) {
	hour, err = strconv.Atoi(mustGetEnv("REMINDER_HOUR"))
	if err != nil {
		return 0, 0, fmt.Errorf("invalid REMINDER_HOUR!: %w", err)
	}

	minute, err = strconv.Atoi(mustGetEnv("REMINDER_MINUTE"))
	if err != nil {
		return 0, 0, fmt.Errorf("invalid REMINDER_MINUTE!: %w", err)
	}

	if hour < 0 || hour > 23 {
		return 0, 0, fmt.Errorf("REMINDER_HOUR out of range (0-23): %d", hour)
	}
	if minute < 0 || minute > 59 {
		return 0, 0, fmt.Errorf("REMINDER_MINUTE out of range (0-59): %d", minute)
	}

	return hour, minute, nil
}