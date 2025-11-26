package repositories

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type FoursquareRepository interface {
	// SearchFoodDrink(city string, limit, radius int, lat string, lon string) ([]map[string]interface{}, error)
	SearchUniquePOI(city string, limit, radius int, lat, lon string) ([]map[string]interface{}, error)
}

type FoursquareRepositoryImpl struct{}

func NewFoursquareRepository() FoursquareRepository {
	return &FoursquareRepositoryImpl{}
}

// func (r *FoursquareRepositoryImpl) SearchFoodDrink(city string, limit, radius int, lat string, lon string) ([]map[string]interface{}, error) {
// 	clientID := "2AABC52SNKBZVWQVILXQEM0GNGEEHBRMQXBP5HAWBY3AAGE3"
// 	clientSecret := "WBMECOGQSRGTRWXWUY5HPBYFXF0ITKWEQIAM0WTPLTWOLNHW"
// 	version := "20231103"

// 	// 1️⃣ Geocoding (Nominatim)
// 	// geoURL := fmt.Sprintf("https://nominatim.openstreetmap.org/search?q=%s&format=json&limit=1", url.QueryEscape(city))
// 	// geoResp, err := http.Get(geoURL)
// 	// if err != nil {
// 	// 	return nil, fmt.Errorf("gagal geocoding: %v", err)
// 	// }
// 	// defer geoResp.Body.Close()

// 	// body, _ := io.ReadAll(geoResp.Body)
// 	// var geoData []map[string]interface{}
// 	// json.Unmarshal(body, &geoData)
// 	// if len(geoData) == 0 {
// 	// 	return nil, fmt.Errorf("kota tidak ditemukan")
// 	// }
// 	// lat := geoData[0]["lat"]
// 	// lon := geoData[0]["lon"]

// 	// 2️⃣ Query ke Foursquare API
// 	apiURL := fmt.Sprintf(
// 		"https://api.foursquare.com/v2/venues/search?client_id=%s&client_secret=%s&v=%s&ll=%v,%v&intent=browse&radius=%d&query=hotel&limit=%d",
// 		clientID, clientSecret, version, lat, lon, radius, limit,
// 	)

// 	resp, err := http.Get(apiURL)
// 	if err != nil {
// 		return nil, fmt.Errorf("gagal ambil data Foursquare: %v", err)
// 	}
// 	defer resp.Body.Close()

// 	data, _ := io.ReadAll(resp.Body)
// 	var result map[string]interface{}
// 	json.Unmarshal(data, &result)

// 	venues := result["response"].(map[string]interface{})["venues"].([]interface{})
// 	out := []map[string]interface{}{}
// 	for _, v := range venues {
// 		venue := v.(map[string]interface{})
// 		loc := venue["location"].(map[string]interface{})
// 		category := "-"
// 		if cats, ok := venue["categories"].([]interface{}); ok && len(cats) > 0 {
// 			category = cats[0].(map[string]interface{})["name"].(string)
// 		}
// 		out = append(out, map[string]interface{}{
// 			"name":        venue["name"],
// 			"address":     loc["formattedAddress"],
// 			"category":    category,
// 			"coordinates": fmt.Sprintf("%v, %v", loc["lat"], loc["lng"]),
// 			"link":        fmt.Sprintf("https://foursquare.com/v/%v", venue["id"]),
// 		})
// 	}

// 	return out, nil
// }

func (r *FoursquareRepositoryImpl) SearchUniquePOI(city string, limit, radius int, lat, lon string) ([]map[string]interface{}, error) {

	clientID := "2AABC52SNKBZVWQVILXQEM0GNGEEHBRMQXBP5HAWBY3AAGE3"
	clientSecret := "WBMECOGQSRGTRWXWUY5HPBYFXF0ITKWEQIAM0WTPLTWOLNHW"
	version := "20231103"

	// Jika lat/lon kosong → lakukan geocoding dari nama kota
	if lat == "" || lon == "" {
		geoURL := fmt.Sprintf(
			"https://nominatim.openstreetmap.org/search?q=%s&format=json&limit=1", url.QueryEscape(city),
		)
		geoResp, err := http.Get(geoURL)
		if err != nil {
			return nil, fmt.Errorf("gagal geocoding: %v", err)
		}
		defer geoResp.Body.Close()

		geoDataBytes, _ := io.ReadAll(geoResp.Body)
		var geoData []map[string]interface{}
		json.Unmarshal(geoDataBytes, &geoData)

		if len(geoData) == 0 {
			return nil, fmt.Errorf("kota/kabupaten tidak ditemukan")
		}

		lat = geoData[0]["lat"].(string)
		lon = geoData[0]["lon"].(string)
	}

	// Query ke Foursquare dengan sortByPopularity=1
	apiURL := fmt.Sprintf(
		"https://api.foursquare.com/v2/venues/explore?client_id=%s&client_secret=%s&v=%s&ll=%v,%v&radius=%d&limit=%d&sortByPopularity=1",
		clientID, clientSecret, version, lat, lon, radius, 100,
	)

	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("gagal ambil data Foursquare: %v", err)
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(data, &result)

	response, ok := result["response"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("format respons Foursquare tidak valid")
	}

	groups, ok := response["groups"].([]interface{})
	if !ok || len(groups) == 0 {
		return nil, fmt.Errorf("tidak ada data unik ditemukan")
	}

	items, ok := groups[0].(map[string]interface{})["items"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("struktur item Foursquare tidak valid")
	}

	out := []map[string]interface{}{}

	// Loop tanpa filtering kategori
	for _, row := range items {
		rowMap, ok := row.(map[string]interface{})
		if !ok {
			continue
		}

		venue, ok := rowMap["venue"].(map[string]interface{})
		if !ok {
			continue
		}

		loc, ok := venue["location"].(map[string]interface{})
		if !ok {
			continue
		}

		// kategori
		category := "-"
		if cats, ok := venue["categories"].([]interface{}); ok && len(cats) > 0 {
			catMap, ok := cats[0].(map[string]interface{})
			if ok {
				category = catMap["name"].(string)
			}
		}

		// alamat
		var address string
		if val, ok := loc["formattedAddress"]; ok {
			address = fmt.Sprintf("%v", val)
		}

		out = append(out, map[string]interface{}{
			"name":        venue["name"],
			"address":     address,
			"category":    category,
			"coordinates": fmt.Sprintf("%v, %v", loc["lat"], loc["lng"]),
			"link":        fmt.Sprintf("https://foursquare.com/v/%v", venue["id"]),
		})
	}

	return out, nil
}

