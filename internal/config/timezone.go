package config

import (
	"log"
	"time"
)

// WIB is Indonesia's Western timezone (UTC+7), used to normalize
// any timestamps read from the DB regardless of what zone the
// Postgres driver / server session hands back.
var WIB *time.Location

func init() {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		log.Println("failed to load Asia/Jakarta timezone, falling back to fixed UTC+7:", err)
		loc = time.FixedZone("WIB", 7*60*60)
	}
	WIB = loc
}