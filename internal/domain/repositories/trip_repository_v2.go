package repositories

import "github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/internal/domain/entities"

type TripRepositoryV2 interface {
	GenerateTripPlan(prompt string, model string) (*entities.TripPlan, string, error)
	GenerateRecommendations(prompt string, model string) ([]map[string]interface{}, string, error)
	GenerateDetailFromPrompt(prompt string, model string) ([]map[string]interface{}, string, error)
}
