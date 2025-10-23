package repositories

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/entities"
	infrahttp "github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/infrastructure/httpclient"
)

type TripRepositoryImplV2 struct {
	client  *infrahttp.ClientV2
	apiKey  string
	baseURL string
}

func NewTripRepositoryImplV2(apiKey string) *TripRepositoryImplV2 {
	base := "https://openrouter.ai/api/v1"
	headers := map[string]string{
		"Authorization": "Bearer " + apiKey,
		"Content-Type":  "application/json",
	}
	return &TripRepositoryImplV2{
		client:  infrahttp.NewClientV2(base, headers),
		apiKey:  apiKey,
		baseURL: base,
	}
}

func (r *TripRepositoryImplV2) GenerateTripPlan(prompt string, model string) (*entities.TripPlan, string, error) {
	body := map[string]interface{}{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": "Balas hanya dengan JSON valid sesuai format."},
			{"role": "user", "content": prompt},
		},
	}

	resp, err := r.client.R().SetBody(body).Post("/chat/completions")
	if err != nil {
		return nil, "", err
	}

	if resp.StatusCode() == 402 || resp.StatusCode() == 429 {
		log.Println("⚠️  OpenRouter 402: Insufficient credits, mencoba fallback ke model gratis...")
		// Fallback model gratis
		fallbackModel := "mistralai/mistral-7b-instruct:free"

		body["model"] = fallbackModel
		resp2, err2 := r.client.R().SetBody(body).Post("/chat/completions")
		if err2 != nil {
			return nil, "", fmt.Errorf("fallback gagal: %v", err2)
		}
		if resp2.StatusCode() != 200 {
			return nil, string(resp2.Body()), fmt.Errorf("fallback juga gagal: %s", resp2.String())
		}

		// kalau berhasil, ganti resp
		resp = resp2
	}

	if resp.StatusCode() != 200 {
		return nil, string(resp.Body()), fmt.Errorf("OpenRouter HTTP %d: %s", resp.StatusCode(), resp.String())
	}

	// Parse “choices[0].message.content”
	var parsed map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &parsed); err != nil {
		return nil, string(resp.Body()), fmt.Errorf("gagal parse response: %v", err)
	}

	content := ""
	if choices, ok := parsed["choices"].([]interface{}); ok && len(choices) > 0 {
		first := choices[0].(map[string]interface{})
		msg := first["message"].(map[string]interface{})
		content = strings.TrimSpace(fmt.Sprintf("%v", msg["content"]))
	}

	// log.Println(content)

	// Bersihkan backticks jika ada
	clean := strings.TrimSpace(content)

	if len(clean) < 10 {
		log.Println("⚠️ AI tidak mengembalikan JSON yang valid. Hasil kosong:")
		// log.Println(content)
		return nil, clean, fmt.Errorf("AI response kosong atau tidak berbentuk JSON")
	}

	clean = strings.TrimPrefix(clean, "```json")
	clean = strings.TrimPrefix(clean, "```JSON")
	clean = strings.TrimPrefix(clean, "```")
	clean = strings.TrimSuffix(clean, "```")
	clean = strings.TrimSpace(clean)

	// Decode ke struct sementara yg “sesuai JSON”
	type jsonPlan struct {
		Meta struct {
			Disclaimer string `json:"disclaimer"`
			Generated  string `json:"generated_at"`
		} `json:"meta"`
		Flights []struct {
			RouteType       string  `json:"route_type"`
			Carrier         string  `json:"carrier"`
			FlightNo        string  `json:"flight_no"`
			Origin          string  `json:"origin"`
			Destination     string  `json:"destination"`
			DepartTimeLocal string  `json:"depart_time_local"`
			ArriveTimeLocal string  `json:"arrive_time_local"`
			DurationMinutes int     `json:"duration_minutes"`
			FareUSD         float64 `json:"fare_estimate"`
			Notes           string  `json:"notes"`
		} `json:"flight_options"`
		Itinerary struct {
			Destination         string  `json:"destination"`
			StartDate           string  `json:"start_date"`
			EndDate             string  `json:"end_date"`
			DailyBudgetEstimate float64 `json:"daily_budget_estimate"`
			TotalBudgetEstimate float64 `json:"total_budget_estimate"`
			Days                []struct {
				Date    string `json:"date"`
				Summary string `json:"summary"`
				Items   []struct {
					Name          string  `json:"name"`
					Time          string  `json:"time"`
					Title         string  `json:"title"`
					Category      string  `json:"category"`
					Address       string  `json:"address"`
					AddressDetail string  `json:"address_detail"`
					CostEstimate  float64 `json:"cost_estimate"`
					DistanceKM    float64 `json:"distance_km"`
					Notes         string  `json:"notes"`
					GoogleMapsURL string  `json:"google_maps_url"`
					Lat           float64 `json:"lat"`
					Lon           float64 `json:"lon"`
				} `json:"items"`
			} `json:"days"`
			Tips []string `json:"tips"`
		} `json:"itinerary"`
	}

	var jp jsonPlan
	if err := json.Unmarshal([]byte(clean), &jp); err != nil {
		return nil, clean, fmt.Errorf("gagal decode JSON AI: %v", err)
	}

	// Map ke entity domain
	out := &entities.TripPlan{}
	out.Meta.Disclaimer = jp.Meta.Disclaimer
	out.Meta.Generated = jp.Meta.Generated

	// flights
	for _, f := range jp.Flights {
		out.Flights = append(out.Flights, entities.Flight{
			RouteType:       f.RouteType,
			Carrier:         f.Carrier,
			FlightNo:        f.FlightNo,
			Origin:          f.Origin,
			Destination:     f.Destination,
			DepartTimeLocal: f.DepartTimeLocal,
			ArriveTimeLocal: f.ArriveTimeLocal,
			DurationMinutes: f.DurationMinutes,
			FareUSD:         f.FareUSD,
			Notes:           f.Notes,
		})
	}

	// itinerary
	out.Itinerary.Destination = jp.Itinerary.Destination
	out.Itinerary.StartDate = jp.Itinerary.StartDate
	out.Itinerary.EndDate = jp.Itinerary.EndDate
	out.Itinerary.DailyBudgetEstimate = jp.Itinerary.DailyBudgetEstimate
	out.Itinerary.TotalBudgetEstimate = jp.Itinerary.TotalBudgetEstimate

	for _, d := range jp.Itinerary.Days {
		day := entities.ItinDay{
			Date:    d.Date,
			Summary: d.Summary,
		}
		for _, it := range d.Items {
			day.Items = append(day.Items, entities.ItinItem{
				Name:          it.Name,
				Time:          it.Time,
				Title:         it.Title,
				Category:      it.Category,
				Address:       it.Address,
				AddressDetail: it.AddressDetail,
				CostEstimate:  it.CostEstimate,
				DistanceKM:    it.DistanceKM,
				Notes:         it.Notes,
				GoogleMapsURL: it.GoogleMapsURL,
				Lat:           it.Lat,
				Lon:           it.Lon,
			})
		}
		out.Itinerary.Days = append(out.Itinerary.Days, day)
	}
	out.Itinerary.Tips = jp.Itinerary.Tips

	// Fallback: kalau AI lupa isi generated_at
	if out.Meta.Generated == "" {
		out.Meta.Generated = time.Now().UTC().Format(time.RFC3339)
	}

	return out, clean, nil
}

