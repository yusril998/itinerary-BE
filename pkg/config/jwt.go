package config

import "github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/pkg/utils"

type JWTConfig struct {
	Secret             string
	AccessTokenExpire  int
	RefreshTokenExpire int
}

func InitJWTConfig() *JWTConfig {
	return &JWTConfig{
		Secret:             utils.GetEnv("JWT_SECRET", "your-super-secret-jwt-key"),
		AccessTokenExpire:  utils.GetEnvAsInt("ACCESS_TOKEN_EXPIRED", 3600),   // 1 hour
		RefreshTokenExpire: utils.GetEnvAsInt("REFRESH_TOKEN_EXPIRED", 86400), // 24 hours
	}
}
