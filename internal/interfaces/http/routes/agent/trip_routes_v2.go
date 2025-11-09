package agent

import (
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/interfaces/http/handlers"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/interfaces/http/middleware"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-SHARED/shared/config"
	"github.com/gofiber/fiber/v2"
)

func RegisterTripRoutesV2(app *fiber.App, cfg *config.Config) {
	v2 := app.Group("/v2", middleware.JWTMiddleware(cfg))
	v2.Post("/starting-point", handlers.StartingPoint)
	v2.Post("/generate-trip", handlers.GenerateTripHandlerV2)
	v2.Post("/recommendation", handlers.GenerateRecommendationHandlerV2)
	v2.Post("/detail-itinerary", handlers.GenerateDetailHandler)
}
