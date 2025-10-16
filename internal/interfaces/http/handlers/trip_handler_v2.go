package handlers

import (
	"os"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/application/dto"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/application/usecases"
	infraRepo "github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/infrastructure/repositories"
)

func GenerateTripHandlerV2(c *fiber.Ctx) error {
	var req dto.TripRequestV2
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	start := time.Now()

	repo := infraRepo.NewTripRepositoryImplV2(getOpenRouterAPIKey())
	uc := usecases.NewTripUsecaseV2(repo)

	plan, err := uc.GenerateTripPlanV2(req)
	duration := time.Since(start)

	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"meta":      plan.Meta,
		"flights":   plan.Flights,
		"itinerary": plan.Itinerary,
		"duration":  duration.Seconds(),
	})
}

func getOpenRouterAPIKey() string {
	if v := getenv("OPENROUTER_API_KEY", ""); v != "" {
		return v
	}
	return ""
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	// fallback stdlib
	if v := func() string { return "" }(); v != "" {
		return v
	}
	return def
}
