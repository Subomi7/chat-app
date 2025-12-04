package config

import (
    "log"
    "os"

    "github.com/joho/godotenv"
)

type Config struct {
    Port     string
    MongoURI string
    DBName   string
}

func LoadConfig() Config {
    // Load .env file if present
    if err := godotenv.Load(); err != nil {
        log.Println("No .env file found, relying on system environment variables")
    }

    return Config{
        Port:     getEnv("PORT", "3000"),
        MongoURI: getEnv("MONGO_URI", ""),
        DBName:   getEnv("DB_NAME", "chatapp"),
    }
}

func getEnv(key, fallback string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return fallback
}
