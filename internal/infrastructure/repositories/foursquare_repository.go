package repositories

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type FoursquareRepository interface {
	SearchFoodDrink(city string, limit, radius int, lat string, lon string) ([]map[string]interface{}, error)
}

type FoursquareRepositoryImpl struct{}

func NewFoursquareRepository() FoursquareRepository {
	return &FoursquareRepositoryImpl{}
}

func (r *FoursquareRepositoryImpl) SearchFoodDrink(city string, limit, radius int, lat string, lon string) ([]map[string]interface{}, error) {
	clientID := "2AABC52SNKBZVWQVILXQEM0GNGEEHBRMQXBP5HAWBY3AAGE3"
	clientSecret := "WBMECOGQSRGTRWXWUY5HPBYFXF0ITKWEQIAM0WTPLTWOLNHW"
	version := "20231103"

	// 1️⃣ Geocoding (Nominatim)
	// geoURL := fmt.Sprintf("https://nominatim.openstreetmap.org/search?q=%s&format=json&limit=1", url.QueryEscape(city))
	// geoResp, err := http.Get(geoURL)
	// if err != nil {
	// 	return nil, fmt.Errorf("gagal geocoding: %v", err)
	// }
	// defer geoResp.Body.Close()

	// body, _ := io.ReadAll(geoResp.Body)
	// var geoData []map[string]interface{}
	// json.Unmarshal(body, &geoData)
	// if len(geoData) == 0 {
	// 	return nil, fmt.Errorf("kota tidak ditemukan")
	// }
	// lat := geoData[0]["lat"]
	// lon := geoData[0]["lon"]

	// 2️⃣ Query ke Foursquare API
	apiURL := fmt.Sprintf(
		"https://api.foursquare.com/v2/venues/search?client_id=%s&client_secret=%s&v=%s&ll=%v,%v&intent=browse&radius=%d&query=hotel&limit=%d",
		clientID, clientSecret, version, lat, lon, radius, limit,
	)

	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("gagal ambil data Foursquare: %v", err)
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(data, &result)

	venues := result["response"].(map[string]interface{})["venues"].([]interface{})
	out := []map[string]interface{}{}
	for _, v := range venues {
		venue := v.(map[string]interface{})
		loc := venue["location"].(map[string]interface{})
		category := "-"
		if cats, ok := venue["categories"].([]interface{}); ok && len(cats) > 0 {
			category = cats[0].(map[string]interface{})["name"].(string)
		}
		out = append(out, map[string]interface{}{
			"name":        venue["name"],
			"address":     loc["formattedAddress"],
			"category":    category,
			"coordinates": fmt.Sprintf("%v, %v", loc["lat"], loc["lng"]),
			"link":        fmt.Sprintf("https://foursquare.com/v/%v", venue["id"]),
		})
	}

	return out, nil
}
