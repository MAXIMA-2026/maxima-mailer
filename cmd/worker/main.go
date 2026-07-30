package main

import (
	"context"
	"log"
	"mailer-api/internal/config"

	"mailer-api/internal/workers"

	"github.com/joho/godotenv"
)

/*
	Base On Current Settings this worker accepted 3 workers at max (using goroutine)
*/

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	config.ConnectToDB()
	config.InitResend()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	workers.StartPool(ctx, 3)
}
