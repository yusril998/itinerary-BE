package usecases

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"sync"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/internal/application/dto"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/internal/domain/repositories"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/pkg/utils"
)

type DetailItinerary struct {
	repo         repositories.TripRepositoryV2
	placeService *PlaceService
}

func NewDetailUsecase(repo repositories.TripRepositoryV2, placeService *PlaceService) *DetailItinerary {
	return &DetailItinerary{
		repo:         repo,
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

	results, _, err := u.repo.GenerateDetailFromPrompt(prompt, model)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, fmt.Errorf("AI tidak mengembalikan detail hotel")
	}

	r := results[0]

	name := fmt.Sprintf("%v", r["name"])
	location := fmt.Sprintf("%v", r["location"])
	description := fmt.Sprintf("%v", r["description"])
	checkin := fmt.Sprintf("%v", r["checkin"])
	checkout := fmt.Sprintf("%v", r["checkout"])
	reviewSummary := fmt.Sprintf("%v", r["review_summary"])

	var rating float64
	if v, ok := r["rating"].(float64); ok {
		rating = v
	}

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

			if v, ok := m["distance_km"].(float64); ok {
				na.DistanceKm = v
			}

			switch v := m["estimated_travel_time_minutes"].(type) {
			case float64:
				na.EstimatedTravelTimeMinutes = int(v)
			case int:
				na.EstimatedTravelTimeMinutes = v
			}

			if v, ok := m["rating"].(float64); ok {
				na.Rating = v
			}

			switch v := m["review_count"].(type) {
			case float64:
				na.ReviewCount = int(v)
			case int:
				na.ReviewCount = v
			}

			nearby = append(nearby, na)
		}
	}

	placeData, err := u.placeService.GetOrEnrichPlace(context.Background(), name, location)

	var mainPhotoURLs []string
	var mainGoogleMapsURL string
	var mainLat, mainLon float64
	var reviewCount int
	userReviews := []dto.ReviewResponse{}

	if err == nil && placeData != nil {
		mainLat = placeData.Latitude
		mainLon = placeData.Longitude
		mainGoogleMapsURL = placeData.GoogleMapsURL
		if placeData.UserRatingsTotal > 0 {
			reviewCount = placeData.UserRatingsTotal
		}

		for _, r := range placeData.Reviews {
			userReviews = append(userReviews, dto.ReviewResponse{
				AuthorName:      r.AuthorName,
				AuthorURL:       r.AuthorURL,
				ProfilePhotoURL: r.ProfilePhotoURL,
				Rating:          r.Rating,
				RelativeTime:    r.RelativeTimeDescription,
				Text:            r.Text,
				Time:            r.Time,
			})
		}

		maxPhotos := 6
		if len(placeData.Photos) < maxPhotos {
			maxPhotos = len(placeData.Photos)
		}
		for i := 0; i < maxPhotos; i++ {
			mainPhotoURLs = append(mainPhotoURLs, placeData.Photos[i].PublicURL)
		}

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

	searchLocation := location
	cityRegex := regexp.MustCompile(`(?i)(?:kota|kabupaten|kab\.?)\s+([a-zA-Z\s]+)`)
	if matches := cityRegex.FindStringSubmatch(location); len(matches) > 0 {
		searchLocation = matches[0]
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, 5)

	for i := range nearby {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			item := &nearby[idx]
			pData, err := u.placeService.GetOrEnrichPlace(context.Background(), item.Name, searchLocation)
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

	out := &dto.DetailResponse{
		Name:              name,
		Location:          location,
		Description:       description,
		Website:           websitePtr,
		Phone:             phonePtr,
		Checkin:           checkin,
		Checkout:          checkout,
		Rating:            rating,
		ReviewCount:       reviewCount,
		ReviewSummary:     reviewSummary,
		Reviews:           userReviews,
		NearbyAttractions: nearby,
		PhotoURLs:         mainPhotoURLs,
		Lat:               mainLat,
		Lon:               mainLon,
		GoogleMapsURL:     mainGoogleMapsURL,
	}

	return out, nil
}
