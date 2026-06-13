package config

import (
	"live-coding/internal/domain/model"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Service  model.ServiceConfig
	Database model.DatabaseConfig
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("warning: error load .env file")
	}

	servicePort, err := strconv.Atoi(os.Getenv("SERVICE_PORT"))
	if err != nil {
		servicePort = 8000
	}

	// timeoutStr := os.Getenv("SERVICE_TIMEOUT")
	// serviceTimeout, err := time.ParseDuration(timeoutStr)
	// if err != nil {
	// 	serviceTimeout = 5 * time.Second
	// }

	return &Config{
		Service: model.ServiceConfig{
			ServiceName: os.Getenv("SERVICE_NAME"),
			ServicePort: servicePort,
			// ServiceTimeout: serviceTimeout,
		},
		Database: model.DatabaseConfig{
			DatabaseHost:     os.Getenv("DATABASE_HOST"),
			DatabasePort:     os.Getenv("DATABASE_PORT"),
			DatabaseName:     os.Getenv("DATABASE_NAME"),
			DatabaseUser:     os.Getenv("DATABASE_USER"),
			DatabasePassword: os.Getenv("DATABASE_PASSWORD"),
		},
	}
}
