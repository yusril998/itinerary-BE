package usecases

import (
	"fmt"
	"os"
	"sync"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/application/dto"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/repositories"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/pkg/utils"
	"github.com/redis/go-redis/v9"
)

type DetailItinerary struct {
	repo        repositories.TripRepositoryV2
	RedisClient *redis.Client
}

func NewDetailUsecase(repo repositories.TripRepositoryV2, redisClient *redis.Client) *DetailItinerary {
	return &DetailItinerary{
		repo:        repo,
		RedisClient: redisClient,
	}
}

func (u *DetailItinerary) GenerateDetail(req dto.DetailRequest) (*dto.DetailResponse, error) {
	promptTemplate := utils.MustReadPrompt("internal/resources/prompts/detail_itinerary_prompt.txt")
	prompt := fmt.Sprintf(promptTemplate, req.Name, req.Location)

	model := os.Getenv("OPENROUTER_MODEL")
	if model == "" {
		model = "gpt-4o-mini"
	}

	// panggil repo -> hasil: []map[string]interface{}
	results, _, err := u.repo.GenerateDetailFromPrompt(prompt, model)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, fmt.Errorf("AI tidak mengembalikan detail hotel")
	}

	// kita pakai item pertama
	r := results[0]

	// --- mapping field scalar ---
	name := fmt.Sprintf("%v", r["name"])
	location := fmt.Sprintf("%v", r["location"])
	description := fmt.Sprintf("%v", r["description"])
	checkin := fmt.Sprintf("%v", r["checkin"])
	checkout := fmt.Sprintf("%v", r["checkout"])
	reviewSummary := fmt.Sprintf("%v", r["review_summary"])

	// rating (biasanya float64 dari json.Unmarshal)
	var rating float64
	if v, ok := r["rating"].(float64); ok {
		rating = v
	}

	// website & phone bisa null -> pointer
	var websitePtr *string
	if v, ok := r["website"]; ok && v != nil {
		s := fmt.Sprintf("%v", v)
		if s != "" && s != "<nil>" {
			websitePtr = &s
		}
	}

	var phonePtr *string
	if v, ok := r["phone"]; ok && v != nil {
		s := fmt.Sprintf("%v", v)
		if s != "" && s != "<nil>" {
			phonePtr = &s
		}
	}

	// --- mapping nearby_attractions ---
	var nearby []dto.NearbyAttractionResponse

	if rawNearby, ok := r["nearby_attractions"].([]interface{}); ok {
		for _, item := range rawNearby {
			m, ok := item.(map[string]interface{})
			if !ok {
				continue
			}

			na := dto.NearbyAttractionResponse{
				Name:        fmt.Sprintf("%v", m["name"]),
				Category:    fmt.Sprintf("%v", m["category"]),
				Description: fmt.Sprintf("%v", m["description"]),
			}

			// distance_km
			if v, ok := m["distance_km"].(float64); ok {
				na.DistanceKm = v
			}

			// estimated_travel_time_minutes
			switch v := m["estimated_travel_time_minutes"].(type) {
			case float64:
				na.EstimatedTravelTimeMinutes = int(v)
			case int:
				na.EstimatedTravelTimeMinutes = v
			}

			// rating
			if v, ok := m["rating"].(float64); ok {
				na.Rating = v
			}

			// review_count
			switch v := m["review_count"].(type) {
			case float64:
				na.ReviewCount = int(v)
			case int:
				na.ReviewCount = v
			}

			nearby = append(nearby, na)
		}
	}

	// Google Places Integration
	gp := utils.NewGooglePlacesConfig(os.Getenv("GOOGLE_PLACES_API_KEY"), u.RedisClient)

	// 1. Enrich Main Place
	mainQuery := fmt.Sprintf("%s, %s", name, location)
	mainPlaceID, err := gp.SearchPlaceID(mainQuery)
	var mainPhotoURLs []string
	var mainGoogleMapsURL string
	var mainLat, mainLon float64

	if err == nil {
		details, err := gp.GetPlaceDetails(mainPlaceID)
		if err == nil {
			mainLat = details.Result.Geometry.Location.Lat
			mainLon = details.Result.Geometry.Location.Lng
			mainGoogleMapsURL = details.Result.URL
			
			// Get up to 6 photos
			maxPhotos := 6
			if len(details.Result.Photos) < maxPhotos {
				maxPhotos = len(details.Result.Photos)
			}
			for i := 0; i < maxPhotos; i++ {
				mainPhotoURLs = append(mainPhotoURLs, gp.GetPhotoURL(details.Result.Photos[i].PhotoReference, 800))
			}

			// Update fields if available
			if details.Result.Website != "" {
				w := details.Result.Website
				websitePtr = &w
			}
			if details.Result.FormattedPhoneNumber != "" {
				p := details.Result.FormattedPhoneNumber
				phonePtr = &p
			}
			if details.Result.Rating > 0 {
				rating = details.Result.Rating
			}
		}
	}

	// 2. Enrich Nearby Attractions
	var wg sync.WaitGroup
	sem := make(chan struct{}, 5) // Concurrency limit

	for i := range nearby {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			item := &nearby[idx]
			query := fmt.Sprintf("%s, %s", item.Name, location) // Use main location context
			placeID, err := gp.SearchPlaceID(query)
			if err == nil {
				details, err := gp.GetPlaceDetails(placeID)
				if err == nil {
					item.Lat = details.Result.Geometry.Location.Lat
					item.Lon = details.Result.Geometry.Location.Lng
					item.GoogleMapsURL = details.Result.URL
					if len(details.Result.Photos) > 0 {
						item.PhotoURL = gp.GetPhotoURL(details.Result.Photos[0].PhotoReference, 800)
					}
					if details.Result.Rating > 0 {
						item.Rating = details.Result.Rating
					}
					if details.Result.UserRatingsTotal > 0 {
						item.ReviewCount = details.Result.UserRatingsTotal
					}
				}
			}
		}(i)
	}
	wg.Wait()

	// --- susun DTO output ---
	out := &dto.DetailResponse{
		Name:              name,
		Location:          location,
		Description:       description,
		Website:           websitePtr,
		Phone:             phonePtr,
		Checkin:           checkin,
		Checkout:          checkout,
		Rating:            rating,
		ReviewSummary:     reviewSummary,
		NearbyAttractions: nearby,
		PhotoURLs:         mainPhotoURLs,
		Lat:               mainLat,
		Lon:               mainLon,
		GoogleMapsURL:     mainGoogleMapsURL,
	}

	return out, nil
}
