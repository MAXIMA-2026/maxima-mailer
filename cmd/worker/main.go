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

	workerCount, err := config.GetWorkersAmount()
	if err != nil {
		log.Fatal("No valid worker count!")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go workers.StartPool(ctx, workerCount)
	workers.StartReminderCron(ctx, 15, 40) // blocks here, keeps main alive
}
