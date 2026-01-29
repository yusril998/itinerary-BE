package usecases

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/entities"
	domainRepo "github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/repositories"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/infrastructure/repositories"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/pkg/utils"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
	"gorm.io/gorm"
)

type PlacePhotoData struct {
	Index     int
	PublicURL string
	Width     int
	Height    int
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
}

type PlaceService struct {
	repo        domainRepo.PlaceRepository
	redisClient *redis.Client
	s3Client    *utils.S3Client
	sf          singleflight.Group
}

func NewPlaceService(db *gorm.DB, redisClient *redis.Client) *PlaceService {
	s3Client, err := utils.NewS3Client()
	if err != nil {
		fmt.Printf("Warning: Failed to initialize S3 client: %v\n", err)
	}

	return &PlaceService{
		repo:        repositories.NewPlaceRepository(db),
		redisClient: redisClient,
		s3Client:    s3Client,
	}
}

func (s *PlaceService) getCacheTTL() time.Duration {
	baseTTL := 60 * time.Minute // Default Production
	env := os.Getenv("ENVIRONMENT")
	if env == "development" {
		baseTTL = 30 * time.Minute
	}

	// Override from ENV if set
	if ttlStr := os.Getenv("PLACE_CACHE_TTL_MINUTES"); ttlStr != "" {
		if val, err := strconv.Atoi(ttlStr); err == nil && val > 0 {
			baseTTL = time.Duration(val) * time.Minute
		}
	}

	// Add Jitter (±10%) to prevent cache stampede
	jitterPercent := 0.1
	jitter := time.Duration(float64(baseTTL) * jitterPercent * (rand.Float64()*2 - 1))
	return baseTTL + jitter
}

func (s *PlaceService) getFreshnessThreshold() time.Duration {
	baseThreshold := 7 * 24 * time.Hour // Default Production (7 days)
	env := os.Getenv("ENVIRONMENT")
	if env == "development" {
		baseThreshold = 24 * time.Hour
	}

	// Override from ENV if set
	if freshStr := os.Getenv("PLACE_DATA_FRESHNESS_HOURS"); freshStr != "" {
		if val, err := strconv.Atoi(freshStr); err == nil && val > 0 {
			baseThreshold = time.Duration(val) * time.Hour
		}
	}

	return baseThreshold
}

func (s *PlaceService) GetOrEnrichPlace(ctx context.Context, name string, city string) (*PlaceData, error) {
	placeKey := utils.NormalizePlaceKey(name, city)

	// 1. Try Cache First (Fast Path)
	if s.redisClient != nil {
		cacheKey := "place:cache:" + placeKey
		if val, err := s.redisClient.Get(ctx, cacheKey).Result(); err == nil && val != "" {
			var cached PlaceData
			if err := json.Unmarshal([]byte(val), &cached); err == nil {
				return &cached, nil
			}
		}
	}

	// 2. Use Singleflight to prevent Thundering Herd on DB/API
	// If 1000 users request "Bali" at once, only ONE request will execute the logic below.
	// The other 999 will wait and share the same result.
	result, err, _ := s.sf.Do(placeKey, func() (interface{}, error) {
		// Double-check cache inside singleflight (in case another flight just finished)
		if s.redisClient != nil {
			cacheKey := "place:cache:" + placeKey
			if val, err := s.redisClient.Get(ctx, cacheKey).Result(); err == nil && val != "" {
				var cached PlaceData
				if err := json.Unmarshal([]byte(val), &cached); err == nil {
					return &cached, nil
				}
			}
		}

		// DB Lookup
		place, err := s.repo.GetByPlaceKey(ctx, placeKey)
		if err != nil {
			return nil, err
		}

		if place != nil {
			photos, err := s.repo.GetPhotosByPlaceID(ctx, place.PlaceID)
			if err != nil {
				return nil, err
			}
			data := s.mapToPlaceData(place, photos)

			if time.Since(place.LastVerifiedAt) < s.getFreshnessThreshold() {
				s.cachePlace(ctx, placeKey, data)
				return data, nil
			}

			s.cachePlace(ctx, placeKey, data)
			go s.refreshPlaceAsync(placeKey, name, city, place.PlaceID)
			return data, nil
		}

		// Google API Fetch
		data, err := s.fetchFromGoogleAndPersist(ctx, placeKey, name, city, "")
		if err != nil {
			return nil, err
		}

		s.cachePlace(ctx, placeKey, data)
		return data, nil
	})

	if err != nil {
		return nil, err
	}

	return result.(*PlaceData), nil
}

