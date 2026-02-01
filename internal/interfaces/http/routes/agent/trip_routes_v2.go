package agent

import (
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/internal/interfaces/http/handlers"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/pkg/config"
	"github.com/gofiber/fiber/v2"
)

func RegisterTripRoutesV2(app *fiber.App, cfg *config.Config) {
	h := handlers.NewTripHandlerV2()

	// No JWT Middleware for TA project
	v2 := app.Group("/v2")
	// v2.Post("/starting-point", handlers.StartingPoint) // Removing as user said "Semua fitur dihapus kecuali generate trip..."
	v2.Post("/generate-trip", h.GenerateTripHandlerV2)
	v2.Post("/recommendation", h.GenerateRecommendationHandlerV2)
	v2.Post("/detail-itinerary", h.GenerateDetailHandler)
}
