package agent

import (
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/interfaces/http/handlers"
	"github.com/gofiber/fiber/v2"
)

func RegisterTripRoutesV2(app *fiber.App) {
	v2 := app.Group("/v2")
	v2.Post("/generate-trip", handlers.GenerateTripHandlerV2)
}
