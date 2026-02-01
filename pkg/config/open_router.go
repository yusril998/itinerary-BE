package config

import (
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/pkg/utils"
)

type OpenRouterConfig struct {
	ModelName   string  `json:"model_name"`
	APIKey      string  `json:"-"`
	BaseURL     string  `json:"base_url"`
	Temperature float64 `json:"temperature"`
	//idk what else
}

func InitOpenRouterConfig() *OpenRouterConfig {

	return &OpenRouterConfig{
		APIKey:      utils.GetEnv("OPENROUTER_API_KEY", ""),
		BaseURL:     utils.GetEnv("OPENROUTER_BASE_URL", "https://api.openrouter.ai/v1"),
		ModelName:   utils.GetEnv("OPENROUTER_MODEL_NAME", ""),
		Temperature: utils.GetEnvAsFloat64("OPENROUTER_TEMPERATURE", 0.7),
	}
}
