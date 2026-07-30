package config

import (
	"log"
	"os"
)

func mustGetEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("%s is NOT DEFINED in the env", key)
	}
	return value
}
