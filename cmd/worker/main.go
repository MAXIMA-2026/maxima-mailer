package main

import (
	"context"
	"log"
	"mailer-api/internal/config"

	"mailer-api/internal/workers"

	"github.com/joho/godotenv"
)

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

	reminderHour, reminderMinute, err := config.GetReminderTime()
	if err != nil {
		log.Fatal("No valid reminder time!")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go workers.StartPool(ctx, workerCount)
	workers.StartReminderCron(ctx, reminderHour, reminderMinute) // blocks here, keeps main alive
}