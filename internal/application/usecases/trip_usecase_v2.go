package usecases

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/application/dto"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/repositories"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/pkg/utils"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type TripUsecaseItineraryV2 struct {
	repo        repositories.TripRepositoryV2
	RedisClient *redis.Client
}

func NewTripUsecaseItineraryV2(repo repositories.TripRepositoryV2, redisClient *redis.Client) *TripUsecaseItineraryV2 {
	return &TripUsecaseItineraryV2{
		repo:        repo,
		RedisClient: redisClient,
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

	// Initialize Google Places Config
	gp := utils.NewGooglePlacesConfig(os.Getenv("GOOGLE_PLACES_API_KEY"), u.RedisClient)
	us := utils.NewUnsplashConfig(os.Getenv("UNSPLASH_ACCESS_KEY"))

	for i, d := range planEntity.Itinerary.Days {
		day := dto.ItineraryDayV2{
			UUID:    uuid.New().String(),
			Day:     fmt.Sprintf("Day %d", i+1),
			Date:    d.Date,
			Summary: d.Summary,
		}

		var prevLat, prevLon float64

		for idx, it := range d.Items {

			cost := toFloat(it.CostEstimate)
			transport := toFloat(it.TransportationCostEstimate)
			itemTotal := cost + transport
			totalBudget += itemTotal

			// Google Places Integration
			placeQuery := fmt.Sprintf("%s, %s", it.Name, req.Destination)
			placeID, err := gp.SearchPlaceID(placeQuery)

			var latStr, lonStr, addrStr, nameStr, urlStr, photoURL, ratingStr, totalRatingsStr, reviewStr string
			var latVal, lonVal float64

			if err == nil {
				details, err := gp.GetPlaceDetails(placeID)
				if err == nil {
					latVal = details.Result.Geometry.Location.Lat
					lonVal = details.Result.Geometry.Location.Lng
					latStr = fmt.Sprintf("%.6f", latVal)
					lonStr = fmt.Sprintf("%.6f", lonVal)
					addrStr = details.Result.FormattedAddr
					nameStr = details.Result.Name
					urlStr = details.Result.URL
					ratingStr = fmt.Sprintf("%.1f", details.Result.Rating)
					totalRatingsStr = fmt.Sprintf("%d", details.Result.UserRatingsTotal)

					if len(details.Result.Reviews) > 0 {
						r := details.Result.Reviews[0]
						reviewStr = fmt.Sprintf("%s (%d/5): %s", r.AuthorName, r.Rating, r.Text)
						if len(reviewStr) > 200 {
							reviewStr = reviewStr[:197] + "..."
						}
					}

					if len(details.Result.Photos) > 0 {
						photoURL = gp.GetPhotoURL(details.Result.Photos[0].PhotoReference, 800)
					}
				} else {
					fmt.Printf("Error getting details for %s: %v\n", it.Name, err)
				}
			} else {
				fmt.Printf("Error searching place %s: %v\n", it.Name, err)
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

			// Fallback Photo to Unsplash if empty
			if photoURL == "" {
				// Try specific query
				p, err := us.SearchPhoto(placeQuery)
				if err == nil && p != "" {
					photoURL = p
				} else {
					// Try generic query
					p, _ := us.SearchPhoto(it.Category) // fallback to category
					photoURL = p
				}
			}

			// Calculate Distance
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

func toFloat(s string) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return f
}
