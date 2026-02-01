package repositories

import (
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/internal/domain/entities"
	infrahttp "github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/internal/infrastructure/httpclient"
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
			{"role": "system", "content": "Balas hanya dengan JSON valid sesuai format. Jangan sertakan teks, markdown, atau komentar di luar JSON."},
			{"role": "user", "content": prompt},
		},
	}

	resp, err := r.client.R().SetBody(body).Post("/chat/completions")
	if err != nil {
		return nil, "", fmt.Errorf("request gagal: %v", err)
	}

	// fallback kalau rate-limit
	if resp.StatusCode() == 402 || resp.StatusCode() == 429 || resp.StatusCode() == 403 {
		log.Printf("⚠️ OpenRouter HTTP %d, mencoba fallback ke model gratis...", resp.StatusCode())
		fallbackModel := "openai/gpt-5-mini"
		body["model"] = fallbackModel

		resp2, err2 := r.client.R().SetBody(body).Post("/chat/completions")
		if err2 != nil {
			return nil, "", fmt.Errorf("fallback gagal: %v", err2)
		}
		if resp2.StatusCode() != 200 {
			return nil, string(resp2.Body()), fmt.Errorf("fallback juga gagal: %s", resp2.String())
		}
		resp = resp2
	}

	if resp.StatusCode() != 200 {
		return nil, string(resp.Body()), fmt.Errorf("OpenRouter HTTP %d: %s", resp.StatusCode(), resp.String())
	}

	log.Printf("📊 Rate limit: Limit=%s | Remaining=%s | Reset=%s",
		resp.Header().Get("X-RateLimit-Limit"),
		resp.Header().Get("X-RateLimit-Remaining"),
		resp.Header().Get("X-RateLimit-Reset"),
	)

	// parse JSON utama dari respons API
	var parsed map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &parsed); err != nil {
		return nil, string(resp.Body()), fmt.Errorf("gagal parse response: %v", err)
	}

	content := ""
	if choices, ok := parsed["choices"].([]interface{}); ok && len(choices) > 0 {
		first := choices[0].(map[string]interface{})
		if msg, ok := first["message"].(map[string]interface{}); ok {
			if val, ok := msg["content"].(string); ok {
				content = val
			}
		}
	}

	// clean := content
	// 🧹 Panggil sanitizer baru
	clean := sanitizeAIJSON(content)
	if !strings.HasSuffix(clean, "}") {
		clean = sanitizeAIJSON(clean)
	}
	log.Println("🧩 FINAL SANITIZED JSON:", clean)

	// 🚨 struct JSON target
	type jsonItinerary struct {
		Itinerary struct {
			TripName    string `json:"trip_name"`
			Who         string `json:"who"`
			Budget      string `json:"budget"`
			Departure   string `json:"departure"`
			Destination string `json:"destination"`
			StartDate   string `json:"start_date"`
			EndDate     string `json:"end_date"`
			Days        []struct {
				Date    string `json:"date"`
				Summary string `json:"summary"`
				Items   []struct {
					Name                       string `json:"name"`
					Time                       string `json:"time"`
					Title                      string `json:"title"`
					Category                   string `json:"category"`
					Address                    string `json:"address"`
					AddressDetail              string `json:"address_detail"`
					CostEstimate               string `json:"cost_estimate"`
					DistanceKM                 string `json:"distance_km"`
					TransportationCostEstimate string `json:"transportation_cost_estimate"`
					Vehicle                    string `json:"vehicle"`
					Notes                      string `json:"notes"`
					GoogleMapsURL              string `json:"google_maps_url"`
					Lat                        string `json:"lat"`
					Lon                        string `json:"lon"`
				} `json:"items"`
			} `json:"days"`
		} `json:"itinerary"`
	}

	// 🚦 Decode JSON hasil AI
	var jp jsonItinerary
	if err := json.Unmarshal([]byte(clean), &jp); err != nil {
		log.Printf("❌ JSON parse error: %v\n>> RAW:\n%s\n", err, clean)
		return nil, clean, fmt.Errorf("gagal decode JSON AI: %v", err)
	}

	// ✅ mapping ke entity
	out := &entities.TripPlan{}
	out.Itinerary.Destination = jp.Itinerary.Destination
	out.Itinerary.StartDate = jp.Itinerary.StartDate
	out.Itinerary.EndDate = jp.Itinerary.EndDate

	for _, d := range jp.Itinerary.Days {
		day := entities.ItinDay{
			Date:    d.Date,
			Summary: d.Summary,
		}
		for _, it := range d.Items {
			day.Items = append(day.Items, entities.ItinItem{
				Name:                       it.Name,
				Time:                       it.Time,
				Title:                      it.Title,
				Category:                   it.Category,
				Address:                    it.Address,
				AddressDetail:              it.AddressDetail,
				CostEstimate:               it.CostEstimate,
				DistanceKM:                 it.DistanceKM,
				TransportationCostEstimate: it.TransportationCostEstimate,
				Vehicle:                    it.Vehicle,
				Notes:                      it.Notes,
				GoogleMapsURL:              it.GoogleMapsURL,
				Lat:                        it.Lat,
				Lon:                        it.Lon,
			})
		}
		out.Itinerary.Days = append(out.Itinerary.Days, day)
	}

	// fallback metadata
	if out.Meta.Generated == "" {
		out.Meta.Generated = time.Now().UTC().Format(time.RFC3339)
	}

	return out, clean, nil
}

