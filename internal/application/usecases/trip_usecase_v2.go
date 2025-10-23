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

type TripUsecaseItineraryV2 struct {
	repo repositories.TripRepositoryV2
}

func NewTripUsecaseItineraryV2(repo repositories.TripRepositoryV2) *TripUsecaseItineraryV2 {
	return &TripUsecaseItineraryV2{repo: repo}
}

func (u *TripUsecaseItineraryV2) GenerateItineraryOnly(req dto.ItineraryDetailV2) (*dto.ItineraryV2, error) {
	now := time.Now().UTC().Format(time.RFC3339)

	// hitung lama perjalanan (hari)
	layout := "2006-01-02"
	start, err := time.Parse(layout, req.StartDate)
	if err != nil {
		return nil, fmt.Errorf("format tanggal start salah: %v", err)
	}
	end, err := time.Parse(layout, req.EndDate)
	if err != nil {
		return nil, fmt.Errorf("format tanggal end salah: %v", err)
	}
	days := end.Sub(start).Hours() / 24

	// 🧠 baca prompt template itinerary-only
	promptTemplate := utils.MustReadPrompt("internal/resources/prompts/trip_system_prompt_v2_20251023.txt")

	prompt := fmt.Sprintf(
		promptTemplate,
		req.Destination,
		req.Departure,
		req.Who,
		days,
		req.StartDate,
		req.EndDate,
		req.Budget,
		now,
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
	utils.AddCoordinatesToPlanV2(&planEntity.Itinerary)

	// map hasil ke DTO output
	out := &dto.ItineraryV2{}
	out.Itinerary.TripName = req.TripName
	out.Itinerary.Who = req.Who
	out.Itinerary.Budget = req.Budget
	out.Itinerary.Departure = req.Departure
	out.Itinerary.Destination = planEntity.Itinerary.Destination
	out.Itinerary.StartDate = planEntity.Itinerary.StartDate
	out.Itinerary.EndDate = planEntity.Itinerary.EndDate

	for i, d := range planEntity.Itinerary.Days {
		day := dto.ItineraryDayV2{
			UUID:    uuid.New().String(),
			Day:     fmt.Sprintf("Day %d", i+1),
			Date:    d.Date,
			Summary: d.Summary,
		}
		for _, it := range d.Items {
			day.Items = append(day.Items, dto.ItineraryItemV2{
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

	return out, nil
}
