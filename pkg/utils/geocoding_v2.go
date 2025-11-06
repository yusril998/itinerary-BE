package utils

import (
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"strconv"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/entities"
	"github.com/go-resty/resty/v2"
)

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
	client := resty.New()
	client.SetHeader("User-Agent", "TripPlannerV2/1.0")

	for di := range it.Days {
		for ii := range it.Days[di].Items {
			item := &it.Days[di].Items[ii]

			query := url.QueryEscape(item.Address)
			osmURL := fmt.Sprintf("https://nominatim.openstreetmap.org/search?q=%s&format=json&limit=1", query)

			resp, err := client.R().Get(osmURL)
			if err != nil || resp.StatusCode() != 200 {
				log.Printf("Failed to fetch coordinates for %s: %v", item.Address, err)
				continue
			}

			var result []map[string]interface{}
			if err := json.Unmarshal(resp.Body(), &result); err != nil {
				log.Printf("Failed to unmarshal Nominatim response: %v", err)
				continue
			}
			if len(result) == 0 {
				log.Printf("No results from Nominatim for %s", item.Address)
				continue
			}

			// Fix: Parse lat/lon as strings from the map, then convert to float for formatting
			latStr, okLat := result[0]["lat"].(string)
			lonStr, okLon := result[0]["lon"].(string)
			if !okLat || !okLon {
				log.Printf("Invalid lat/lon format for %s", item.Address)
				continue
			}

			latFloat, errLat := strconv.ParseFloat(latStr, 64)
			lonFloat, errLon := strconv.ParseFloat(lonStr, 64)
			if errLat != nil || errLon != nil {
				log.Printf("Failed to parse lat/lon for %s: %v, %v", item.Address, errLat, errLon)
				continue
			}

			item.Lat = fmt.Sprintf("%.6f", latFloat)
			item.Lon = fmt.Sprintf("%.6f", lonFloat)

			if item.Name == "" {
				item.Name = item.Title
			}
		}
	}
}