// func (r *TripRepositoryImplV2) GenerateTripPlan(prompt string, model string) (*entities.TripPlan, string, error) {
// 	body := map[string]interface{}{
// 		"model": model,
// 		"messages": []map[string]string{
// 			{"role": "system", "content": "Balas hanya dengan JSON valid sesuai format. Jangan sertakan teks, markdown, atau komentar di luar JSON."},
// 			{"role": "user", "content": prompt},
// 		},
// 	}
//
// 	resp, err := r.client.R().SetBody(body).Post("/chat/completions")
// 	if err != nil {
// 		return nil, "", fmt.Errorf("request gagal: %v", err)
// 	}
//
// 	// cek status rate limit atau no credits
// 	if resp.StatusCode() == 402 || resp.StatusCode() == 429 || resp.StatusCode() == 403 {
// 		log.Printf("⚠️ OpenRouter HTTP %d, mencoba fallback ke model gratis...", resp.StatusCode())
//
// 		fallbackModel := "mistralai/mistral-7b-instruct:free"
// 		body["model"] = fallbackModel
//
// 		resp2, err2 := r.client.R().SetBody(body).Post("/chat/completions")
// 		if err2 != nil {
// 			return nil, "", fmt.Errorf("fallback gagal: %v", err2)
// 		}
// 		if resp2.StatusCode() != 200 {
// 			return nil, string(resp2.Body()), fmt.Errorf("fallback juga gagal: %s", resp2.String())
// 		}
//
// 		resp = resp2
// 	}
//
// 	if resp.StatusCode() != 200 {
// 		return nil, string(resp.Body()), fmt.Errorf("OpenRouter HTTP %d: %s", resp.StatusCode(), resp.String())
// 	}
//
// 	// log rate limit info (optional)
// 	log.Printf("📊 Rate limit: Limit=%s | Remaining=%s | Reset=%s",
// 		resp.Header().Get("X-RateLimit-Limit"),
// 		resp.Header().Get("X-RateLimit-Remaining"),
// 		resp.Header().Get("X-RateLimit-Reset"),
// 	)
//
// 	// parse JSON utama
// 	var parsed map[string]interface{}
// 	if err := json.Unmarshal(resp.Body(), &parsed); err != nil {
// 		return nil, string(resp.Body()), fmt.Errorf("gagal parse response: %v", err)
// 	}
//
// 	content := ""
// 	if choices, ok := parsed["choices"].([]interface{}); ok && len(choices) > 0 {
// 		first := choices[0].(map[string]interface{})
// 		msg := first["message"].(map[string]interface{})
// 		content = strings.TrimSpace(fmt.Sprintf("%v", msg["content"]))
// 	}
//
// 	// 🧹 bersihkan content AI
// 	clean := strings.TrimSpace(content)
// 	// clean = strings.ReplaceAll(clean, "\n", "\\n")
// 	clean = strings.TrimPrefix(clean, "```json")
// 	clean = strings.TrimPrefix(clean, "```JSON")
// 	clean = strings.TrimPrefix(clean, "```")
// 	clean = strings.TrimSuffix(clean, "```")
// 	clean = strings.TrimSpace(clean)
//
// 	// ambil hanya bagian JSON {...}
// 	start := strings.Index(clean, "{")
// 	end := strings.LastIndex(clean, "}")
// 	if start >= 0 && end > start {
// 		clean = clean[start : end+1]
// 	} else {
// 		log.Println("⚠️ AI tidak mengembalikan JSON yang valid.")
// 		return nil, clean, fmt.Errorf("AI tidak mengembalikan JSON yang valid")
// 	}
//
// 	// log raw JSON hasil pembersihan
// 	log.Println("🧹 CLEAN JSON:", clean)
//
// 	// decode ke struct JSON plan
// 	type jsonItinerary struct {
// 		Itinerary struct {
// 			TripName    string `json:"trip_name"`
// 			Who         int    `json:"who"`
// 			Budget      string `json:"budget"`
// 			Departure   string `json:"departure"`
// 			Destination string `json:"destination"`
// 			StartDate   string `json:"start_date"`
// 			EndDate     string `json:"end_date"`
// 			Days        []struct {
// 				Date    string `json:"date"`
// 				Summary string `json:"summary"`
// 				Items   []struct {
// 					Name          string `json:"name"`
// 					Time          string `json:"time"`
// 					Title         string `json:"title"`
// 					Category      string `json:"category"`
// 					Address       string `json:"address"`
// 					AddressDetail string `json:"address_detail"`
// 					CostEstimate  string `json:"cost_estimate"`
// 					DistanceKM    string `json:"distance_km"`
// 					Notes         string `json:"notes"`
// 					GoogleMapsURL string `json:"google_maps_url"`
// 					Lat           string `json:"lat"`
// 					Lon           string `json:"lon"`
// 				} `json:"items"`
// 			} `json:"days"`
// 		} `json:"itinerary"`
// 	}
//
// 	var jp jsonItinerary
// 	if err := json.Unmarshal([]byte(clean), &jp); err != nil {
// 		return nil, clean, fmt.Errorf("gagal decode JSON AI: %v", err)
// 	}
//
// 	// mapping ke entity
// 	out := &entities.TripPlan{}
// 	out.Itinerary.Destination = jp.Itinerary.Destination
// 	out.Itinerary.StartDate = jp.Itinerary.StartDate
// 	out.Itinerary.EndDate = jp.Itinerary.EndDate
//
// 	for _, d := range jp.Itinerary.Days {
// 		day := entities.ItinDay{
// 			Date:    d.Date,
// 			Summary: d.Summary,
// 		}
// 		for _, it := range d.Items {
// 			day.Items = append(day.Items, entities.ItinItem{
// 				Name:          it.Name,
// 				Time:          it.Time,
// 				Title:         it.Title,
// 				Category:      it.Category,
// 				Address:       it.Address,
// 				AddressDetail: it.AddressDetail,
// 				CostEstimate:  it.CostEstimate,
// 				DistanceKM:    it.DistanceKM,
// 				Notes:         it.Notes,
// 				GoogleMapsURL: it.GoogleMapsURL,
// 				Lat:           it.Lat,
// 				Lon:           it.Lon,
// 			})
// 		}
// 		out.Itinerary.Days = append(out.Itinerary.Days, day)
// 	}
//
// 	// fallback jika generated_at kosong
// 	if out.Meta.Generated == "" {
// 		out.Meta.Generated = time.Now().UTC().Format(time.RFC3339)
// 	}
//
// 	return out, clean, nil
// }
//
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
		log.Println("⚠️ OpenRouter 402/429/403, fallback ke model gratis...")
		fallbackModel := "mistralai/mistral-7b-instruct:free"
		body["model"] = fallbackModel

		resp2, err2 := r.client.R().SetBody(body).Post("/chat/completions")
		if err2 != nil {
			return nil, "", fmt.Errorf("fallback gagal: %v", err2)
		}
		if resp2.StatusCode() != 200 {
			return nil, string(resp2.Body()), fmt.Errorf("fallback juga gagal: %s", resp2.String())
		}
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

