package config

import (
	"log"

	"github.com/joho/godotenv"
)

type Config struct {
	Server     ServerConfig
	OpenRouter OpenRouterConfig
}

func Load() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found")
	}

	return &Config{
		Server:     *InitServerConfig(),
		OpenRouter: *InitOpenRouterConfig(),
	}
}
