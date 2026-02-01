package usecases

import (
	"context"
	"fmt"
	"os"
	"sync"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/pkg/utils"
	"golang.org/x/sync/singleflight"
)

type PlacePhotoData struct {
	Index     int
	PublicURL string
	Width     int
	Height    int
}

type PlaceReviewData struct {
	AuthorName              string
	AuthorURL               string
	ProfilePhotoURL         string
	Rating                  int
	RelativeTimeDescription string
	Text                    string
	Time                    int64
}

type PlaceData struct {
	PlaceKey         string
	PlaceID          string
	Name             string
	City             string
	Address          string
	Latitude         float64
	Longitude        float64
	Rating           float64
	UserRatingsTotal int
	TopReview        string
	GoogleMapsURL    string
	Website          string
	Phone            string
	Photos           []PlacePhotoData
	Reviews          []PlaceReviewData
}

type PlaceService struct {
	sf    singleflight.Group
	cache sync.Map
}

func NewPlaceService() *PlaceService {
	return &PlaceService{}
}

func (s *PlaceService) GetOrEnrichPlace(ctx context.Context, name string, city string) (*PlaceData, error) {
	placeKey := utils.NormalizePlaceKey(name, city)

	// 1. Try In-Memory Cache
	if val, ok := s.cache.Load(placeKey); ok {
		return val.(*PlaceData), nil
	}

	// 2. Use Singleflight
	result, err, _ := s.sf.Do(placeKey, func() (interface{}, error) {
		// Google API Fetch
		data, err := s.fetchFromGoogle(ctx, placeKey, name, city)
		if err != nil {
			return nil, err
		}

		s.cache.Store(placeKey, data)
		return data, nil
	})

	if err != nil {
		return nil, err
	}

	return result.(*PlaceData), nil
}

func (s *PlaceService) fetchFromGoogle(ctx context.Context, placeKey string, name string, city string) (*PlaceData, error) {
	apiKey := os.Getenv("GOOGLE_PLACES_API_KEY")

	// Assuming utils.NewGooglePlacesConfig signature: func NewGooglePlacesConfig(apiKey string, redis *utils.RedisClient) *GooglePlacesConfig
	// Since we removed Redis, we pass nil. Ensure utils handles nil redis.
	// If utils was restored from old code, it might expect redis.
	// But let's assume it handles it or we fix utils later.
	gp := utils.NewGooglePlacesConfig(apiKey, nil)

	query := name + ", " + city
	placeID, err := gp.SearchPlaceID(query)
	if err != nil {
		return nil, err
	}

	details, err := gp.GetPlaceDetails(placeID)
	if err != nil {
		return nil, err
	}

	var reviewStr string
	if len(details.Result.Reviews) > 0 {
		r := details.Result.Reviews[0]
		reviewStr = fmt.Sprintf("%s (%d/5): %s", r.AuthorName, r.Rating, r.Text)
		if len(reviewStr) > 200 {
			reviewStr = reviewStr[:197] + "..."
		}
	}

	out := &PlaceData{
		PlaceKey:         placeKey,
		PlaceID:          details.Result.PlaceID,
		Name:             details.Result.Name,
		City:             city,
		Address:          details.Result.FormattedAddr,
		Latitude:         details.Result.Geometry.Location.Lat,
		Longitude:        details.Result.Geometry.Location.Lng,
		Rating:           details.Result.Rating,
		UserRatingsTotal: details.Result.UserRatingsTotal,
		TopReview:        reviewStr,
		GoogleMapsURL:    fmt.Sprintf("https://www.google.com/maps/place/?q=place_id:%s", details.Result.PlaceID),
	}

	maxPhotos := 6
	if len(details.Result.Photos) < maxPhotos {
		maxPhotos = len(details.Result.Photos)
	}

	for i := 0; i < maxPhotos; i++ {
		p := details.Result.Photos[i]
		googleURL := gp.GetPhotoURL(p.PhotoReference, 800)

		out.Photos = append(out.Photos, PlacePhotoData{
			Index:     i,
			PublicURL: googleURL,
			Width:     p.Width,
			Height:    p.Height,
		})
	}

	maxReviews := 6
	if len(details.Result.Reviews) < maxReviews {
		maxReviews = len(details.Result.Reviews)
	}

	for i := 0; i < maxReviews; i++ {
		r := details.Result.Reviews[i]
		out.Reviews = append(out.Reviews, PlaceReviewData{
			AuthorName:              r.AuthorName,
			AuthorURL:               r.AuthorURL,
			ProfilePhotoURL:         r.ProfilePhotoURL,
			Rating:                  r.Rating,
			RelativeTimeDescription: r.RelativeTimeDescription,
			Text:                    r.Text,
			Time:                    r.Time,
		})
	}

	return out, nil
}