func (r *TripRepositoryImplV2) GenerateDetailFromPrompt(prompt string, model string) ([]map[string]interface{}, string, error) {
	body := map[string]interface{}{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": "Balas hanya dengan JSON valid."},
			{"role": "user", "content": prompt},
		},
	}

	resp, err := r.client.R().
		SetBody(body).
		Post("/chat/completions")
	if err != nil {
		return nil, "", err
	}

	// Fallback kalau kena 402/429/403
	if resp.StatusCode() == 402 || resp.StatusCode() == 429 || resp.StatusCode() == 403 {
		log.Println("⚠️ OpenRouter 402/429/403, fallback ke model gratis...")
		fallbackModel := "mistralai/mistral-7b-instruct:free"
		body["model"] = fallbackModel

		resp2, err2 := r.client.R().SetBody(body).Post("/chat/completions")
		if err2 != nil {
			return nil, "", fmt.Errorf("fallback gagal: %v", err2)
		}
		if resp2.StatusCode() != 200 {
			return nil, string(resp2.Body()), fmt.Errorf("fallback juga gagal: %s", resp2.String())
		}
		resp = resp2
	}

	if resp.StatusCode() != 200 {
		return nil, string(resp.Body()), fmt.Errorf("OpenRouter HTTP %d: %s", resp.StatusCode(), resp.String())
	}

	// Parse response OpenRouter → ambil content
	var parsed map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &parsed); err != nil {
		return nil, string(resp.Body()), fmt.Errorf("gagal parse response OpenRouter: %v", err)
	}

	content := ""
	if choices, ok := parsed["choices"].([]interface{}); ok && len(choices) > 0 {
		if first, ok := choices[0].(map[string]interface{}); ok {
			if msg, ok := first["message"].(map[string]interface{}); ok {
				content = strings.TrimSpace(fmt.Sprintf("%v", msg["content"]))
			}
		}
	}

	if content == "" {
		return nil, string(resp.Body()), fmt.Errorf("response AI kosong")
	}

	// Bersihkan kemungkinan ```json ... ``` dari model
	clean := strings.TrimSpace(content)
	clean = strings.TrimPrefix(clean, "```json")
	clean = strings.TrimPrefix(clean, "```JSON")
	clean = strings.TrimPrefix(clean, "```")
	clean = strings.TrimSuffix(clean, "```")
	clean = strings.TrimSpace(clean)

	// --- di sini perbaikan utamanya ---
	// 1) coba parse sebagai array
	var results []map[string]interface{}
	if err := json.Unmarshal([]byte(clean), &results); err != nil {
		// 2) kalau gagal, coba parse sebagai object tunggal
		var obj map[string]interface{}
		if err2 := json.Unmarshal([]byte(clean), &obj); err2 != nil {
			return nil, clean, fmt.Errorf("gagal decode JSON AI ke Detail (baik array maupun object): %v", err2)
		}
		// bungkus jadi slice supaya signature tetap []map[string]interface{}
		results = []map[string]interface{}{obj}
	}

	return results, clean, nil
}

