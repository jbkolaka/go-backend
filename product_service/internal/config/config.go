package config

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port   string
	AppEnv string
	DBPath string

	AuthServiceURL string
	JWT            JWTConfig
	RabbitMQ       RabbitMQConfig
	ElasticSearch  ElasticSearchConfig
}

type JWTConfig struct {
	SecretKey     string
	AccessExpiry  time.Duration
	RefreshExpiry time.Duration
	Issuer        string
}

type RabbitMQConfig struct {
	Host     string
	Port     string
	Username string
	Password string
}

type ElasticSearchConfig struct {
	Host string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	return &Config{
		Port:           getEnv("PORT", "8081"),
		AppEnv:         getEnv("APP_ENV", "local"),
		DBPath:         getEnv("DB_PATH", "./products.db"),
		AuthServiceURL: getEnv("AUTH_SERVICE_URL", "http://localhost:8080"),
		JWT: JWTConfig{
			SecretKey:     getEnv("JWT_SECRET", "your-super-secret-key-change-in-production"),
			AccessExpiry:  parseDuration(getEnv("JWT_ACCESS_EXPIRY", "24h")),
			RefreshExpiry: parseDuration(getEnv("JWT_REFRESH_EXPIRY", "168h")),
			Issuer:        getEnv("JWT_ISSUER", "product-microservice"),
		},
		RabbitMQ: RabbitMQConfig{
			Host:     getEnv("RABBITMQ_HOST", "localhost"),
			Port:     getEnv("RABBITMQ_PORT", "5672"),
			Username: getEnv("RABBITMQ_USERNAME", "guest"),
			Password: getEnv("RABBITMQ_PASSWORD", "guest"),
		},
		ElasticSearch: ElasticSearchConfig{
			Host: getEnv("ELASTICSEARCH_HOST", "localhost:9200"),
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
		return 24 * time.Hour
	}
	return duration
}
