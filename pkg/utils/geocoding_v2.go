package utils

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/internal/domain/entities"
	"github.com/go-resty/resty/v2"
)

type GeoResult struct {
	Lat     string
	Lon     string
	Address string
}

var (
	geoCache sync.Map
)

type NominatimResult struct {
	Lat         string `json:"lat"`
	Lon         string `json:"lon"`
	DisplayName string `json:"display_name"`
}

func newResilientClient() *resty.Client {
	return resty.New().
		SetTimeout(5*time.Second).
		SetHeader("User-Agent", "TripPlannerV2/1.0")
}

func AddCoordinatesToPlanV2(it *entities.Itinerary) {
	sem := make(chan struct{}, 5)
	var wg sync.WaitGroup

	for di := range it.Days {
		for ii := range it.Days[di].Items {
			item := &it.Days[di].Items[ii]

			if item.Address == "" || (item.Lat != "0" && item.Lat != "" && item.Lon != "0" && item.Lon != "") {
				continue
			}

			wg.Add(1)
			go func(itm *entities.ItinItem) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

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
	if val, ok := geoCache.Load(address); ok {
		res := val.(GeoResult)
		return res.Lat, res.Lon, res.Address, nil
	}

	client := newResilientClient()

	query := url.QueryEscape(address)
	osmURL := fmt.Sprintf("https://nominatim.openstreetmap.org/search?q=%s&format=json&limit=1", query)

	resp, err := client.R().Get(osmURL)
	if err != nil || resp.StatusCode() != 200 {
		return "", "", "", fmt.Errorf("failed to fetch coordinates")
	}

	var results []NominatimResult
	if err := json.Unmarshal(resp.Body(), &results); err != nil {
		return "", "", "", fmt.Errorf("json parsing error: %v", err)
	}

	if len(results) == 0 {
		return "", "", "", fmt.Errorf("no results found")
	}

	res := results[0]

	if _, err := strconv.ParseFloat(res.Lat, 64); err != nil {
		return "", "", "", fmt.Errorf("invalid lat format")
	}
	if _, err := strconv.ParseFloat(res.Lon, 64); err != nil {
		return "", "", "", fmt.Errorf("invalid lon format")
	}

	latFinal := res.Lat
	lonFinal := res.Lon
	addrFinal := res.DisplayName
	if addrFinal == "" {
		addrFinal = address
	}

	geoCache.Store(address, GeoResult{
		Lat:     latFinal,
		Lon:     lonFinal,
		Address: addrFinal,
	})

	return latFinal, lonFinal, addrFinal, nil
}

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