// sanitizeAIJSON membersihkan dan memperbaiki JSON hasil AI agar valid
func sanitizeAIJSON(raw string) string {
	clean := strings.TrimSpace(raw)

	// --- Bersihkan markup JSON dari LLM ---
	for _, prefix := range []string{"```json", "```JSON", "```"} {
		clean = strings.TrimPrefix(clean, prefix)
	}
	clean = strings.TrimSuffix(clean, "```")
	clean = strings.TrimSpace(clean)

	// --- Ambil blok JSON utama (dari { ... }) ---
	start := strings.Index(clean, "{")
	end := strings.LastIndex(clean, "}")
	if start >= 0 && end > start {
		clean = clean[start : end+1]
	}

	// --- Normalisasi karakter umum ---
	replacer := strings.NewReplacer(
		"\\n", " ", "\n", " ", "\r", " ",
		"“", "\"", "”", "\"", "：", ":", "，", ",",
	)
	clean = replacer.Replace(clean)

	// --- Quote otomatis untuk value tanpa tanda kutip ---
	reUnquotedValue := regexp.MustCompile(`:\s*([A-Za-z0-9&\/\-\+\.,' ]+)([,\]}])`)
	clean = reUnquotedValue.ReplaceAllString(clean, `: "$1"$2`)

	reTrailingComma := regexp.MustCompile(`,\s*([\]\}])`)
	clean = reTrailingComma.ReplaceAllString(clean, "$1")

	// --- FIX: ubah '": ]' jadi '": []' ---
	reDanglingBracket := regexp.MustCompile(`:\s*\]`)
	clean = reDanglingBracket.ReplaceAllString(clean, `: []`)

	// --- FIX: hapus '"]' yang menempel ke string (contoh: "notes": "Bagus"] ) ---
	// Update: Hanya hapus jika diawali dengan titik dua (key: value]), agar tidak merusak array string ["a", "b"]
	reBracketAfterString := regexp.MustCompile(`:\s*"([^\"]+)"\s*\]`)
	clean = reBracketAfterString.ReplaceAllString(clean, `: "$1"`)

	// --- FIX: hilangkan bracket dobel akibat auto-close sebelumnya ---
	clean = strings.ReplaceAll(clean, "]]", "]")

	// --- Auto-tutup bracket mismatch ---
	openCurly := strings.Count(clean, "{")
	closeCurly := strings.Count(clean, "}")
	openSquare := strings.Count(clean, "[")
	closeSquare := strings.Count(clean, "]")

	for i := 0; i < (openSquare - closeSquare); i++ {
		clean += "]"
	}
	for i := 0; i < (openCurly - closeCurly); i++ {
		clean += "}"
	}

	return strings.TrimSpace(clean)
}

