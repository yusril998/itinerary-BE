package usecases

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/application/dto"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/repositories"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/pkg/utils"
	"github.com/google/uuid"
)

type RecommendationUsecaseV2 struct {
	repo repositories.TripRepositoryV2
}

func NewRecommendationUsecaseV2(repo repositories.TripRepositoryV2) *RecommendationUsecaseV2 {
	return &RecommendationUsecaseV2{repo: repo}
}

func (u *RecommendationUsecaseV2) GenerateRecommendationsV2(
	req dto.RecommendationRequestV2,
) ([]dto.RecommendationResponseV3, error) {

	promptTemplate := utils.MustReadPrompt("internal/resources/prompts/recommendation_prompt.txt")

	centerLat, centerLon, _ := utils.ResolveLatLon(req.Location)
	if centerLat == "" {
		centerLat = "0"
	}
	if centerLon == "" {
		centerLon = "0"
	}

	prompt := fmt.Sprintf(
		promptTemplate,
		req.Title,
		req.Category,
		req.Location,
		centerLat,
		centerLon,
	)

	model := os.Getenv("OPENROUTER_MODEL")
	if model == "" {
		model = "gpt-4o-mini"
	}

	results, _, err := u.repo.GenerateRecommendations(prompt, model)
	if err != nil {
		return nil, err
	}

	// Dedup by name
	seen := map[string]bool{}
	var filtered []map[string]interface{}
	for _, r := range results {
		name := fmt.Sprintf("%v", r["name"])
		if !seen[name] {
			seen[name] = true
			filtered = append(filtered, r)
		}
	}

	var out []dto.RecommendationResponseV3
	var mu sync.Mutex
	var wg sync.WaitGroup

	// Worker Pool: Limit concurrent geocoding requests to 1
	// OSM Nominatim Policy: Max 1 request per second.
	// Parallel requests cause "context deadline exceeded" and IP bans.
	sem := make(chan struct{}, 1)

	for _, item := range filtered {
		wg.Add(1)
		go func(data map[string]interface{}) {
			defer wg.Done()
			sem <- struct{}{}        // Acquire token
			defer func() { <-sem }() // Release token

			name := fmt.Sprintf("%v", data["name"])
			address := fmt.Sprintf("%v", data["address"])

			// 🔥 ALWAYS verify via geocoder (Try Name -> Address+City -> Address)
			lat, lon, canonicalAddress, err := u.resolveCoordinates(
				name,
				address,
				req.Location,
			)

			// FINAL CHECK: If lat/lon is 0 or empty (Geocoding failed), SKIP this item.
			// "Diusahakan tidak ada data dengan lat dan lon nya 0"
			if err != nil || lat == "0" || lon == "0" || lat == "" || lon == "" {
				fmt.Printf("[Skipped] Failed to resolve coordinates for '%s' (Addr: %s)\n", name, address)
				return
			}

			if canonicalAddress != "" {
				address = canonicalAddress
			}

			respItem := dto.RecommendationResponseV3{
				UUID:                       uuid.NewString(),
				Name:                       name,
				Time:                       fmt.Sprintf("%v", data["time"]),
				Title:                      fmt.Sprintf("%v", data["title"]),
				Category:                   req.Category,
				Address:                    address,
				AddressDetail:              fmt.Sprintf("%v", data["address_detail"]),
				GoogleMapsUrl:              fmt.Sprintf("%v", data["google_maps_url"]),
				CostEstimate:               fmt.Sprintf("%v", data["cost"]),
				DistanceKM:                 fmt.Sprintf("%v", data["distance_km"]),
				TransportationCostEstimate: fmt.Sprintf("%v", data["transportation_cost_estimate"]),
				Vehicle:                    fmt.Sprintf("%v", data["vehicle"]),
				Notes:                      fmt.Sprintf("%v", data["notes"]),
				Lat:                        lat,
				Lon:                        lon,
			}

			mu.Lock()
			out = append(out, respItem)
			mu.Unlock()
		}(item)
	}

	wg.Wait()
	return out, nil
}

func (u *RecommendationUsecaseV2) resolveCoordinates(
	name, address, location string,
) (string, string, string, error) {

	mapboxToken := os.Getenv("MAPBOX_ACCESS_TOKEN")

	// 1️⃣ Mapbox POI-first (with Circuit Breaker logic)
	// In a real enterprise system, use a library like hystrix-go or gobreaker.
	// Here we check if token exists. If Mapbox fails often, we should log metrics.
	if mapboxToken != "" {
		lat, lon, canonicalAddr, err :=
			utils.GetCoordinatesAndAddress(name, location, mapboxToken)
		if err == nil {
			return lat, lon, canonicalAddr, nil
		}
		// If Mapbox fails, we log it. If using Prometheus, inc counter here.
		fmt.Printf("[Geocoding] Mapbox failed for '%s': %v\n", name, err)
	}

	// 2️⃣ OSM fallback by name + city
	query := fmt.Sprintf("%s, %s", name, location)
	if lat, lon, addr, err := utils.GetCoordinatesOSMAndAddress(query); err == nil {
		return lat, lon, addr, nil
	}

	// 3️⃣ OSM fallback by Address + City (High Priority Fallback)
	// This handles "Jika 0, cari berdasarkan alamat" with better context
	if address != "" {
		cleanAddr := strings.TrimSpace(address)
		// Try Address + Location first (more specific)
		queryAddr := fmt.Sprintf("%s, %s", cleanAddr, location)
		if lat, lon, addr, err := utils.GetCoordinatesOSMAndAddress(queryAddr); err == nil {
			fmt.Printf("[Geocoding] Recovered '%s' using Address+City: %s\n", name, queryAddr)
			return lat, lon, addr, nil
		}

		// 4️⃣ OSM fallback by Raw Address
		if lat, lon, addr, err := utils.GetCoordinatesOSMAndAddress(cleanAddr); err == nil {
			fmt.Printf("[Geocoding] Recovered '%s' using Raw Address: %s\n", name, cleanAddr)
			return lat, lon, addr, nil
		}
	}

	return "", "", "", fmt.Errorf("geocoding failed")
}
