package usecases

import (
	"context"
	"fmt"
	"os"
	"sync"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/internal/application/dto"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/internal/domain/repositories"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/pkg/utils"
	"github.com/google/uuid"
)

type RecommendationUsecaseV2 struct {
	repo         repositories.TripRepositoryV2
	placeService *PlaceService
}

func NewRecommendationUsecaseV2(repo repositories.TripRepositoryV2, placeService *PlaceService) *RecommendationUsecaseV2 {
	return &RecommendationUsecaseV2{
		repo:         repo,
		placeService: placeService,
	}
}

func (u *RecommendationUsecaseV2) GenerateRecommendationsV2(
	req dto.RecommendationRequestV2,
) ([]dto.RecommendationResponseV3, error) {

	promptTemplate := utils.MustReadPrompt("internal/resources/prompts/recommendation_prompt.txt")

	centerLat, centerLon, _ := utils.ResolveLatLon(req.Location)
	if centerLat == "" {
		centerLat = "0"
	}
	if centerLon == "" {
		centerLon = "0"
	}

	prompt := fmt.Sprintf(
		promptTemplate,
		req.Title,
		req.Category,
		req.Location,
		centerLat,
		centerLon,
	)

	model := os.Getenv("OPENROUTER_MODEL")
	if model == "" {
		model = "gpt-4o-mini"
	}

	results, _, err := u.repo.GenerateRecommendations(prompt, model)
	if err != nil {
		return nil, err
	}

	// Dedup by name
	seen := map[string]bool{}
	var filtered []map[string]interface{}
	for _, r := range results {
		name := fmt.Sprintf("%v", r["name"])
		if !seen[name] {
			seen[name] = true
			filtered = append(filtered, r)
		}
	}

	var out []dto.RecommendationResponseV3
	var mu sync.Mutex
	var wg sync.WaitGroup

	unsplash := utils.NewUnsplashConfig(os.Getenv("UNSPLASH_ACCESS_KEY"))

	sem := make(chan struct{}, 5)

	for _, item := range filtered {
		wg.Add(1)
		go func(data map[string]interface{}) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			name := fmt.Sprintf("%v", data["name"])
			address := fmt.Sprintf("%v", data["address"])

			placeData, err := u.placeService.GetOrEnrichPlace(context.Background(), name, req.Location)

			var latStr, lonStr, addrStr, nameStr, urlStr, photoURL, ratingStr, totalRatingsStr, reviewStr string

			if err == nil && placeData != nil {
				latStr = fmt.Sprintf("%.6f", placeData.Latitude)
				lonStr = fmt.Sprintf("%.6f", placeData.Longitude)
				addrStr = placeData.Address
				nameStr = placeData.Name
				urlStr = placeData.GoogleMapsURL
				ratingStr = fmt.Sprintf("%.1f", placeData.Rating)
				totalRatingsStr = fmt.Sprintf("%d", placeData.UserRatingsTotal)
				reviewStr = placeData.TopReview

				if len(placeData.Photos) > 0 {
					photoURL = placeData.Photos[0].PublicURL
				}
			} else {
				fmt.Printf("[PlaceService] Error getting details for '%s': %v\n", name, err)
			}

			if latStr == "" || lonStr == "" || latStr == "0" || lonStr == "0" {
				fmt.Printf("[Skipped] Failed to resolve coordinates for '%s'\n", name)
				return
			}

			if photoURL == "" {
				uPhoto, err := unsplash.SearchPhoto(name)
				if err == nil && uPhoto != "" {
					photoURL = uPhoto
				} else {
					photoURL = "https://images.unsplash.com/photo-1507525428034-b723cf961d3e?w=800&q=80"
				}
			}

			finalName := nameStr
			if finalName == "" {
				finalName = name
			}
			finalAddress := addrStr
			if finalAddress == "" {
				finalAddress = address
			}
			finalURL := urlStr
			if finalURL == "" {
				finalURL = fmt.Sprintf("%v", data["google_maps_url"])
			}

			respItem := dto.RecommendationResponseV3{
				UUID:                       uuid.NewString(),
				Name:                       finalName,
				Time:                       fmt.Sprintf("%v", data["time"]),
				Title:                      fmt.Sprintf("%v", data["title"]),
				Category:                   req.Category,
				Address:                    finalAddress,
				AddressDetail:              fmt.Sprintf("%v", data["address_detail"]),
				GoogleMapsUrl:              finalURL,
				CostEstimate:               fmt.Sprintf("%v", data["cost"]),
				DistanceKM:                 fmt.Sprintf("%v", data["distance_km"]),
				TransportationCostEstimate: fmt.Sprintf("%v", data["transportation_cost_estimate"]),
				Vehicle:                    fmt.Sprintf("%v", data["vehicle"]),
				Notes:                      fmt.Sprintf("%v", data["notes"]),
				Lat:                        latStr,
				Lon:                        lonStr,
				PhotoURL:                   photoURL,
				Rating:                     ratingStr,
				UserRatingsTotal:           totalRatingsStr,
				Review:                     reviewStr,
			}

			mu.Lock()
			out = append(out, respItem)
			mu.Unlock()
		}(item)
	}

	wg.Wait()
	return out, nil
}
