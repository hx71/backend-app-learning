package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// DefaultAppVersion adalah versi default API yang juga bisa di-override saat build (-ldflags).
var DefaultAppVersion = "1.0.0"

type Config struct {
	Port         string
	AppVersion   string
	DBConnection string
	DBHost       string
	DBPort       string
	DBUser       string
	DBPass       string
	DBName       string
	DBSSLMode    string
	DatabaseURL  string
	JWTSecret    string
	FrontendURL  string
}

func Load() Config {
	// Load .env jika ada; jika tidak ada, gunakan environment variable sistem
	_ = godotenv.Load()

	cfg := Config{
		Port:         getEnv("PORT", "8080"),
		AppVersion:   getEnv("APP_VERSION", DefaultAppVersion),
		DBConnection: getEnv("DB_CONNECTION", "postgres"),
		DBHost:       getEnv("DB_HOST", "localhost"),
		DBPort:       getEnv("DB_PORT", "5432"),
		DBUser:       getEnv("DB_USER", "postgres"),
		DBPass:       getEnv("DB_PASS", "postgres"),
		DBName:       getEnv("DB_NAME", "miniblog"),
		DBSSLMode:    getEnv("DB_SSLMODE", "disable"),
		JWTSecret:    getEnv("JWT_SECRET", "super-secret-change-in-production"),
		FrontendURL:  getEnv("FRONTEND_URL", "http://localhost:8001"),
	}

	cfg.DatabaseURL = fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=Asia/Jakarta",
		cfg.DBHost, cfg.DBUser, cfg.DBPass, cfg.DBName, cfg.DBPort, cfg.DBSSLMode,
	)

	return cfg
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
