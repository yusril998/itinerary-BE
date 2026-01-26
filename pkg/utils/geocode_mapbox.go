package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// 1. Definisikan Struktur JSON Respons Mapbox
// Kita hanya mengambil field yang dibutuhkan saja (features, place_name, center, message)
type MapboxResponse struct {
	Features []struct {
		PlaceName string    `json:"place_name"`
		Center    []float64 `json:"center"` // [longitude, latitude]
	} `json:"features"`
	Message string `json:"message"` // Untuk menangkap pesan error jika token salah
}

// Struct untuk hasil balikan fungsi kita (agar rapi)
type CoordinateResult struct {
	PlaceFound string
	Longitude  float64
	Latitude   float64
}

// Fungsi GetCoordinates
func GetCoordinates(placeName, cityName, accessToken string) (string, string, error) {
	lat, lon, _, err := GetCoordinatesAndAddress(placeName, cityName, accessToken)
	return lat, lon, err
}

// Fungsi GetCoordinatesAndAddress
func GetCoordinatesAndAddress(placeName, cityName, accessToken string) (string, string, string, error) {
	// Gabungkan nama tempat dan kota
	query := fmt.Sprintf("%s, %s", placeName, cityName)

	// Encode URL (sama seperti urllib.parse.quote)
	encodedQuery := url.QueryEscape(query)

	// Base URL
	baseURL := fmt.Sprintf("https://api.mapbox.com/geocoding/v5/mapbox.places/%s.json", encodedQuery)

	// Bangun Query Parameters
	u, err := url.Parse(baseURL)
	if err != nil {
		return "", "", "", err
	}
	params := url.Values{}
	params.Add("access_token", accessToken)
	params.Add("limit", "1")
	params.Add("types", "poi,address")
	u.RawQuery = params.Encode()

	// Setup HTTP Client (dengan timeout agar tidak hang selamanya)
	client := &http.Client{Timeout: 10 * time.Second}

	// Lakukan Request GET
	resp, err := client.Get(u.String())
	if err != nil {
		return "", "", "", fmt.Errorf("gagal melakukan request: %v", err)
	}
	defer resp.Body.Close()

	// Decode JSON
	var mapboxResp MapboxResponse
	if err := json.NewDecoder(resp.Body).Decode(&mapboxResp); err != nil {
		return "", "", "", fmt.Errorf("gagal parsing JSON: %v", err)
	}

	// Cek Error dari API (misal token salah)
	if mapboxResp.Message != "" {
		return "", "", "", fmt.Errorf("mapbox API Error: %s", mapboxResp.Message)
	}

	// Cek apakah features ada isinya
	if len(mapboxResp.Features) > 0 {
		feature := mapboxResp.Features[0]
		lat := fmt.Sprintf("%.6f", feature.Center[1])
		lon := fmt.Sprintf("%.6f", feature.Center[0])
		return lat, lon, feature.PlaceName, nil
	}

	return "", "", "", fmt.Errorf("lokasi tidak ditemukan untuk: %s", query)
}