func (r *TripRepositoryImplV2) GenerateRecommendations(prompt string, model string) ([]map[string]interface{}, string, error) {
	body := map[string]interface{}{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": "Balas hanya dengan JSON valid."},
			{"role": "user", "content": prompt},
		},
	}

	resp, err := r.client.R().SetBody(body).Post("/chat/completions")
	if err != nil {
		return nil, "", err
	}
	if resp.StatusCode() == 402 || resp.StatusCode() == 429 || resp.StatusCode() == 403 {
		log.Println("⚠️  OpenRouter 402: Insufficient credits, mencoba fallback ke model gratis...")
		// Fallback model gratis
		fallbackModel := "mistralai/mistral-7b-instruct:free"

		body["model"] = fallbackModel
		resp2, err2 := r.client.R().SetBody(body).Post("/chat/completions")
		if err2 != nil {
			return nil, "", fmt.Errorf("fallback gagal: %v", err2)
		}
		if resp2.StatusCode() != 200 {
			return nil, string(resp2.Body()), fmt.Errorf("fallback juga gagal: %s", resp2.String())
		}

		// kalau berhasil, ganti resp
		resp = resp2
	}

	if resp.StatusCode() != 200 {
		return nil, string(resp.Body()), fmt.Errorf("OpenRouter HTTP %d: %s", resp.StatusCode(), resp.String())
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &parsed); err != nil {
		return nil, string(resp.Body()), fmt.Errorf("gagal parse response: %v", err)
	}

	content := ""
	if choices, ok := parsed["choices"].([]interface{}); ok && len(choices) > 0 {
		first := choices[0].(map[string]interface{})
		msg := first["message"].(map[string]interface{})
		content = strings.TrimSpace(fmt.Sprintf("%v", msg["content"]))
	}

	clean := strings.TrimPrefix(strings.TrimSpace(content), "```json")
	clean = strings.TrimSuffix(clean, "```")

	var results []map[string]interface{}
	if err := json.Unmarshal([]byte(clean), &results); err != nil {
		return nil, clean, fmt.Errorf("gagal decode JSON AI: %v", err)
	}

	return results, clean, nil
}
