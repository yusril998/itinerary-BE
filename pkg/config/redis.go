package config

import "github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/pkg/utils"

type RedisConfig struct {
	Host     string
	Port     string
	Password string
}

func InitRedisConfig() *RedisConfig {
	return &RedisConfig{
		Host:     utils.GetEnv("REDIS_HOST", "localhost"),
		Port:     utils.GetEnv("REDIS_PORT", "6380"),
		Password: utils.GetEnv("REDIS_PASSWORD", ""),
	}
}
