package usecases

import (
	"fmt"
	"os"
	"time"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/application/dto"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/repositories"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/pkg/utils"
	"github.com/google/uuid"
)

type TripUsecaseV2 struct {
	repo repositories.TripRepositoryV2
}

func NewTripUsecaseV2(repo repositories.TripRepositoryV2) *TripUsecaseV2 {
	return &TripUsecaseV2{repo: repo}
}

func (u *TripUsecaseV2) GenerateTripPlanV2(req dto.TripRequestV2) (*dto.TripPlanV2, error) {
	// siapkan prompt
	now := time.Now().UTC().Format(time.RFC3339)
	promptTemplate := utils.MustReadPrompt("internal/resources/prompts/trip_system_prompt_v2_20251022-01.txt")

	// 🔹 Format waktu (sesuai layout Go: 2006-01-02)
	layout := "2006-01-02"

	// 🔹 Convert string ke time.Time
	start, err := time.Parse(layout, req.StartDate)
	if err != nil {
		panic(err)
	}
	end, err := time.Parse(layout, req.EndDate)
	if err != nil {
		panic(err)
	}

	// 🔹 Hitung selisih
	diff := end.Sub(start)

	// 🔹 Konversi ke hari (float64)
	days := diff.Hours() / 24

	prompt := fmt.Sprintf(
		promptTemplate,
		req.Destination, req.Departure, req.Who, days, req.StartDate, req.EndDate, req.Budget, now,
	)

	// model bisa diambil dari env atau default
	model := os.Getenv("OPENROUTER_MODEL")
	if model == "" {
		model = "gpt-4o-mini"
	}

	planEntity, _, err := u.repo.GenerateTripPlan(prompt, model)
	if err != nil {
		return nil, err
	}

	// Geocoding tambahan (fallback untuk item yg belum ada lat/lon)
	utils.AddCoordinatesToPlanV2(&planEntity.Itinerary)

	// Map ke DTO (response)
	out := &dto.TripPlanV2{}
	out.Meta.Disclaimer = planEntity.Meta.Disclaimer
	out.Meta.Generated = planEntity.Meta.Generated

	for _, f := range planEntity.Flights {
		out.Flights = append(out.Flights, dto.FlightV2{
			RouteType:       f.RouteType,
			Carrier:         f.Carrier,
			FlightNo:        f.FlightNo,
			Origin:          f.Origin,
			Destination:     f.Destination,
			DepartTimeLocal: f.DepartTimeLocal,
			ArriveTimeLocal: f.ArriveTimeLocal,
			DurationMinutes: f.DurationMinutes,
			// FareUSD:         f.FareUSD,
			Notes: f.Notes,
		})
	}

	out.Itinerary.TripName = req.TripName
	out.Itinerary.Who = req.Who
	out.Itinerary.Budget = req.Budget
	out.Itinerary.Departure = req.Departure
	out.Itinerary.Destination = planEntity.Itinerary.Destination
	out.Itinerary.StartDate = planEntity.Itinerary.StartDate
	out.Itinerary.EndDate = planEntity.Itinerary.EndDate
	// out.Itinerary.DailyBudgetEstimate = planEntity.Itinerary.DailyBudgetEstimate
	// out.Itinerary.TotalBudgetEstimate = planEntity.Itinerary.TotalBudgetEstimate

	for i, d := range planEntity.Itinerary.Days {
		day := dto.ItinDayV2{
			UUID:    uuid.New().String(),
			Day:     fmt.Sprintf("Day %d", i+1),
			Date:    d.Date,
			Summary: d.Summary,
		}
		for _, it := range d.Items {
			day.Items = append(day.Items, dto.ItinItemV2{
				UUID:          uuid.New().String(),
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
	// out.Itinerary.Tips = planEntity.Itinerary.Tips

	return out, nil
}
