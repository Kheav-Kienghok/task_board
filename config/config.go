package config

import (
	"log"
	"os"
	"sync"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	GinMode     string
	DatabaseURL string
	LogLevel    string
}

var (
	config *Config
	once   sync.Once
)

// getEnvWithDefault returns the environment variable value or a default if not set
func GetEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func Load() *Config {
	once.Do(func() {
		// Load .env file
		err := godotenv.Load("config/.env")
		if err != nil {
			log.Println("No .env file found, using system environment variables")
		}

		// Load values from env with defaults
		config = &Config{
			Port:        GetEnv("PORT", "8080"),
			GinMode:     GetEnv("GIN_MODE", "release"),
			DatabaseURL: GetEnv("DATABASE_URL", "postgres://user:password@localhost:5432/task_board"),
			LogLevel:    GetEnv("LOG_LEVEL", "INFO"),
		}
	})

	return config
}
