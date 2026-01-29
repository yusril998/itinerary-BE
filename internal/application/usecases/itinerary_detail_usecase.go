package usecases

import (
	"context"
	"fmt"
	"os"
	"sync"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/application/dto"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/repositories"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/pkg/utils"
	"github.com/redis/go-redis/v9"
)

type DetailItinerary struct {
	repo         repositories.TripRepositoryV2
	RedisClient  *redis.Client
	placeService *PlaceService
}

func NewDetailUsecase(repo repositories.TripRepositoryV2, redisClient *redis.Client, placeService *PlaceService) *DetailItinerary {
	return &DetailItinerary{
		repo:         repo,
		RedisClient:  redisClient,
		placeService: placeService,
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

	// Google Places Integration via PlaceService
	// 1. Enrich Main Place
	placeData, err := u.placeService.GetOrEnrichPlace(context.Background(), name, location)

	var mainPhotoURLs []string
	var mainGoogleMapsURL string
	var mainLat, mainLon float64

	if err == nil && placeData != nil {
		mainLat = placeData.Latitude
		mainLon = placeData.Longitude
		mainGoogleMapsURL = placeData.GoogleMapsURL

		// Get up to 6 photos
		maxPhotos := 6
		if len(placeData.Photos) < maxPhotos {
			maxPhotos = len(placeData.Photos)
		}
		for i := 0; i < maxPhotos; i++ {
			mainPhotoURLs = append(mainPhotoURLs, placeData.Photos[i].PublicURL)
		}

		// Update fields if available
		if placeData.Website != "" {
			w := placeData.Website
			websitePtr = &w
		}
		if placeData.Phone != "" {
			p := placeData.Phone
			phonePtr = &p
		}
		if placeData.Rating > 0 {
			rating = placeData.Rating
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
			pData, err := u.placeService.GetOrEnrichPlace(context.Background(), item.Name, location)
			if err == nil && pData != nil {
				item.Lat = pData.Latitude
				item.Lon = pData.Longitude
				item.GoogleMapsURL = pData.GoogleMapsURL
				if len(pData.Photos) > 0 {
					item.PhotoURL = pData.Photos[0].PublicURL
				}
				if pData.Rating > 0 {
					item.Rating = pData.Rating
				}
				if pData.UserRatingsTotal > 0 {
					item.ReviewCount = pData.UserRatingsTotal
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
