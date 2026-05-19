package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort string
	AppEnv  string
	DBPath  string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file", err)
	}

	return &Config{
		AppPort: getEnv("APP_PORT", "8080"),
		AppEnv:  getEnv("APP_ENV", "development"),
		DBPath:  getEnv("DB_PATH", "./notes.db"),
	}
}

func getEnv(key, fallback string) string {
	if value, exits := os.LookupEnv(key); exits {
		return value
	}

	return fallback
}
