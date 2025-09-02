package config

import (
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/rs/zerolog/log"
)

type Config struct {
	DBHost           string
	DBPort           string
	DBUser           string
	DBPassword       string
	DBName           string
	DBSSLMode        string
	JWTSecret        string
	JWTAccessExpiry  time.Duration
	JWTRefreshExpiry time.Duration
	AppPort          string
	UploadDir        string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Warn().Err(err).Msg("No .env file found, using defaults or env vars")
	}

	cfg := &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "password"),
		DBName:     getEnv("DB_NAME", "restapi_db"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),
		JWTSecret:  getEnv("JWT_SECRET", "secret"),
		AppPort:    getEnv("APP_PORT", "8080"),
		UploadDir:  getEnv("UPLOAD_DIR", "./uploads"),
	}

	accessExp := getEnv("JWT_ACCESS_EXPIRY", "15m")
	refreshExp := getEnv("JWT_REFRESH_EXPIRY", "7d")
	var err error
	cfg.JWTAccessExpiry, err = time.ParseDuration(accessExp)
	if err != nil {
		log.Fatal().Err(err).Msg("Invalid JWT_ACCESS_EXPIRY")
	}
	cfg.JWTRefreshExpiry, err = time.ParseDuration(refreshExp)
	if err != nil {
		log.Fatal().Err(err).Msg("Invalid JWT_REFRESH_EXPIRY")
	}

	return cfg
}

func getEnv(key, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}