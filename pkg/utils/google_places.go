package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type GooglePlacesConfig struct {
	APIKey      string
	RedisClient *redis.Client
}

type GooglePlaceTextSearchResponse struct {
	Results []struct {
		PlaceID              string `json:"place_id"`
		Name                 string `json:"name"`
		FormattedAddr        string `json:"formatted_address"`
		FormattedPhoneNumber string `json:"formatted_phone_number"`
		Website              string `json:"website"`
		Geometry             struct {
			Location struct {
				Lat float64 `json:"lat"`
				Lng float64 `json:"lng"`
			} `json:"location"`
		} `json:"geometry"`
	} `json:"results"`
	Status string `json:"status"`
}

type GooglePlacePhoto struct {
	PhotoReference string `json:"photo_reference"`
	Height         int    `json:"height"`
	Width          int    `json:"width"`
}

type GooglePlaceReview struct {
	AuthorName              string `json:"author_name"`
	AuthorURL               string `json:"author_url"`
	Language                string `json:"language"`
	OriginalLanguage        string `json:"original_language"`
	ProfilePhotoURL         string `json:"profile_photo_url"`
	Rating                  int    `json:"rating"`
	RelativeTimeDescription string `json:"relative_time_description"`
	Text                    string `json:"text"`
	Time                    int64  `json:"time"`
	Translated              bool   `json:"translated"`
}

type GooglePlaceDetailsResponse struct {
	Result struct {
		PlaceID              string `json:"place_id"`
		Name                 string `json:"name"`
		FormattedAddr        string `json:"formatted_address"`
		FormattedPhoneNumber string `json:"formatted_phone_number"`
		Website              string `json:"website"`
		Geometry             struct {
			Location struct {
				Lat float64 `json:"lat"`
				Lng float64 `json:"lng"`
			} `json:"location"`
		} `json:"geometry"`
		Rating           float64             `json:"rating"`
		UserRatingsTotal int                 `json:"user_ratings_total"`
		Reviews          []GooglePlaceReview `json:"reviews"`
		OpeningHours     struct {
			WeekdayText []string `json:"weekday_text"`
			OpenNow     bool     `json:"open_now"`
		} `json:"opening_hours"`
		Photos []GooglePlacePhoto `json:"photos"`
		URL    string             `json:"url"`
		BusinessStatus string     `json:"business_status"`
	} `json:"result"`
	Status string `json:"status"`
}

func NewGooglePlacesConfig(apiKey string, redisClient *redis.Client) *GooglePlacesConfig {
	return &GooglePlacesConfig{
		APIKey:      apiKey,
		RedisClient: redisClient,
	}
}

// SearchPlaceID searches for a place using Text Search and returns the first result's Place ID.
func (c *GooglePlacesConfig) SearchPlaceID(query string) (string, error) {
	// Gunakan timeout pendek (200ms) untuk Redis agar tidak blocking jika Redis down/lambat
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	cacheKey := "google_place_id:" + query

	// 1. Check Cache
	if c.RedisClient != nil {
		val, err := c.RedisClient.Get(ctx, cacheKey).Result()
		if err == nil {
			if val == "NOT_FOUND" {
				return "", fmt.Errorf("place not found (cached)")
			}
			if val != "" {
				return val, nil
			}
		}
	}

	endpoint := "https://maps.googleapis.com/maps/api/place/textsearch/json"
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("query", query)
	q.Set("key", c.APIKey)
	u.RawQuery = q.Encode()

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(u.String())
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result GooglePlaceTextSearchResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	if result.Status != "OK" && result.Status != "ZERO_RESULTS" {
		return "", fmt.Errorf("google places api error: %s", result.Status)
	}

	if len(result.Results) == 0 {
		// Cache negative result for 24 hours to save API costs on repeated bad queries
		if c.RedisClient != nil {
			go func() {
				ctxBg := context.Background()
				c.RedisClient.Set(ctxBg, cacheKey, "NOT_FOUND", 24*time.Hour)
			}()
		}
		return "", fmt.Errorf("place not found")
	}

	placeID := result.Results[0].PlaceID

	// 2. Set Cache (7 days for Place ID mapping)
	if c.RedisClient != nil {
		// Gunakan context baru & goroutine untuk set agar tidak menghambat response time
		go func() {
			ctxBg := context.Background()
			c.RedisClient.Set(ctxBg, cacheKey, placeID, 168*time.Hour)
		}()
	}

	return placeID, nil
}

// GetPlaceDetails retrieves details for a given Place ID.
func (c *GooglePlacesConfig) GetPlaceDetails(placeID string) (*GooglePlaceDetailsResponse, error) {
	// Gunakan timeout pendek (200ms) untuk Redis
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	cacheKey := "google_place_details:" + placeID

	// 1. Check Cache
	if c.RedisClient != nil {
		val, err := c.RedisClient.Get(ctx, cacheKey).Result()
		if err == nil && val != "" {
			var result GooglePlaceDetailsResponse
			if err := json.Unmarshal([]byte(val), &result); err == nil {
				return &result, nil
			}
		}
	}

	endpoint := "https://maps.googleapis.com/maps/api/place/details/json"
	u, err := url.Parse(endpoint)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("place_id", placeID)
	// fields: specify fields to save cost/latency.
	// We only request what we map in PlaceData struct.
	// Basic: name, formatted_address, geometry, photos, url, place_id
	// Contact: formatted_phone_number, website, opening_hours
	// Atmosphere: rating, user_ratings_total, reviews
	q.Set("fields", "name,formatted_address,geometry,photos,url,place_id,formatted_phone_number,website,opening_hours,rating,user_ratings_total,reviews,business_status")
	q.Set("key", c.APIKey)
	u.RawQuery = q.Encode()

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(u.String())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result GooglePlaceDetailsResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if result.Status != "OK" {
		return nil, fmt.Errorf("google places api error: %s", result.Status)
	}

	// 2. Set Cache (48 hours for details)
	if c.RedisClient != nil {
		go func() {
			if data, err := json.Marshal(result); err == nil {
				ctxBg := context.Background()
				c.RedisClient.Set(ctxBg, cacheKey, string(data), 48*time.Hour)
			}
		}()
	}

	return &result, nil
}

// InvalidatePlaceDetailsCache removes the cached details for a place.
func (c *GooglePlacesConfig) InvalidatePlaceDetailsCache(placeID string) {
	if c.RedisClient != nil {
		cacheKey := "google_place_details:" + placeID
		c.RedisClient.Del(context.Background(), cacheKey)
	}
}

// GetPhotoURL generates the URL for a place photo.
func (c *GooglePlacesConfig) GetPhotoURL(photoReference string, maxWidth int) string {
	return fmt.Sprintf("https://maps.googleapis.com/maps/api/place/photo?maxwidth=%d&photo_reference=%s&key=%s", maxWidth, photoReference, c.APIKey)
}

// CalculateDistance calculates distance between two points in km using Haversine formula.
func CalculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371 // Earth radius in km

	dLat := (lat2 - lat1) * (math.Pi / 180.0)
	dLon := (lon2 - lon1) * (math.Pi / 180.0)

	lat1Rad := lat1 * (math.Pi / 180.0)
	lat2Rad := lat2 * (math.Pi / 180.0)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Sin(dLon/2)*math.Sin(dLon/2)*math.Cos(lat1Rad)*math.Cos(lat2Rad)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c
}

// ParseFloatSafe parses string to float64, returns 0 if error
func ParseFloatSafe(s string) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return f
}
