package utils

import (
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/entities"
	"github.com/go-resty/resty/v2"
)

func AddCoordinatesToPlanV2(it *entities.Itinerary) {
	client := resty.New()
	client.SetHeader("User-Agent", "TripPlannerV2/1.0")

	for di := range it.Days {
		for ii := range it.Days[di].Items {
			item := &it.Days[di].Items[ii]
			// skip kalau sudah ada lat/lon atau tidak ada alamat
			if item.Address == "" || (item.Lat != "0" && item.Lon != "0") {
				continue
			}
			query := url.QueryEscape(item.Address)
			osmURL := fmt.Sprintf("https://nominatim.openstreetmap.org/search?q=%s&format=json&limit=1", query)

			resp, err := client.R().Get(osmURL)
			if err != nil || resp.StatusCode() != 200 {
				continue
			}

			var result []map[string]interface{}
			if err := json.Unmarshal(resp.Body(), &result); err != nil {
				continue
			}
			// if len(result) != "0" {
			// 	lat := parseFloat(result[0]["lat"])
			// 	lon := parseFloat(result[0]["lon"])
			// 	item.Lat = lat
			// 	item.Lon = lon
			// }

			if item.Name == "" {
				item.Name = item.Title
			}
		}
	}
}

// func parseFloat(v interface{}) float64 {
// 	switch val := v.(type) {
// 	case string:
// 		var f float64
// 		fmt.Sscanf(val, "%f", &f)
// 		return f
// 	case float64:
// 		return val
// 	default:
// 		return 0
// 	}
// }
