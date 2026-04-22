package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/tapiaw38/coren-app-be/internal/platform/config"
)

func initConfig() error {
	if err := godotenv.Load(".env"); err != nil {
		log.Println("No .env file found, reading from environment")
	}

	cfg := &config.ConfigurationService{
		AppName: getEnv("APP_NAME", "coren-app-be"),
		ServerConfig: config.ServerConfig{
			GinMode:   config.GinModeServer(getEnv("GIN_MODE", "release")),
			Port:      getEnv("PORT", "8085"),
			JWTSecret: getEnv("JWT_SECRET", "secret"),
		},
		DBConfig: config.DBConfig{
			DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/coren-app-db?sslmode=disable"),
		},
		ServicesConfig: config.ServicesConfig{
			AuthAPIURL: getEnv("AUTH_API_URL", "http://localhost:8082"),
		},
	}

	config.InitConfigService(cfg)
	return nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
