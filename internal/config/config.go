package config

import (
	"log"
	"os"

	"://github.com"
)

// Config holds all application settings loaded from environment variables
type Config struct {
	Port          string
	MongoURI      string
	DBName        string
	JWTSecret     string
	JWTExpiresIn  string
	KafkaBrokers  string
	KafkaTopic    string
	RedisAddr     string
	EmailFrom     string
	EmailPassword string
	SMTPHost      string
	SMTPPort      string
}

// LoadConfig reads the .env file (if present) and returns a populated Config struct
func LoadConfig() *Config {
	// Load .env file if it exists; ignore error in production where host injects env vars
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading environment variables directly from system")
	}

	return &Config{
		Port:          getEnv("PORT", "8080"),
		MongoURI:      getEnv("DB_URI", ""),
		DBName:        getEnv("DB_NAME", "mac11_db"),
		JWTSecret:     getEnv("JWT_SECRET", "super-secret-change-me"),
		JWTExpiresIn:  getEnv("JWT_EXPIRES_IN", "24h"),
		KafkaBrokers:  getEnv("KAFKA_BROKERS", "localhost:9092"),
		KafkaTopic:    getEnv("KAFKA_TOPIC", "subscription-events"),
		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		EmailFrom:     getEnv("EMAIL_FROM", ""),
		EmailPassword: getEnv("EMAIL_PASSWORD", ""),
		SMTPHost:      getEnv("SMTP_HOST", "://gmail.com"),
		SMTPPort:      getEnv("SMTP_PORT", "587"),
	}
}

// getEnv fetches an environment variable or returns a safe fallback default
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists && value != "" {
		return value
	}
	return fallback
}