// func (r *FoursquareRepositoryImpl) SearchUniquePOI(city string, limit, radius int, lat, lon string) ([]map[string]interface{}, error) {

// 	clientID := "2AABC52SNKBZVWQVILXQEM0GNGEEHBRMQXBP5HAWBY3AAGE3"
// 	clientSecret := "WBMECOGQSRGTRWXWUY5HPBYFXF0ITKWEQIAM0WTPLTWOLNHW"
// 	version := "20231103"

// 	// Jika lat/lon kosong → lakukan geocoding dari nama kota
// 	if lat == "" || lon == "" {
// 		geoURL := fmt.Sprintf(
// 			"https://nominatim.openstreetmap.org/search?q=%s&format=json&limit=1", url.QueryEscape(city),
// 		)
// 		geoResp, err := http.Get(geoURL)
// 		if err != nil {
// 			return nil, fmt.Errorf("gagal geocoding: %v", err)
// 		}
// 		defer geoResp.Body.Close()

// 		geoDataBytes, _ := io.ReadAll(geoResp.Body)
// 		var geoData []map[string]interface{}
// 		json.Unmarshal(geoDataBytes, &geoData)

// 		if len(geoData) == 0 {
// 			return nil, fmt.Errorf("kota/kabupaten tidak ditemukan")
// 		}

// 		lat = geoData[0]["lat"].(string)
// 		lon = geoData[0]["lon"].(string)
// 	}

// 	// Query lebih luas ke Foursquare
// 	// Menggunakan intent=checkin untuk mendapatkan rekomendasi menarik
// 	apiURL := fmt.Sprintf(
// 		"https://api.foursquare.com/v2/venues/explore?client_id=%s&client_secret=%s&v=%s&ll=%v,%v&radius=%d&limit=%d&sortByPopularity=1",
// 		clientID, clientSecret, version, lat, lon, radius, limit,
// 	)

// 	resp, err := http.Get(apiURL)
// 	if err != nil {
// 		return nil, fmt.Errorf("gagal ambil data Foursquare: %v", err)
// 	}
// 	defer resp.Body.Close()

// 	data, _ := io.ReadAll(resp.Body)
// 	var result map[string]interface{}
// 	json.Unmarshal(data, &result)

// 	groups := result["response"].(map[string]interface{})["groups"].([]interface{})
// 	if len(groups) == 0 {
// 		return nil, fmt.Errorf("tidak ada data unik ditemukan")
// 	}

// 	items := groups[0].(map[string]interface{})["items"].([]interface{})
// 	out := []map[string]interface{}{}

// 	for _, row := range items {
// 		venue := row.(map[string]interface{})["venue"].(map[string]interface{})
// 		loc := venue["location"].(map[string]interface{})

// 		// kategori
// 		category := "-"
// 		if cats, ok := venue["categories"].([]interface{}); ok && len(cats) > 0 {
// 			category = cats[0].(map[string]interface{})["name"].(string)
// 		}

// 		// alamat
// 		var address string
// 		if val, ok := loc["formattedAddress"]; ok {
// 			address = fmt.Sprintf("%v", val)
// 		}

// 		out = append(out, map[string]interface{}{
// 			"name":        venue["name"],
// 			"address":     address,
// 			"category":    category,
// 			"coordinates": fmt.Sprintf("%v, %v", loc["lat"], loc["lng"]),
// 			"link":        fmt.Sprintf("https://foursquare.com/v/%v", venue["id"]),
// 		})
// 	}

// 	return out, nil
// }
