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
)

type TripUsecaseItineraryV2 struct {
	repo repositories.TripRepositoryV2
}

func NewTripUsecaseItineraryV2(repo repositories.TripRepositoryV2) *TripUsecaseItineraryV2 {
	return &TripUsecaseItineraryV2{repo: repo}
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

	for i, d := range planEntity.Itinerary.Days {
		day := dto.ItineraryDayV2{
			UUID:    uuid.New().String(),
			Day:     fmt.Sprintf("Day %d", i+1),
			Date:    d.Date,
			Summary: d.Summary,
		}
		for _, it := range d.Items {

			cost := toFloat(it.CostEstimate)
			transport := toFloat(it.TransportationCostEstimate)
			itemTotal := cost + transport
			totalBudget += itemTotal

			lat, lon, err := utils.GetCoordinates(it.Name, req.Destination, os.Getenv("MAPBOX_ACCESS_TOKEN"))
			if err != nil {
				fmt.Println("ERROR:", err)
			} else {
				fmt.Println("LAT:", lat)
				fmt.Println("LON:", lon)
			}

			if lat == "" || lon == "" {
				lat = it.Lat
				lon = it.Lon
			}

			day.Items = append(day.Items, dto.ItineraryItemV2{
				UUID:                       uuid.New().String(),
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
				// Lat:                        lat,
				// Lon:                        lon,
				Lat: it.Lat,
				Lon: it.Lon,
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
