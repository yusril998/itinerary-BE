package utils

import (
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"strconv"
	"sync"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/entities"
	"github.com/go-resty/resty/v2"
)

// ---------------------------------------------------------
// 1. In-Memory Cache (Enterprise Optimization)
// ---------------------------------------------------------
type GeoResult struct {
	Lat     string
	Lon     string
	Address string
}

var (
	geoCache sync.Map // Thread-safe map for caching coordinates
)

// ---------------------------------------------------------
// 2. Safe Structs (Enterprise Safety)
// ---------------------------------------------------------
type NominatimResult struct {
	Lat         string `json:"lat"`
	Lon         string `json:"lon"`
	DisplayName string `json:"display_name"`
}

// ---------------------------------------------------------
// 3. Shared HTTP Client (Enterprise Reliability)
// ---------------------------------------------------------
func newResilientClient() *resty.Client {
	// ✅ USER REQUEST: "tetap pertahankan client set header"
	return resty.New().
		// SetTimeout(5 * time.Second). // User requested to disable timeout
		// SetRetryCount(3).
		// SetRetryWaitTime(200*time.Millisecond).
		// SetRetryMaxWaitTime(2*time.Second).
		SetHeader("User-Agent", "TripPlannerV2/1.0")
}

// func AddCoordinatesToPlanV2(it *entities.Itinerary) {
// 	client := resty.New()
// 	client.SetHeader("User-Agent", "TripPlannerV2/1.0")

// 	for di := range it.Days {
// 		for ii := range it.Days[di].Items {
// 			item := &it.Days[di].Items[ii]
// 			// skip kalau sudah ada lat/lon atau tidak ada alamat
// 			if item.Address == "" || (item.Lat != "0" && item.Lon != "0") {
// 				continue
// 			}
// 			query := url.QueryEscape(item.Address)
// 			osmURL := fmt.Sprintf("https://nominatim.openstreetmap.org/search?q=%s&format=json&limit=1", query)

// 			resp, err := client.R().Get(osmURL)
// 			if err != nil || resp.StatusCode() != 200 {
// 				continue
// 			}

// 			var result []map[string]interface{}
// 			if err := json.Unmarshal(resp.Body(), &result); err != nil {
// 				continue
// 			}

// 			lat := result[0]["lat"]
// 			lon := result[0]["lon"]
// 			item.Lat = fmt.Sprintf("%.6f", lat)
// 			item.Lon = fmt.Sprintf("%.6f", lon)

// 			if item.Name == "" {
// 				item.Name = item.Title
// 			}
// 		}
// 	}
// }

func AddCoordinatesToPlanV2(it *entities.Itinerary) {
	// Semaphore to limit concurrency (Worker Pool Pattern Lite)
	sem := make(chan struct{}, 5)
	var wg sync.WaitGroup

	for di := range it.Days {
		for ii := range it.Days[di].Items {
			item := &it.Days[di].Items[ii]

			// Skip if lat/lon already exists or address is empty
			if item.Address == "" || (item.Lat != "0" && item.Lat != "" && item.Lon != "0" && item.Lon != "") {
				continue
			}

			wg.Add(1)
			go func(itm *entities.ItinItem) {
				defer wg.Done()
				sem <- struct{}{}        // Acquire token
				defer func() { <-sem }() // Release token

				// Use the shared robust function
				lat, lon, _, err := GetCoordinatesOSMAndAddress(itm.Address)
				if err != nil {
					log.Printf("[Geocoding] Failed for '%s': %v", itm.Address, err)
					return
				}
				itm.Lat = lat
				itm.Lon = lon
			}(item)
		}
	}
	wg.Wait()
}

func GetCoordinatesOSM(address string) (string, string, error) {
	lat, lon, _, err := GetCoordinatesOSMAndAddress(address)
	return lat, lon, err
}

func GetCoordinatesOSMAndAddress(address string) (string, string, string, error) {
	// 1. Check Cache
	if val, ok := geoCache.Load(address); ok {
		res := val.(GeoResult)
		return res.Lat, res.Lon, res.Address, nil
	}

	client := newResilientClient()

	query := url.QueryEscape(address)
	osmURL := fmt.Sprintf("https://nominatim.openstreetmap.org/search?q=%s&format=json&limit=1", query)

	resp, err := client.R().Get(osmURL)
	if err != nil || resp.StatusCode() != 200 {
		return "", "", "", fmt.Errorf("failed to fetch coordinates: status %d", resp.StatusCode())
	}

	// 2. Safe Parsing with Struct
	var results []NominatimResult
	if err := json.Unmarshal(resp.Body(), &results); err != nil {
		return "", "", "", fmt.Errorf("json parsing error: %v", err)
	}

	if len(results) == 0 {
		return "", "", "", fmt.Errorf("no results found")
	}

	res := results[0]

	// Validate numbers
	if _, err := strconv.ParseFloat(res.Lat, 64); err != nil {
		return "", "", "", fmt.Errorf("invalid lat format")
	}
	if _, err := strconv.ParseFloat(res.Lon, 64); err != nil {
		return "", "", "", fmt.Errorf("invalid lon format")
	}

	// Format consistently
	latFinal := res.Lat
	lonFinal := res.Lon
	addrFinal := res.DisplayName
	if addrFinal == "" {
		addrFinal = address
	}

	// 3. Save to Cache
	geoCache.Store(address, GeoResult{
		Lat:     latFinal,
		Lon:     lonFinal,
		Address: addrFinal,
	})

	return latFinal, lonFinal, addrFinal, nil
}
