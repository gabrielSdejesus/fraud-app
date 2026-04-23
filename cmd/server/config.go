package main

import (
	"os"
)

type Config struct {
	DBURL      string
	OllamaURL  string
	ServerPort string
}

func LoadConfig() *Config {
	return &Config{
		DBURL:      getEnv("DB_URL", "postgres://user:password@localhost:5432/fraud_db?sslmode=disable"),
		OllamaURL:  getEnv("OLLAMA_URL", "http://ollama:11434"),
		ServerPort: getEnv("SERVER_PORT", "8085"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
