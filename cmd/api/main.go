package main

import (
	"fmt"
	"log"

	"mailer-api/internal/config"
	"mailer-api/internal/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	config.LoadServerConfig()
	config.ConnectToDB()
	config.InitResend()

	router := gin.Default()

	routes.RegisterRoutes(router)

	if config.Mode == "dev" {
		fmt.Printf("Server started at http://localhost%s\n", config.Port)
	}

	if err := router.Run(config.Port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
