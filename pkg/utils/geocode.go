package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// extract name/address from Google Maps link
func extractQueryFromGoogleMapsURL(link string) string {
	if !strings.Contains(link, "google.com/maps") {
		return link
	}

	u, err := url.Parse(link)
	if err != nil {
		return link
	}

	q := u.Query().Get("q")
	if q != "" {
		return q
	}

	return link
}

// ResolveLatLon resolves latitude and longitude from a Google Maps URL using OpenStreetMap Nominatim.
func ResolveLatLon(googleMapsURL string) (string, string, error) {
	query := extractQueryFromGoogleMapsURL(googleMapsURL)
	q := url.QueryEscape(query)

	apiURL := fmt.Sprintf("https://nominatim.openstreetmap.org/search?q=%s&format=json&limit=1", q)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return "", "", err
	}

	// Nominatim requires a valid User-Agent
	req.Header.Set("User-Agent", "ItineraryAI/1.0 (contact: your-email@example.com)")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	var data []struct {
		Lat string `json:"lat"`
		Lon string `json:"lon"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", "", err
	}

	if len(data) == 0 {
		return "", "", fmt.Errorf("location not found for: %s", query)
	}

	return data[0].Lat, data[0].Lon, nil
}
