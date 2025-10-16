package repositories

import "github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/entities"

type TripRepositoryV2 interface {
	// GenerateTripPlan mengirim prompt ke LLM dan mem-parsing hasil JSON menjadi entity domain.
	GenerateTripPlan(prompt string, model string) (*entities.TripPlan, string, error)
}
