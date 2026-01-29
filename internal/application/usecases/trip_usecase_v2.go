package usecases

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"sync"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/application/dto"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/entities"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/repositories"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/pkg/utils"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type TripUsecaseItineraryV2 struct {
	repo         repositories.TripRepositoryV2
	RedisClient  *redis.Client
	placeService *PlaceService
}

func NewTripUsecaseItineraryV2(repo repositories.TripRepositoryV2, redisClient *redis.Client, placeService *PlaceService) *TripUsecaseItineraryV2 {
	return &TripUsecaseItineraryV2{
		repo:         repo,
		RedisClient:  redisClient,
		placeService: placeService,
	}
}

type BudgetCheckResponse struct {
	Code     int    `json:"code"`
	Messages string `json:"messages"`
}

func (u *TripUsecaseItineraryV2) GenerateItineraryOnly(req dto.ItineraryDetailV2) (*dto.ItineraryV2, error) {
	// 🧠 baca prompt template itinerary-only
	promptTemplate := utils.MustReadPrompt("internal/resources/prompts/trip_system_prompt_v2_20251103.txt")

	prompt := fmt.Sprintf(
		promptTemplate,
		req.TripName,
		req.Who,
		req.Budget,
		req.Departure,
		req.Destination,
		req.StartDate,
		req.EndDate,
		req.StartingPoint,
		req.EatInADay,
		req.DestinationInADay,
		req.TravelVibe,
	)

	// ambil model dari env (default kalau kosong)
	model := os.Getenv("OPENROUTER_MODEL")
	if model == "" {
		model = "gpt-4o-mini"
	}

	// panggil AI repository
	planEntity, _, err := u.repo.GenerateTripPlan(prompt, model)
	if err != nil {
		return nil, fmt.Errorf("gagal generate itinerary: %v", err)
	}

	// isi koordinat untuk item yang belum punya lat/lon
	// utils.AddCoordinatesToPlanV2(&planEntity.Itinerary)

	// map hasil ke DTO output
	out := &dto.ItineraryV2{}
	out.Itinerary.TripName = req.TripName
	out.Itinerary.Who = req.Who
	out.Itinerary.Budget = req.Budget
	out.Itinerary.SuggestBudget = ""
	out.Itinerary.Departure = req.Departure
	out.Itinerary.Destination = planEntity.Itinerary.Destination
	out.Itinerary.StartDate = planEntity.Itinerary.StartDate
	out.Itinerary.EndDate = planEntity.Itinerary.EndDate
	out.Itinerary.StartingPoint = req.StartingPoint
	out.Itinerary.EatInADay = req.EatInADay
	out.Itinerary.DestinationInADay = req.DestinationInADay
	out.Itinerary.TravelVibe = req.TravelVibe

	var totalBudget float64

	// Initialize Unsplash Config
	us := utils.NewUnsplashConfig(os.Getenv("UNSPLASH_ACCESS_KEY"))

	// --- Enterprise Concurrency Optimization ---
	// Phase 1: Prefetch all place data in parallel to minimize latency.
	// We use a map to store results: [dayIndex][itemIndex] => *PlaceData
	type fetchResult struct {
		DayIdx   int
		ItemIdx  int
		Data     *PlaceData
		Err      error
		PhotoURL string // fallback photo from unsplash if needed
	}

	// Calculate total items to size channels/waitgroups
	totalItems := 0
	for _, d := range planEntity.Itinerary.Days {
		totalItems += len(d.Items)
	}

	resultChan := make(chan fetchResult, totalItems)
	var wg sync.WaitGroup

	// Semaphore to limit concurrent goroutines (prevent resource exhaustion)
	sem := make(chan struct{}, 20) // Max 20 concurrent requests

	for i, d := range planEntity.Itinerary.Days {
		for j, it := range d.Items {
			wg.Add(1)
			go func(dayIdx, itemIdx int, item entities.ItinItem) {
				defer wg.Done()
				sem <- struct{}{}        // Acquire token
				defer func() { <-sem }() // Release token

				// 1. Get Place Data
				placeData, err := u.placeService.GetOrEnrichPlace(context.Background(), item.Name, req.Destination)

				// 2. Fallback Photo (Unsplash) logic handled here to parallelize it too
				var photoURL string
				if err == nil && placeData != nil && len(placeData.Photos) > 0 {
					photoURL = placeData.Photos[0].PublicURL
				} else {
					// Fallback if no place photo
					p, errUs := us.SearchPhoto(item.Name)
					if errUs == nil && p != "" {
						photoURL = p
					} else {
						p, _ := us.SearchPhoto(item.Category)
						photoURL = p
					}
				}

				resultChan <- fetchResult{
					DayIdx:   dayIdx,
					ItemIdx:  itemIdx,
					Data:     placeData,
					Err:      err,
					PhotoURL: photoURL,
				}
			}(i, j, it)
		}
	}

	// Close channel when all goroutines finish
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Store results in a nested map for easy lookup during sequential build
	placeResults := make(map[int]map[int]fetchResult)
	for res := range resultChan {
		if _, ok := placeResults[res.DayIdx]; !ok {
			placeResults[res.DayIdx] = make(map[int]fetchResult)
		}
		placeResults[res.DayIdx][res.ItemIdx] = res
	}

	// Phase 2: Sequential Build (Maintains order & distance calculation)
	for i, d := range planEntity.Itinerary.Days {
		day := dto.ItineraryDayV2{
			UUID:    uuid.New().String(),
			Day:     fmt.Sprintf("Day %d", i+1),
			Date:    d.Date,
			Summary: d.Summary,
		}

		var prevLat, prevLon float64

		for idx, it := range d.Items {

			cost := utils.ParseFloatSafe(it.CostEstimate)
			transport := utils.ParseFloatSafe(it.TransportationCostEstimate)
			itemTotal := cost + transport
			totalBudget += itemTotal

			// Retrieve pre-fetched data
			res := placeResults[i][idx]
			placeData := res.Data
			err := res.Err

			var latStr, lonStr, addrStr, nameStr, urlStr, ratingStr, totalRatingsStr, reviewStr string
			var latVal, lonVal float64
			photoURL := res.PhotoURL

			if err == nil && placeData != nil {
				latVal = placeData.Latitude
				lonVal = placeData.Longitude
				latStr = fmt.Sprintf("%.6f", latVal)
				lonStr = fmt.Sprintf("%.6f", lonVal)
				addrStr = placeData.Address
				nameStr = placeData.Name
				urlStr = placeData.GoogleMapsURL
				ratingStr = fmt.Sprintf("%.1f", placeData.Rating)
				totalRatingsStr = fmt.Sprintf("%d", placeData.UserRatingsTotal)
				reviewStr = placeData.TopReview
			} else {
				// Log error but continue (fallback already handled in fetching or below)
				if err != nil {
					fmt.Printf("Error getting details for %s: %v\n", it.Name, err)
				}
			}

			// Fallback to AI values if API fails or returns empty
			if latStr == "" {
				latStr = it.Lat
				lonStr = it.Lon
				latVal = utils.ParseFloatSafe(it.Lat)
				lonVal = utils.ParseFloatSafe(it.Lon)
			}
			if addrStr == "" {
				addrStr = it.Address
			}
			if nameStr == "" {
				nameStr = it.Name
			}
			if urlStr == "" {
				urlStr = it.GoogleMapsURL
			}

			// Calculate Distance (Sequential dependency)
			var distanceKM string
			if idx > 0 && prevLat != 0 && prevLon != 0 && latVal != 0 && lonVal != 0 {
				dist := utils.CalculateDistance(prevLat, prevLon, latVal, lonVal)
				distanceKM = fmt.Sprintf("%.2f", dist)
			} else {
				distanceKM = it.DistanceKM // Keep AI estimate for first item or if calc fails
			}

			// Update prev
			if latVal != 0 && lonVal != 0 {
				prevLat = latVal
				prevLon = lonVal
			}

			day.Items = append(day.Items, dto.ItineraryItemV2{
				UUID:                       uuid.New().String(),
				Name:                       nameStr,
				Time:                       it.Time,
				Title:                      it.Title,
				Category:                   it.Category,
				Address:                    addrStr,
				AddressDetail:              it.AddressDetail,
				CostEstimate:               it.CostEstimate,
				DistanceKM:                 distanceKM,
				TransportationCostEstimate: it.TransportationCostEstimate,
				Vehicle:                    it.Vehicle,
				Notes:                      it.Notes,
				GoogleMapsURL:              urlStr,
				PhotoURL:                   photoURL,
				Rating:                     ratingStr,
				UserRatingsTotal:           totalRatingsStr,
				Lat:                        latStr,
				Lon:                        lonStr,
				Review:                     reviewStr,
			})
		}
		out.Itinerary.Days = append(out.Itinerary.Days, day)
	}

	out.Itinerary.SuggestBudget = fmt.Sprintf("%.0f", totalBudget)

	return out, nil
}

func (u *TripUsecaseItineraryV2) BudgetChecker(req dto.ItineraryDetailV2) (*dto.BudgetCheckResponse, error) {
	// 🧠 baca prompt template itinerary-only
	promptTemplate := utils.MustReadPrompt("internal/resources/prompts/budget_checker.txt")

	prompt := fmt.Sprintf(
		promptTemplate,
		req.TripName,
		req.Who,
		req.Budget,
		req.Departure,
		req.Destination,
		req.StartDate,
		req.EndDate,
		req.StartingPoint,
		req.EatInADay,
		req.DestinationInADay,
		req.TravelVibe,
	)
	// ambil model default
	model := os.Getenv("OPENROUTER_MODEL")
	if model == "" {
		model = "gpt-4o-mini"
	}

	// panggil AI repository
	_, raw, err := u.repo.GenerateTripPlan(prompt, model)
	if err != nil {
		return nil, fmt.Errorf("gagal melakukan pengecekan budget: %v", err)
	}

	// raw di sini adalah hasil JSON string dari AI
	// contoh raw: {"code":200,"messages":"berhasil"}
	var resp dto.BudgetCheckResponse
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		return nil, fmt.Errorf("gagal parse response AI: %v", err)
	}

	return &resp, nil
}
