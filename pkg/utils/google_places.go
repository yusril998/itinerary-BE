package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type GooglePlacesConfig struct {
	APIKey string
}

type GooglePlaceTextSearchResponse struct {
	Results []struct {
		PlaceID      string `json:"place_id"`
		Name         string `json:"name"`
		FormattedAddr string `json:"formatted_address"`
		Geometry     struct {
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

type GooglePlaceDetailsResponse struct {
	Result struct {
		PlaceID      string `json:"place_id"`
		Name         string `json:"name"`
		FormattedAddr string `json:"formatted_address"`
		Geometry     struct {
			Location struct {
				Lat float64 `json:"lat"`
				Lng float64 `json:"lng"`
			} `json:"location"`
		} `json:"geometry"`
		Rating       float64 `json:"rating"`
		UserRatingsTotal int `json:"user_ratings_total"`
		OpeningHours struct {
			WeekdayText []string `json:"weekday_text"`
			OpenNow     bool     `json:"open_now"`
		} `json:"opening_hours"`
		Photos []GooglePlacePhoto `json:"photos"`
		URL    string             `json:"url"`
	} `json:"result"`
	Status string `json:"status"`
}

func NewGooglePlacesConfig(apiKey string) *GooglePlacesConfig {
	return &GooglePlacesConfig{
		APIKey: apiKey,
	}
}

// SearchPlaceID searches for a place using Text Search and returns the first result's Place ID.
func (c *GooglePlacesConfig) SearchPlaceID(query string) (string, error) {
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
		return "", fmt.Errorf("place not found")
	}

	return result.Results[0].PlaceID, nil
}

// GetPlaceDetails retrieves details for a given Place ID.
func (c *GooglePlacesConfig) GetPlaceDetails(placeID string) (*GooglePlaceDetailsResponse, error) {
	endpoint := "https://maps.googleapis.com/maps/api/place/details/json"
	u, err := url.Parse(endpoint)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("place_id", placeID)
	// fields: specify fields to save cost/latency if needed, but for now we take what we defined in struct
	// q.Set("fields", "name,rating,formatted_address,geometry,opening_hours,url,place_id")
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

	return &result, nil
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