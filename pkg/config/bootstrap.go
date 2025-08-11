package config

import (
	"log"

	"github.com/joho/godotenv"
)

type Config struct {
	Server     ServerConfig
	Database   DatabaseConfig
	OpenRouter OpenRouterConfig
	JWT        JWTConfig
	Redis      RedisConfig
}

func Load() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	return &Config{
		Server:     *InitServerConfig(),
		Database:   *InitDatabaseConfig(),
		OpenRouter: *InitOpenRouterConfig(),
		JWT:        *InitJWTConfig(),
		Redis:      *InitRedisConfig(),
	}
}
