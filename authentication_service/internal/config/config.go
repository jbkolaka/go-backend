package config

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port     string
	AppEnv   string
	DBPath   string
	GrpcPort string

	JWT      JWTConfig
	Email    EmailConfig
	RabbitMQ RabbitMQConfig
}

type JWTConfig struct {
	SecretKey     string
	AccessExpiry  time.Duration
	RefreshExpiry time.Duration
	Issuer        string
}

type EmailConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

type RabbitMQConfig struct {
	Host     string
	Port     string
	Username string
	Password string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	return &Config{
		Port:     getEnv("PORT", "8080"),
		AppEnv:   getEnv("APP_ENV", "local"),
		DBPath:   getEnv("DB_PATH", "./auth.db"),
		GrpcPort: getEnv("GRPC_PORT", ":50051"),
		JWT: JWTConfig{
			SecretKey:     getEnv("JWT_SECRET", "your-super-secret-key-change-in-production"),
			AccessExpiry:  parseDuration(getEnv("JWT_ACCESS_EXPIRY", "24h")),
			RefreshExpiry: parseDuration(getEnv("JWT_REFRESH_EXPIRY", "168h")),
			Issuer:        getEnv("JWT_ISSUER", "auth-microservice"),
		},
		Email: EmailConfig{
			Host:     getEnv("SMTP_HOST", ""),
			Port:     getEnv("SMTP_PORT", "587"),
			Username: getEnv("SMTP_USERNAME", ""),
			Password: getEnv("SMTP_PASSWORD", ""),
			From:     getEnv("SMTP_FROM", ""),
		},
		RabbitMQ: RabbitMQConfig{
			Host:     getEnv("RABBITMQ_HOST", "localhost"),
			Port:     getEnv("RABBITMQ_PORT", "5672"),
			Username: getEnv("RABBITMQ_USERNAME", "guest"),
			Password: getEnv("RABBITMQ_PASSWORD", "guest"),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func parseDuration(value string) time.Duration {
	duration, err := time.ParseDuration(value)
	if err != nil {
		log.Printf("Failed to parse duration %s: %v, using default", value, err)
		if value == "24h" || value == "" {
			return 24 * time.Hour
		}
		if value == "168h" {
			return 168 * time.Hour
		}
		return 24 * time.Hour
	}
	return duration
}