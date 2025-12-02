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

func (u *RecommendationUsecaseV2) GenerateRecommendationsV2(req dto.RecommendationRequestV2) ([]dto.RecommendationResponseV3, error) {
	promptTemplate := utils.MustReadPrompt("internal/resources/prompts/recommendation_prompt.txt")
	now := time.Now().UTC().Format(time.RFC3339)
	prompt := fmt.Sprintf(promptTemplate, req.Title, req.Category, req.Location, now)

	model := os.Getenv("OPENROUTER_MODEL")
	if model == "" {
		model = "gpt-4o-mini"
	}

	results, _, err := u.repo.GenerateRecommendations(prompt, model)
	if err != nil {
		return nil, err
	}

	var out []dto.RecommendationResponseV3
	for _, r := range results {

		lat, lon, err := utils.ResolveLatLon(fmt.Sprintf("%v", r["google_maps_url"]))
		if err != nil {
			fmt.Println("ERROR:", err)
		} else {
			fmt.Println("LAT:", lat)
			fmt.Println("LON:", lon)
		}

		if lat == "" || lon == "" {
			lat = fmt.Sprintf("%v", r["lat"])
			lon = fmt.Sprintf("%v", r["lon"])
		}

		out = append(out, dto.RecommendationResponseV3{
			UUID:                       uuid.New().String(),
			Name:                       fmt.Sprintf("%v", r["name"]),
			Time:                       fmt.Sprintf("%v", r["time"]),
			Title:                      fmt.Sprintf("%v", r["title"]),
			Category:                   req.Category,
			Address:                    fmt.Sprintf("%v", r["address"]),
			AddressDetail:              fmt.Sprintf("%v", r["address_detail"]),
			GoogleMapsUrl:              fmt.Sprintf("%v", r["google_maps_url"]),
			CostEstimate:               fmt.Sprintf("%v", r["cost"]),
			DistanceKM:                 fmt.Sprintf("%v", r["distance_km"]),
			TransportationCostEstimate: fmt.Sprintf("%v", r["transportation_cost_estimate"]),
			Vehicle:                    fmt.Sprintf("%v", r["vehicle"]),
			Notes:                      fmt.Sprintf("%v", r["notes"]),
			Lat:                        lat,
			Lon:                        lon,
		})
	}

	return out, nil
}
