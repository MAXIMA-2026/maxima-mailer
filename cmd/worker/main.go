package main

import (
	"log"
	"mailer-api/internal/config"
	"mailer-api/internal/queue"
	// "mailer-api/internal/scheduler"

	"github.com/joho/godotenv"
	// "github.com/robfig/cron/v3"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
 	}

	config.ConnectToDB()
	config.InitResend()

	err := config.ConnectRedis()

	if err != nil {
		log.Fatal("Redis connection failed:", err)
	}

	queue.StartConsumer()
}

// func main() {
// 	if err := godotenv.Load(); err != nil {
// 		log.Println("Warning: .env file not found, using environment variables")
// 	}

// 	config.ConnectToDB()

// 	c := cron.New()

// 	if err := scheduler.Register(c); err != nil {
// 		log.Fatal(err)
// 	}

// 	log.Println("Worker Started...")

// 	select{}
// }