func (s *PlaceService) mapToPlaceData(place *entities.Place, photos []entities.PlacePhoto) *PlaceData {
	out := &PlaceData{
		PlaceKey:         place.PlaceKey,
		PlaceID:          place.PlaceID,
		Name:             place.Name,
		City:             place.City,
		Address:          place.Address,
		Latitude:         place.Latitude,
		Longitude:        place.Longitude,
		Rating:           place.Rating,
		UserRatingsTotal: place.UserRatingsTotal,
		TopReview:        place.TopReview,
	}

	for _, p := range photos {
		out.Photos = append(out.Photos, PlacePhotoData{
			Index:     p.PhotoIndex,
			PublicURL: p.PublicURL,
			Width:     p.Width,
			Height:    p.Height,
		})
	}

	return out
}

func (s *PlaceService) cachePlace(ctx context.Context, placeKey string, data *PlaceData) {
	if s.redisClient == nil || data == nil {
		return
	}
	b, err := json.Marshal(data)
	if err != nil {
		return
	}
	cacheKey := "place:cache:" + placeKey
	s.redisClient.Set(ctx, cacheKey, string(b), s.getCacheTTL())
}

func (s *PlaceService) refreshPlaceAsync(placeKey string, name string, city string, knownPlaceID string) {
	// Use Singleflight for refresh too. Key prefixed to avoid collision with main fetch.
	// This prevents spawning multiple refresh goroutines for the same place.
	go func() {
		_, _, _ = s.sf.Do("refresh:"+placeKey, func() (interface{}, error) {
			ctx := context.Background()
			data, err := s.fetchFromGoogleAndPersist(ctx, placeKey, name, city, knownPlaceID)
			if err == nil && data != nil {
				s.cachePlace(ctx, placeKey, data)
			}
			return nil, nil
		})
	}()
}

func (s *PlaceService) fetchFromGoogleAndPersist(ctx context.Context, placeKey string, name string, city string, knownPlaceID string) (*PlaceData, error) {
	apiKey := os.Getenv("GOOGLE_PLACES_API_KEY")
	gp := utils.NewGooglePlacesConfig(apiKey, s.redisClient)

	var placeID string
	var err error

	if knownPlaceID != "" {
		placeID = knownPlaceID
	} else {
		query := name + ", " + city
		placeID, err = gp.SearchPlaceID(query)
		if err != nil {
			return nil, err
		}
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

	place := &entities.Place{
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
		Source:           "google",
		LastVerifiedAt:   time.Now(),
	}

	if err := s.repo.UpsertPlace(ctx, place); err != nil {
		return nil, err
	}

	var photos []entities.PlacePhoto
	maxPhotos := 6
	if len(details.Result.Photos) < maxPhotos {
		maxPhotos = len(details.Result.Photos)
	}

	for i := 0; i < maxPhotos; i++ {
		p := details.Result.Photos[i]
		googleURL := gp.GetPhotoURL(p.PhotoReference, 800)

		storageProvider := "external"
		storagePath := ""
		publicURL := googleURL

		if s.s3Client != nil {
			resp, err := http.Get(googleURL)
			if err == nil && resp.StatusCode == 200 {
				imgData, err := io.ReadAll(resp.Body)
				resp.Body.Close()

				if err == nil {
					// Optimize image: resize to 800px width, quality 85, JPEG format
					optimizedData, errOpt := utils.OptimizeImage(imgData, 800, 85)
					if errOpt == nil {
						imgData = optimizedData
					} else {
						fmt.Printf("Warning: Failed to optimize image %s: %v. Using original.\n", googleURL, errOpt)
					}

					key := fmt.Sprintf("places/%s/photos/%d.jpg", place.PlaceID, i)
					s3URL, err := s.s3Client.UploadFile(ctx, key, imgData, "image/jpeg")
					if err == nil {
						storageProvider = "s3"
						storagePath = key
						publicURL = s3URL
					} else {
						fmt.Printf("Error uploading photo to S3: %v\n", err)
					}
				}
			}
		}

		photos = append(photos, entities.PlacePhoto{
			PlaceID:              place.PlaceID,
			PhotoIndex:           i,
			GooglePhotoReference: p.PhotoReference,
			StorageProvider:      storageProvider,
			StoragePath:          storagePath,
			PublicURL:            publicURL,
			Width:                p.Width,
			Height:               p.Height,
			Source:               "google",
		})
	}

	if err := s.repo.ReplacePhotos(ctx, place.PlaceID, photos); err != nil {
		return nil, err
	}

	return s.mapToPlaceData(place, photos), nil
}
