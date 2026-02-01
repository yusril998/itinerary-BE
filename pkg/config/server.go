package config

import "github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/pkg/utils"

type ServerConfig struct {
	Url         string
	Host        string
	Port        string
	Environment string
	AppMetadata AppMetadataConfig
}

type AppMetadataConfig struct {
	Name string
}

func InitServerConfig() *ServerConfig {
	return &ServerConfig{
		Url:         utils.GetEnv("APP_URL", "http://localhost:8000"),
		Host:        utils.GetEnv("SERVER_HOST", "localhost"),
		Port:        utils.GetEnv("SERVER_PORT", "8080"),
		Environment: utils.GetEnv("ENVIRONMENT", "development"),
		AppMetadata: AppMetadataConfig{
			Name: utils.GetEnv("APP_NAME", "Itinerary AI"),
		},
	}
}
