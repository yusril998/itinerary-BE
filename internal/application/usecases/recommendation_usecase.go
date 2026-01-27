package usecases

import (
	"fmt"
	"os"
	"sync"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/application/dto"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/repositories"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/pkg/utils"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type RecommendationUsecaseV2 struct {
	repo        repositories.TripRepositoryV2
	RedisClient *redis.Client
}

func NewRecommendationUsecaseV2(repo repositories.TripRepositoryV2, redisClient *redis.Client) *RecommendationUsecaseV2 {
	return &RecommendationUsecaseV2{
		repo:        repo,
		RedisClient: redisClient,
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

	// Initialize Google Places Config
	gp := utils.NewGooglePlacesConfig(os.Getenv("GOOGLE_PLACES_API_KEY"), u.RedisClient)
	unsplash := utils.NewUnsplashConfig(os.Getenv("UNSPLASH_ACCESS_KEY"))

	// Worker Pool: Limit concurrent requests
	// Google Places API has higher limits than OSM, so we can increase concurrency slightly.
	sem := make(chan struct{}, 5)

	for _, item := range filtered {
		wg.Add(1)
		go func(data map[string]interface{}) {
			defer wg.Done()
			sem <- struct{}{}        // Acquire token
			defer func() { <-sem }() // Release token

			name := fmt.Sprintf("%v", data["name"])
			address := fmt.Sprintf("%v", data["address"])

			// Google Places Integration
			// 1. Search Place ID
			placeQuery := fmt.Sprintf("%s, %s", name, req.Location)
			placeID, err := gp.SearchPlaceID(placeQuery)

			var latStr, lonStr, addrStr, nameStr, urlStr, photoURL, ratingStr, totalRatingsStr, reviewStr string
			var latVal, lonVal float64

			if err == nil {
				// 2. Get Place Details
					details, err := gp.GetPlaceDetails(placeID)
					if err == nil {
						latVal = details.Result.Geometry.Location.Lat
						lonVal = details.Result.Geometry.Location.Lng
						latStr = fmt.Sprintf("%.6f", latVal)
						lonStr = fmt.Sprintf("%.6f", lonVal)
						addrStr = details.Result.FormattedAddr
						nameStr = details.Result.Name
						urlStr = details.Result.URL
						ratingStr = fmt.Sprintf("%.1f", details.Result.Rating)
						totalRatingsStr = fmt.Sprintf("%d", details.Result.UserRatingsTotal)
						
						if len(details.Result.Reviews) > 0 {
							r := details.Result.Reviews[0]
							reviewStr = fmt.Sprintf("%s (%d/5): %s", r.AuthorName, r.Rating, r.Text)
							if len(reviewStr) > 200 {
								reviewStr = reviewStr[:197] + "..."
							}
						}

						if len(details.Result.Photos) > 0 {
							photoURL = gp.GetPhotoURL(details.Result.Photos[0].PhotoReference, 800)
						}
					} else {
					fmt.Printf("[GooglePlaces] Error getting details for '%s': %v\n", name, err)
				}
			} else {
				// Fallback: try searching with just the name if specific location fails
						placeID, err = gp.SearchPlaceID(name)
						if err == nil {
							details, err := gp.GetPlaceDetails(placeID)
							if err == nil {
								latVal = details.Result.Geometry.Location.Lat
								lonVal = details.Result.Geometry.Location.Lng
								latStr = fmt.Sprintf("%.6f", latVal)
								lonStr = fmt.Sprintf("%.6f", lonVal)
								addrStr = details.Result.FormattedAddr
								nameStr = details.Result.Name
								urlStr = details.Result.URL
								ratingStr = fmt.Sprintf("%.1f", details.Result.Rating)
								totalRatingsStr = fmt.Sprintf("%d", details.Result.UserRatingsTotal)
								
								if len(details.Result.Reviews) > 0 {
									r := details.Result.Reviews[0]
									reviewStr = fmt.Sprintf("%s (%d/5): %s", r.AuthorName, r.Rating, r.Text)
									if len(reviewStr) > 200 {
										reviewStr = reviewStr[:197] + "..."
									}
								}

								if len(details.Result.Photos) > 0 {
									photoURL = gp.GetPhotoURL(details.Result.Photos[0].PhotoReference, 800)
								}
							}
						} else {
					fmt.Printf("[GooglePlaces] Place not found for '%s': %v\n", name, err)
				}
			}

			// Validate coordinates. If Google Places failed, skip or use AI data?
			// User instruction: "Pastikan bahwa logika rekomendasi menghasilkan hasil yang konsisten dan akurat dengan memanfaatkan data dari Google Places API."
			// User also said: "Lokasi dengan lat/lon = '0' TIDAK akan ditampilkan di peta" in the prompt.
			// So if we fail to get coordinates, we should probably skip it to ensure quality.

			if latStr == "" || lonStr == "" || latStr == "0" || lonStr == "0" {
				// Attempt to use AI provided address as fallback?
				// But user wants "data dari Google Places API (bukan dari AI) sebagai sumber kebenaran akhir".
				// So if GP fails, we might want to discard.
				// However, strictly discarding might result in too few recommendations.
				// Let's stick to the behavior: if no coords, skip.
				fmt.Printf("[Skipped] Failed to resolve coordinates for '%s'\n", name)
				return
			}

			// Unsplash Fallback
			if photoURL == "" {
				uPhoto, err := unsplash.SearchPhoto(name)
				if err == nil && uPhoto != "" {
					photoURL = uPhoto
				} else {
					// Default fallback image if both fail?
					// User said: "jika null atau spaces tidak ada foto maka ambil unsplash"
					// If Unsplash also fails, it will remain empty or we can set a placeholder.
					// For now, let's set a default placeholder if user wants robust UI.
					// But user only mentioned Unsplash.
					// Let's stick to empty string or maybe a generic travel photo if Unsplash fails.
					// I'll leave it empty or user provided URL in frontend logic: "https://images.unsplash.com/photo-1507525428034-b723cf961d3e?w=800&q=80"
					// I will use that default if Unsplash fails.
					photoURL = "https://images.unsplash.com/photo-1507525428034-b723cf961d3e?w=800&q=80"
				}
			}

			// Use Google Places data if available, otherwise fallback to AI data (which shouldn't happen if we skip empty coords)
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

// Deprecated: resolveCoordinates is replaced by Google Places API integration
func (u *RecommendationUsecaseV2) resolveCoordinates_OLD(
	name, address, location string,
) (string, string, string, error) {
	// ... (implementation removed)
	return "", "", "", nil
}
