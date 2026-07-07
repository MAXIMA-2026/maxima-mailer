package config

import (
	"log"
)

// This will be stored globally (Front upper case means public)
var Port string 
var Mode string

func LoadServerConfig() {
	rawPort := mustGetEnv("PORT")
	if rawPort == "" {
		rawPort = "3000"
	}

	Mode = mustGetEnv("MODE")

	Port = ":" + rawPort 

	log.Printf("Server configuration using port : %s", Port)
}