func (r *TripRepositoryImplV2) CheckBudget(prompt string, model string) (bool, error) {

	body := map[string]interface{}{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": "Balas hanya dengan JSON valid. TIDAK boleh ada teks lain di luar JSON."},
			{"role": "user", "content": prompt},
		},
	}

	resp, err := r.client.R().SetBody(body).Post("/chat/completions")
	if err != nil {
		return false, fmt.Errorf("request gagal: %v", err)
	}

	if resp.StatusCode() != 200 {
		return false, fmt.Errorf("OpenRouter HTTP %d: %s", resp.StatusCode(), resp.String())
	}

	// parse JSON API response
	var parsed map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &parsed); err != nil {
		return false, fmt.Errorf("gagal parse response: %v", err)
	}

	// ambil "content" dari AI
	content := ""
	if choices, ok := parsed["choices"].([]interface{}); ok && len(choices) > 0 {
		msg := choices[0].(map[string]interface{})["message"].(map[string]interface{})
		if c, ok := msg["content"].(string); ok {
			content = c
		}
	}

	log.Println("📌 RAW Budget Checker Response:", content)

	// parse content JSON dari AI
	var aiResp struct {
		Code     int    `json:"code"`
		Messages string `json:"messages"`
	}

	if err := json.Unmarshal([]byte(content), &aiResp); err != nil {
		return false, fmt.Errorf("gagal parse JSON dari AI: %v | raw: %s", err, content)
	}

	// kembalikan true kalau 200, false kalau 400
	return aiResp.Code == 200, nil
}
