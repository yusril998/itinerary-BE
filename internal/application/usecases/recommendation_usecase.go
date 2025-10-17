package usecases

import (
	"fmt"
	"os"
	"time"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/application/dto"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/repositories"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/pkg/utils"
	"github.com/google/uuid"
)

type RecommendationUsecaseV2 struct {
	repo repositories.TripRepositoryV2
}

func NewRecommendationUsecaseV2(repo repositories.TripRepositoryV2) *RecommendationUsecaseV2 {
	return &RecommendationUsecaseV2{repo: repo}
}

func (u *RecommendationUsecaseV2) GenerateRecommendationsV2(req dto.RecommendationRequestV2) ([]dto.RecommendationResponseV2, error) {
	promptTemplate := utils.MustReadPrompt("internal/resources/prompts/recommendation_prompt.txt")
	now := time.Now().UTC().Format(time.RFC3339)
	prompt := fmt.Sprintf(promptTemplate, req.Title, now)

	model := os.Getenv("OPENROUTER_MODEL")
	if model == "" {
		model = "gpt-4o-mini"
	}

	results, _, err := u.repo.GenerateRecommendations(prompt, model)
	if err != nil {
		return nil, err
	}

	var out []dto.RecommendationResponseV2
	for _, r := range results {
		out = append(out, dto.RecommendationResponseV2{
			UUID:    uuid.New().String(),
			Name:    fmt.Sprintf("%v", r["name"]),
			Address: fmt.Sprintf("%v", r["address"]),
			Cost:    fmt.Sprintf("%v", r["cost"]),
		})
	}

	return out, nil
}
