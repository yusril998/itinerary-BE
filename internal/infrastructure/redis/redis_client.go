package redis

import (
	"log"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-SHARED/shared/config"

	"github.com/redis/go-redis/v9"
)

func InitClient(cfg config.RedisConfig) *redis.Client {
	options := &redis.Options{
		Addr: cfg.Host + ":" + cfg.Port,
		DB:   0,
	}
	if cfg.Password != "" {
		options.Password = cfg.Password
	}
	client := redis.NewClient(options)

	log.Println("Redis connection established successfully at " + options.Addr)

	return client
}
