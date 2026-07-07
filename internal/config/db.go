package config

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB 

func ConnectToDB() {
	dsn := mustGetEnv("DB_URL")

	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	}

	if Mode == "dev" {
		log.Println("Currently running in development mode - Full Logs Transparency")
		gormConfig.Logger = logger.Default.LogMode(logger.Info)
	} else {
		log.Println("Currently Running in production mode")
	}

	var err error 
	DB, err = gorm.Open(postgres.Open(dsn), gormConfig)

	if err != nil {
		log.Fatal("Failed to connect to databse!\n", err)
	}

	log.Println("Successfully connected to PostgreSQL")
}

