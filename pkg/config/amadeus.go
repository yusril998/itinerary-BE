package config

import "github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/pkg/utils"

type AmadeusConfig struct {
	Key     string
	Secret  string
	BaseURL string
}

func InitAmadeusConfig() *AmadeusConfig {
	return &AmadeusConfig{
		Key:     utils.GetEnv("AMADEUS_CLIENT_ID", ""),
		Secret:  utils.GetEnv("AMADEUS_CLIENT_SECRET", ""),
		BaseURL: utils.GetEnv("AMADEUS_BASE_URL", "https://test.api.amadeus.com"),
	}
}
